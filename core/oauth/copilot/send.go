package copilot

import (
	"context"
	"fmt"
	"slices"
	"strings"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
	oauthcopilotresponse "github.com/pardnchiu/go-llm-router/core/oauth/copilot/response"
	go_pkg_http "github.com/pardnchiu/go-pkg/http"
)

const (
	chatAPI      = "https://api.githubcopilot.com/chat/completions"
	responsesAPI = "https://api.githubcopilot.com/responses"
)

func (a *Agent) headers(ctx context.Context) (map[string]string, error) {
	auth, err := a.authHeader(ctx)
	if err != nil {
		return nil, fmt.Errorf("a.authHeader: %w", err)
	}
	return map[string]string{
		"Authorization":  auth,
		"Editor-Version": "vscode/1.95.0",
	}, nil
}

func (a *Agent) buildResponsesBody(messages []llmrouter.Message, tools []llmrouter.Tool, reasoning llmrouter.Reasoning) map[string]any {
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

	body := map[string]any{
		"model":        a.model,
		"input":        oauthcopilotresponse.ConvertInput(nonSystem),
		"tools":        oauthcopilotresponse.ConvertTools(tools),
		"instructions": instructions,
		"store":        false,
	}
	if effort, ok := a.effort(reasoning); ok {
		body["reasoning"] = map[string]any{"effort": effort, "summary": "auto"}
	}
	return body
}

func (a *Agent) buildChatBody(messages []llmrouter.Message, tools []llmrouter.Tool, reasoning llmrouter.Reasoning) map[string]any {
	body := map[string]any{
		"model":    a.model,
		"messages": llmrouter.StripReasoning(messages),
		"tools":    tools,
	}
	if llmrouter.SupportTemperature("copilot", a.model) {
		body["temperature"] = llmrouter.TEMPERATURE_LOW
	}
	if effort, ok := a.effort(reasoning); ok {
		body["reasoning_effort"] = effort
	}
	return body
}

func (a *Agent) resolveEndpoints(ctx context.Context) []string {
	if len(a.endpoints) > 0 {
		return a.endpoints
	}

	a.endpointMu.Lock()
	defer a.endpointMu.Unlock()

	if a.endpointDone {
		return a.endpointCache
	}

	headers, err := a.headers(ctx)
	if err != nil {
		return nil
	}

	lookupCtx, cancel := context.WithTimeout(ctx, llmrouter.TimeoutHTTPShort)
	defer cancel()

	data, err := fetchModels(lookupCtx, a.httpClient, headers)
	if err != nil {
		// * transient failure: leave unresolved so the next Send retries
		return nil
	}

	// * mark resolved even when the model is absent, so every Send does not re-query
	a.endpointDone = true
	for _, m := range data.Data {
		if strings.TrimSpace(m.ID) == a.model {
			a.endpointCache = m.SupportedEndpoints
			break
		}
	}
	return a.endpointCache
}

func (a *Agent) useResponses(ctx context.Context) bool {
	endpoints := a.resolveEndpoints(ctx)
	if slices.Contains(endpoints, "/responses") {
		return true
	}
	if slices.Contains(endpoints, "/chat/completions") {
		return false
	}
	return llmrouter.ResponsesAPI("copilot", a.model)
}

func (a *Agent) Send(ctx context.Context, messages []llmrouter.Message, tools []llmrouter.Tool, reasoning llmrouter.Reasoning, mode llmrouter.Mode) (*llmrouter.Output, int, error) {
	headers, err := a.headers(ctx)
	if err != nil {
		return nil, 0, err
	}

	if a.useResponses(ctx) {
		body := a.buildResponsesBody(messages, tools, reasoning)

		result, code, err := go_pkg_http.POST[oauthcopilotresponse.Output](ctx, a.httpClient, responsesAPI, headers, body, "json")
		if err != nil {
			return nil, code, err
		}
		if result.Error != nil {
			return nil, code, fmt.Errorf("%s: %s", label, result.Error.Message)
		}

		out := oauthcopilotresponse.ConvertOutput(result)
		return &out, code, nil
	}

	body := a.buildChatBody(messages, tools, reasoning)
	llmrouter.ApplyTemperature(ctx, body)

	result, code, err := go_pkg_http.POST[llmrouter.Output](ctx, a.httpClient, chatAPI, headers, body, "json")
	if err != nil {
		return nil, code, err
	}
	if result.Error != nil {
		return nil, code, fmt.Errorf("%s: %s", label, result.Error.Message)
	}
	return &result, code, nil
}
