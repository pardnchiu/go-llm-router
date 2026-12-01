package codex

import (
	"context"
	"fmt"
	"net/http"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
	oauthlogincodex "github.com/pardnchiu/go-llm-router/core/oauth/login/codex"
)

type Agent struct {
	httpClient *http.Client
	model      string

	token *llmrouter.CodexToken
}

func New(config llmrouter.Config) (*Agent, error) {
	token, ok := config.Token.(*llmrouter.CodexToken)
	if !ok || token == nil {
		return nil, fmt.Errorf("[Invalid] codex: New: Token is required")
	}

	return &Agent{
		httpClient: llmrouter.NewStreamHTTPClient(),
		model:      config.Model,
		token:      token,
	}, nil
}

func (a *Agent) Name() string {
	return llmrouter.PROVIDER_CODEX + "@" + a.model
}

func (a *Agent) authHeader(ctx context.Context) (string, error) {
	token, err := oauthlogincodex.EnsureFresh(ctx, a.token)
	if err != nil {
		return "", fmt.Errorf("oauthlogincodex.EnsureFresh: %w", err)
	}
	a.token = token
	return "Bearer " + token.AccessToken, nil
}
