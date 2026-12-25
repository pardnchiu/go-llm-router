package claude

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
	go_pkg_http "github.com/pardnchiu/go-pkg/http"
)

const (
	messagesAPI = "https://api.anthropic.com/v1/messages"
)

func (a *Agent) buildRequestBody(messages []llmrouter.Message, tools []llmrouter.Tool, reasoning llmrouter.Reasoning) (map[string]any, error) {
	var systemPrompts []map[string]any
	var newMessages []map[string]any

	for _, msg := range messages {
		if msg.Role == "system" {
			if content, ok := msg.Content.(string); ok && content != "" {
				systemPrompts = append(systemPrompts, map[string]any{
					"type": "text",
					"text": content,
				})
			}
			continue
		}

		message, err := a.convertToMessage(msg)
		if err != nil {
			return nil, err
		}
		newMessages = append(newMessages, message)
	}

	if len(systemPrompts) > 0 {
		systemPrompts[len(systemPrompts)-1]["cache_control"] = map[string]any{"type": "ephemeral"}
	}
	if len(newMessages) > 0 {
		markCacheControl(newMessages[len(newMessages)-1])
	}

	newTools := a.convertToTools(tools)

	requestBody := map[string]any{
		"model":      a.model,
		"max_tokens": a.maxOutputTokens(),
		"messages":   newMessages,
		"tools":      newTools,
	}
	if len(systemPrompts) > 0 {
		requestBody["system"] = systemPrompts
	}
	a.applyReasoning(requestBody, reasoning)

	return requestBody, nil
}

func (a *Agent) applyMode(body map[string]any, mode llmrouter.Mode) bool {
	if mode != llmrouter.ModeFast || !llmrouter.SupportFast("claude", a.model) {
		return false
	}
	body["speed"] = "fast"
	return true
}

func (a *Agent) headers(fast bool) map[string]string {
	beta := "prompt-caching-2024-07-31"
	if fast {
		beta += ",fast-mode-2026-02-01"
	}
	return map[string]string{
		"x-api-key":         a.apiKey,
		"anthropic-version": "2023-06-01",
		"anthropic-beta":    beta,
		"Content-Type":      "application/json",
	}
}

func (a *Agent) Send(ctx context.Context, messages []llmrouter.Message, tools []llmrouter.Tool, reasoning llmrouter.Reasoning, mode llmrouter.Mode) (*llmrouter.Output, int, error) {
	requestBody, err := a.buildRequestBody(messages, tools, reasoning)
	if err != nil {
		return nil, 0, err
	}
	llmrouter.ApplyTemperature(ctx, requestBody)
	fast := a.applyMode(requestBody, mode)

	result, code, err := go_pkg_http.POST[Output](ctx, a.httpClient, messagesAPI, a.headers(fast), requestBody, "json")
	if err != nil {
		return nil, code, err
	}
	if result.Error != nil {
		return nil, code, fmt.Errorf("%s: %s", label, result.Error.Message)
	}
	if fast {
		llmrouter.WarnFastDowngrade("claude", a.model, result.Usage.Speed)
	}
	out, err := a.convertToOutput(&result)
	if err != nil {
		return nil, code, err
	}
	return out, code, nil
}

func (a *Agent) convertToMessage(message llmrouter.Message) (map[string]any, error) {
	if message.ToolCallID != "" {
		var toolResultContent any = message.Content
		if parts, ok := message.Content.([]llmrouter.ContentPart); ok {
			var blocks []map[string]any
			for _, p := range parts {
				switch p.Type {
				case "text":
					blocks = append(blocks, map[string]any{"type": "text", "text": p.Text})
				case "image_url":
					if p.ImageURL == nil {
						continue
					}
					mediaType, data, ok := parseDataURL(p.ImageURL.URL)
					if !ok {
						continue
					}
					blocks = append(blocks, map[string]any{
						"type": "image",
						"source": map[string]any{
							"type":       "base64",
							"media_type": mediaType,
							"data":       data,
						},
					})
				}
			}
			toolResultContent = blocks
		}
		return map[string]any{
			"role": "user",
			"content": []map[string]any{
				{
					"type":        "tool_result",
					"tool_use_id": message.ToolCallID,
					"content":     toolResultContent,
				},
			},
		}, nil
	}

	if len(message.ToolCalls) > 0 {
		var content []map[string]any
		for _, tool := range message.ToolCalls {
			var input map[string]any
			if tool.Function.Arguments != "" {
				if err := json.Unmarshal([]byte(tool.Function.Arguments), &input); err != nil {
					return nil, fmt.Errorf("[Invalid] claude: tool call %q arguments: %w", tool.Function.Name, err)
				}
			}
			if input == nil {
				input = map[string]any{}
			}
			content = append(content, map[string]any{
				"type":  "tool_use",
				"id":    tool.ID,
				"name":  tool.Function.Name,
				"input": input,
			})
		}
		return map[string]any{
			"role":    message.Role,
			"content": content,
		}, nil
	}

	if parts, ok := message.Content.([]llmrouter.ContentPart); ok {
		var content []map[string]any
		for _, part := range parts {
			if part.Type == "text" {
				content = append(content, map[string]any{
					"type": "text",
					"text": part.Text,
				})
			} else if part.Type == "image_url" && part.ImageURL != nil {
				mediaType, data, ok := parseDataURL(part.ImageURL.URL)
				if !ok {
					continue
				}
				content = append(content, map[string]any{
					"type": "image",
					"source": map[string]any{
						"type":       "base64",
						"media_type": mediaType,
						"data":       data,
					},
				})
			}
		}
		return map[string]any{
			"role":    message.Role,
			"content": content,
		}, nil
	}

	return map[string]any{
		"role":    message.Role,
		"content": message.Content,
	}, nil
}

func markCacheControl(message map[string]any) {
	content, ok := message["content"].([]map[string]any)
	if !ok {
		text, isStr := message["content"].(string)
		if !isStr {
			return
		}
		content = []map[string]any{{"type": "text", "text": text}}
		message["content"] = content
	}
	if len(content) == 0 {
		return
	}
	content[len(content)-1]["cache_control"] = map[string]any{"type": "ephemeral"}
}

func parseDataURL(url string) (mediaType, data string, ok bool) {
	// data:<mediaType>;base64,<data>
	if len(url) < 5 || url[:5] != "data:" {
		return "", "", false
	}
	rest := url[5:]
	semi := strings.Index(rest, ";base64,")
	if semi < 0 {
		return "", "", false
	}
	return rest[:semi], rest[semi+8:], true
}

func (a *Agent) convertToTools(tools []llmrouter.Tool) []map[string]any {
	newTools := make([]map[string]any, len(tools))
	for i, tool := range tools {
		newTools[i] = map[string]any{
			"name":         tool.Function.Name,
			"description":  tool.Function.Description,
			"input_schema": json.RawMessage(tool.Function.Parameters),
		}
	}
	if len(newTools) > 0 {
		newTools[len(newTools)-1]["cache_control"] = map[string]any{"type": "ephemeral"}
	}
	return newTools
}

func (a *Agent) convertToOutput(resp *Output) (*llmrouter.Output, error) {
	output := &llmrouter.Output{
		Choices: make([]llmrouter.OutputChoices, 1),
		Usage: llmrouter.Usage{
			Input:       resp.Usage.InputTokens,
			Output:      resp.Usage.OutputTokens,
			CacheCreate: resp.Usage.CacheCreationInputTokens,
			CacheRead:   resp.Usage.CacheReadInputTokens,
		},
	}

	var toolCalls []llmrouter.ToolCall
	var textContent strings.Builder
	var reasoning strings.Builder

	for _, item := range resp.Content {
		if item.Type == "text" {
			textContent.WriteString(item.Text)
		} else if item.Type == "thinking" {
			reasoning.WriteString(item.Thinking)
		} else if item.Type == "tool_use" {
			arg := ""
			if item.Input != nil {
				raw, err := json.Marshal(item.Input)
				if err != nil {
					continue
				}
				arg = string(raw)
			}

			toolCalls = append(toolCalls, llmrouter.ToolCall{
				ID:       item.ID,
				Type:     "function",
				Function: llmrouter.ToolCallFunction{Name: item.Name, Arguments: arg},
			})
		}
	}

	text := textContent.String()
	if text == "" && len(toolCalls) == 0 &&
		resp.StopReason != "" && resp.StopReason != "end_turn" && resp.StopReason != "stop_sequence" {
		return nil, fmt.Errorf("claude returned no content (stopReason: %s)", resp.StopReason)
	}

	output.Choices[0].Message = llmrouter.Message{
		Role:             "assistant",
		Content:          text,
		ReasoningContent: reasoning.String(),
		ToolCalls:        toolCalls,
	}
	output.Choices[0].FinishReason = resp.StopReason

	return output, nil
}
