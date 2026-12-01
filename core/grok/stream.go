package grok

import (
	"context"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
)

func (a *Agent) SendStream(ctx context.Context, messages []llmrouter.Message, tools []llmrouter.Tool, reasoning llmrouter.Reasoning, mode llmrouter.Mode) (<-chan llmrouter.StreamEvent, error) {
	headers, err := a.headers(ctx)
	if err != nil {
		return nil, err
	}
	fast := mode == llmrouter.ModeFast && llmrouter.SupportFast(llmrouter.PROVIDER_GROK, a.model)

	resp, err := llmrouter.OpenStream(ctx, a.httpClient, responsesAPI, headers, a.buildBody(ctx, messages, tools, reasoning, fast), a.provider)
	if err != nil {
		return nil, err
	}
	return llmrouter.StreamResponses(resp, a.provider), nil
}
