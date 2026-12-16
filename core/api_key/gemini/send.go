package gemini

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
	go_pkg_http "github.com/pardnchiu/go-pkg/http"
)

const (
	baseAPI = "https://generativelanguage.googleapis.com/v1beta/models/"
)

func (a *Agent) headers() map[string]string {
	return map[string]string{
		"Content-Type":   "application/json",
		"x-goog-api-key": a.apiKey,
	}
}

func (a *Agent) buildRequest(ctx context.Context, messages []llmrouter.Message, tools []llmrouter.Tool, reasoning llmrouter.Reasoning) (map[string]any, error) {
	messages = rewriteSyntheticActivations(messages)

	var systemParts []string
	var newMessages []Content

	for _, msg := range messages {
		if msg.Role == "system" {
			if content, ok := msg.Content.(string); ok && content != "" {
				systemParts = append(systemParts, content)
			}
			continue
		}

		message, err := a.convertToContent(msg)
		if err != nil {
			return nil, err
		}
		newMessages = append(newMessages, message)
	}

	systemPrompt := strings.Join(systemParts, "\n\n")
	newTools, err := a.convertToTools(tools)
	if err != nil {
		return nil, err
	}

	cachedName, sendMessages := a.applyCache(ctx, systemPrompt, newMessages, newTools)
	body := a.generateRequestBody(sendMessages, systemPrompt, newTools, cachedName, reasoning)
	if cfg, ok := body["generationConfig"].(map[string]any); ok {
		llmrouter.ApplyTemperature(ctx, cfg)
	}
	return body, nil
}

func (a *Agent) Send(ctx context.Context, messages []llmrouter.Message, tools []llmrouter.Tool, reasoning llmrouter.Reasoning, mode llmrouter.Mode) (*llmrouter.Output, int, error) {
	apiURL := fmt.Sprintf("%s%s:generateContent", baseAPI, a.model)

	body, err := a.buildRequest(ctx, messages, tools, reasoning)
	if err != nil {
		return nil, 0, err
	}
	result, code, err := go_pkg_http.POST[Output](ctx, a.httpClient, apiURL, a.headers(), body, "json")
	if err != nil {
		return nil, code, err
	}

	out, err := a.convertToOutput(&result)
	if err != nil {
		return nil, code, err
	}
	return out, code, nil
}

func rewriteSyntheticActivations(messages []llmrouter.Message) []llmrouter.Message {
	out := make([]llmrouter.Message, 0, len(messages))
	for i := 0; i < len(messages); i++ {
		msg := messages[i]
		if msg.Role == "assistant" && len(msg.ToolCalls) == 1 {
			tc := msg.ToolCalls[0]
			if tc.Function.Name == "run_skill" && tc.ThoughtSignature == "" && i+1 < len(messages) {
				next := messages[i+1]
				if next.Role == "tool" && next.ToolCallID == tc.ID {
					activation, _ := next.Content.(string)
					out = append(out, llmrouter.Message{
						Role:    "user",
						Content: activation,
					})
					i++
					continue
				}
			}
		}
		out = append(out, msg)
	}
	return out
}

func (a *Agent) convertToContent(message llmrouter.Message) (Content, error) {
	content := Content{}
	if message.ToolCallID != "" {
		content.Role = "user"
		data := map[string]any{}
		if contentStr, ok := message.Content.(string); ok {
			data["result"] = contentStr
		}
		content.Parts = []Part{
			{
				FunctionResponse: &FunctionResponse{
					Name:     message.ToolCallID,
					Response: data,
				},
			},
		}
		if parts, ok := message.Content.([]llmrouter.ContentPart); ok {
			for _, p := range parts {
				if p.Type == "image_url" && p.ImageURL != nil {
					url := p.ImageURL.URL
					if strings.HasPrefix(url, "data:") {
						if semi := strings.Index(url, ";base64,"); semi != -1 {
							mimeType := url[5:semi]
							b64 := url[semi+8:]
							content.Parts = append(content.Parts, Part{
								InlineData: &InlineData{MimeType: mimeType, Data: b64},
							})
						}
					}
				}
			}
		}
		return content, nil
	}

	role := message.Role
	if role == "assistant" {
		role = "model"
	}
	// * gemini contents only accepts user / model; empty role falls back to user
	if role == "" {
		role = "user"
	}
	content.Role = role

	if len(message.ToolCalls) > 0 {
		for _, tool := range message.ToolCalls {
			var args map[string]any
			if tool.Function.Arguments != "" {
				if err := json.Unmarshal([]byte(tool.Function.Arguments), &args); err != nil {
					return Content{}, fmt.Errorf("[Invalid] gemini: tool call %q arguments: %w", tool.Function.Name, err)
				}
			}
			content.Parts = append(content.Parts, Part{
				ThoughtSignature: tool.ThoughtSignature,
				FunctionCall: &FunctionCall{
					Name: tool.Function.Name,
					Args: args,
				},
			})
		}
		return content, nil
	}

	switch v := message.Content.(type) {
	case string:
		content.Parts = []Part{{Text: v}}
	case []llmrouter.ContentPart:
		for _, p := range v {
			switch p.Type {
			case "text":
				content.Parts = append(content.Parts, Part{Text: p.Text})
			case "image_url":
				if p.ImageURL == nil {
					continue
				}
				// * to inlineData
				url := p.ImageURL.URL
				if strings.HasPrefix(url, "data:") {
					if semi := strings.Index(url, ";base64,"); semi != -1 {
						mimeType := url[5:semi]
						b64 := url[semi+8:]
						content.Parts = append(content.Parts, Part{
							InlineData: &InlineData{MimeType: mimeType, Data: b64},
						})
					}
				}
			}
		}
	}

	return content, nil
}

func (a *Agent) convertToTools(tools []llmrouter.Tool) ([]map[string]any, error) {
	newTools := make([]map[string]any, len(tools))
	for i, tool := range tools {
		var params map[string]any
		if len(tool.Function.Parameters) > 0 {
			if err := json.Unmarshal(tool.Function.Parameters, &params); err != nil {
				return nil, fmt.Errorf("[Invalid] gemini: tool %q parameters: %w", tool.Function.Name, err)
			}
		}

		newTools[i] = map[string]any{
			"name":                 tool.Function.Name,
			"description":          tool.Function.Description,
			"parametersJsonSchema": params,
		}
	}
	return newTools, nil
}

func (a *Agent) generateRequestBody(messages []Content, prompt string, newTools []map[string]any, cachedContent string, reasoning llmrouter.Reasoning) map[string]any {
	generationConfig := map[string]any{}
	a.applyReasoning(generationConfig, reasoning)

	body := map[string]any{
		"contents":         messages,
		"generationConfig": generationConfig,
	}

	if cachedContent != "" {
		body["cachedContent"] = cachedContent
		return body
	}

	if prompt != "" {
		body["systemInstruction"] = map[string]any{
			"parts": []map[string]any{
				{"text": prompt},
			},
		}
	}

	if len(newTools) > 0 {
		body["tools"] = []map[string]any{
			{"functionDeclarations": newTools},
		}
	}
	return body
}

func (a *Agent) convertToOutput(resp *Output) (*llmrouter.Output, error) {
	output := &llmrouter.Output{
		Choices: make([]llmrouter.OutputChoices, 1),
	}

	if resp.UsageMetadata != nil {
		output.Usage = llmrouter.Usage{
			Input:     resp.UsageMetadata.PromptTokenCount - resp.UsageMetadata.CachedContentTokenCount,
			Output:    resp.UsageMetadata.CandidatesTokenCount + resp.UsageMetadata.ThoughtsTokenCount,
			CacheRead: resp.UsageMetadata.CachedContentTokenCount,
		}
	}

	if len(resp.Candidates) == 0 {
		reason := "no candidates"
		if resp.PromptFeedback != nil && resp.PromptFeedback.BlockReason != "" {
			reason = "prompt blocked: " + resp.PromptFeedback.BlockReason
		}
		return nil, fmt.Errorf("gemini returned no content (%s)", reason)
	}

	candidate := resp.Candidates[0]
	var toolCalls []llmrouter.ToolCall
	var textContent strings.Builder
	var reasoning strings.Builder

	for _, part := range candidate.Content.Parts {
		if part.Text != "" {
			if part.Thought {
				reasoning.WriteString(part.Text)
			} else {
				textContent.WriteString(part.Text)
			}
		} else if part.FunctionCall != nil {
			args := "{}"
			if part.FunctionCall.Args != nil {
				raw, err := json.Marshal(part.FunctionCall.Args)
				if err != nil {
					continue
				}
				args = string(raw)
			}

			toolCalls = append(toolCalls, llmrouter.ToolCall{
				ID:               part.FunctionCall.Name,
				Type:             "function",
				Function:         llmrouter.ToolCallFunction{Name: part.FunctionCall.Name, Arguments: args},
				ThoughtSignature: part.ThoughtSignature,
			})
		}
	}

	text := textContent.String()
	if text == "" && len(toolCalls) == 0 && candidate.FinishReason != "" && candidate.FinishReason != "STOP" {
		return nil, fmt.Errorf("gemini returned no content (finishReason: %s)", candidate.FinishReason)
	}

	output.Choices[0].Message = llmrouter.Message{
		Role:             "assistant",
		Content:          text,
		ReasoningContent: reasoning.String(),
		ToolCalls:        toolCalls,
	}
	output.Choices[0].FinishReason = candidate.FinishReason

	return output, nil
}
