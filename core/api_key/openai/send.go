package openai

import (
	"context"
	"fmt"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
	oauthcopilotresponse "github.com/pardnchiu/go-llm-router/core/oauth/copilot/response"
	go_pkg_http "github.com/pardnchiu/go-pkg/http"
)

const (
	chatAPI      = "https://api.openai.com/v1/chat/completions"
	responsesAPI = "https://api.openai.com/v1/responses"
)

func (a *Agent) headers() map[string]string {
	return map[string]string{
		"Authorization": "Bearer " + a.apiKey,
		"Content-Type":  "application/json",
	}
}

func (a *Agent) buildResponsesBody(ctx context.Context, messages []llmrouter.Message, tools []llmrouter.Tool, reasoning llmrouter.Reasoning, fast bool) map[string]any {
	var instructions string
	nonSystem := make([]llmrouter.Message, 0, len(messages))
	for _, m := range messages {
		if m.Role == "system" {
			if s, ok := m.Content.(string); ok {
				if instructions != "" {
					instructions += "\n"
				}
				instructions += s
			}
			continue
		}
		nonSystem = append(nonSystem, m)
	}

	input := oauthcopilotresponse.ConvertInput(nonSystem)
	if instructions != "" {
		input = append([]map[string]any{{
			"role":    "developer",
			"content": []map[string]any{{"type": "input_text", "text": instructions}},
		}}, input...)
	}

	body := map[string]any{
		"model": a.model,
		"input": input,
		"tools": oauthcopilotresponse.ConvertTools(tools),
		"store": false,
	}
	if effort, ok := a.effort(reasoning); ok {
		body["reasoning"] = map[string]any{"effort": effort, "summary": "auto"}
	}
	if fast {
		body["service_tier"] = "priority"
	}
	if session := llmrouter.SessionUUID(ctx); session != "" {
		body["prompt_cache_key"] = session
	}
	return body
}

func (a *Agent) buildChatBody(ctx context.Context, messages []llmrouter.Message, tools []llmrouter.Tool, reasoning llmrouter.Reasoning, fast bool) map[string]any {
	body := map[string]any{
		"model":    a.model,
		"messages": llmrouter.StripReasoning(messages),
		"tools":    tools,
	}
	if llmrouter.SupportTemperature("openai", a.model) {
		body["temperature"] = llmrouter.TEMPERATURE_LOW
	}
	if effort, ok := a.effort(reasoning); ok {
		body["reasoning_effort"] = effort
	}
	if fast {
		body["service_tier"] = "priority"
	}
	if session := llmrouter.SessionUUID(ctx); session != "" {
		body["prompt_cache_key"] = session
	}
	return body
}

func (a *Agent) Send(ctx context.Context, messages []llmrouter.Message, tools []llmrouter.Tool, reasoning llmrouter.Reasoning, mode llmrouter.Mode) (*llmrouter.Output, int, error) {
	fast := mode == llmrouter.ModeFast && llmrouter.SupportFast("openai", a.model)

	if llmrouter.ResponsesAPI("openai", a.model) {
		result, code, err := go_pkg_http.POST[oauthcopilotresponse.Output](ctx, a.httpClient, responsesAPI, a.headers(), a.buildResponsesBody(ctx, messages, tools, reasoning, fast), "json")
		if err != nil {
			return nil, code, err
		}
		if result.Error != nil {
			return nil, code, fmt.Errorf("%s: %s", label, result.Error.Message)
		}
		if fast {
			llmrouter.WarnFastDowngrade("openai", a.model, result.ServiceTier)
		}

		out := oauthcopilotresponse.ConvertOutput(result)
		return &out, code, nil
	}

	body := a.buildChatBody(ctx, messages, tools, reasoning, fast)
	llmrouter.ApplyTemperature(ctx, body)
	result, code, err := go_pkg_http.POST[llmrouter.Output](ctx, a.httpClient, chatAPI, a.headers(), body, "json")
	if err != nil {
		return nil, code, err
	}
	if result.Error != nil {
		return nil, code, fmt.Errorf("http.POST: %s", result.Error.Message)
	}
	if fast {
		llmrouter.WarnFastDowngrade("openai", a.model, result.ServiceTier)
	}

	return &result, code, nil
}
