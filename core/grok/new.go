package grok

import (
	"context"
	"fmt"
	"net/http"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
	oauthlogingrok "github.com/pardnchiu/go-llm-router/core/oauth/login/grok"
)

type Agent struct {
	httpClient *http.Client
	model      string
	provider   string
	apiKey     string
	token      *llmrouter.GrokToken
}

func New(config llmrouter.Config) (*Agent, error) {
	a := &Agent{
		httpClient: llmrouter.NewStreamHTTPClient(),
		model:      config.Model,
	}
	if token, ok := config.Token.(*llmrouter.GrokToken); ok && token != nil {
		a.provider = llmrouter.PROVIDER_GROK
		a.token = token
		return a, nil
	}
	if config.APIKey == "" {
		return nil, fmt.Errorf("[Invalid] grok: New: APIKey or Token is required")
	}
	a.provider = llmrouter.PROVIDER_XAI
	a.apiKey = config.APIKey
	a.httpClient = llmrouter.WithUserAgent(a.httpClient)
	return a, nil
}

func (a *Agent) Name() string {
	return a.provider + "@" + a.model
}

func (a *Agent) headers(ctx context.Context) (map[string]string, error) {
	auth := "Bearer " + a.apiKey
	if a.token != nil {
		token, err := oauthlogingrok.EnsureFresh(ctx, a.token)
		if err != nil {
			return nil, fmt.Errorf("oauthlogingrok: EnsureFresh: %w", err)
		}
		a.token = token
		auth = "Bearer " + token.AccessToken
	}
	return map[string]string{
		"Authorization": auth,
		"Content-Type":  "application/json",
	}, nil
}
