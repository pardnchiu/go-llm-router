package claude

import (
	"fmt"
	"net/http"
	"strings"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
)

type Agent struct {
	httpClient *http.Client
	model      string
	apiKey     string
}

func New(config llmrouter.Config) (*Agent, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("claude.New: APIKey is required")
	}

	return &Agent{
		httpClient: llmrouter.WithUserAgent(llmrouter.NewHTTPClient()),
		model:      config.Model,
		apiKey:     config.APIKey,
	}, nil
}

func (a *Agent) Name() string {
	return llmrouter.PROVIDER_CLAUDE + "@" + a.model
}

func (a *Agent) maxOutputTokens() int {
	switch {
	case strings.HasPrefix(a.model, "claude-opus-4-6"),
		strings.HasPrefix(a.model, "claude-opus-4-7"):
		return 128000
	case strings.HasPrefix(a.model, "claude-opus-4-1-"),
		strings.HasPrefix(a.model, "claude-opus-4-2"):
		return 32000
	}
	return 64000
}
