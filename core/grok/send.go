package grok

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
	go_pkg_http "github.com/pardnchiu/go-pkg/http"
)

func (a *Agent) buildBody(ctx context.Context, messages []llmrouter.Message, tools []llmrouter.Tool, reasoning llmrouter.Reasoning, fast bool) map[string]any {
	effort, _ := a.effort(reasoning)
	return responsesBody(ctx, a.model, messages, tools, effort, fast, SupportsXSearch(a.model))
}

func (a *Agent) Send(ctx context.Context, messages []llmrouter.Message, tools []llmrouter.Tool, reasoning llmrouter.Reasoning, mode llmrouter.Mode) (*llmrouter.Output, int, error) {
	headers, err := a.headers(ctx)
	if err != nil {
		return nil, 0, err
	}
	fast := mode == llmrouter.ModeFast && llmrouter.SupportFast(llmrouter.PROVIDER_GROK, a.model)

	resp, err := go_pkg_http.POSTStream(ctx, a.httpClient, responsesAPI, headers, a.buildBody(ctx, messages, tools, reasoning, fast), "json")
	if err != nil {
		return nil, 0, fmt.Errorf("go_pkg_http.POSTStream: %w", err)
	}
	resp.Body = llmrouter.WatchIdle(resp.Body, a.provider)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, llmrouter.ErrorBodyLimit))
		return nil, resp.StatusCode, &llmrouter.StreamError{
			Provider: a.provider,
			Code:     resp.StatusCode,
			Body:     strings.TrimSpace(string(raw)),
		}
	}

	out, err := parseSSEStream(a.provider, resp)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if fast {
		llmrouter.WarnFastDowngrade(a.provider, a.model, out.ServiceTier)
	}
	return out, resp.StatusCode, nil
}
