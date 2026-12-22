package compat

import (
	"fmt"
	"net/http"
	"strings"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
)

type Agent struct {
	httpClient *http.Client
	model      string
	baseURL    string
	apiKey     string
	prefix     string
}

const (
	defaultBaseURL = "http://localhost:11434/v1"
)

func New(config llmrouter.Config) (*Agent, error) {
	if config.Model == "" {
		return nil, fmt.Errorf("compat.New: Model is required")
	}

	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	baseURL = strings.TrimRight(baseURL, "/")

	prefix := config.Prefix
	if prefix == "" {
		prefix = llmrouter.PROVIDER_COMPAT + "@"
	}

	return &Agent{
		httpClient: llmrouter.WithUserAgent(&http.Client{Timeout: llmrouter.TimeoutHTTPLong}),
		model:      config.Model,
		baseURL:    baseURL,
		apiKey:     config.APIKey,
		prefix:     prefix,
	}, nil
}

func (a *Agent) Name() string {
	return a.prefix + a.model
}
