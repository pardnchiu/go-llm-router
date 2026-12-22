package claude

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
	go_pkg_http "github.com/pardnchiu/go-pkg/http"
)

const (
	modelsAPI = "https://api.anthropic.com/v1/models"
)

func Models(ctx context.Context, config llmrouter.Config, filter llmrouter.ModelFilter) ([]string, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("Models: APIKey is required")
	}

	client := llmrouter.WithUserAgent(&http.Client{Timeout: llmrouter.TimeoutHTTPShort})
	data, status, err := go_pkg_http.GET[llmrouter.Models](ctx, client, modelsAPI, map[string]string{
		"x-api-key":         config.APIKey,
		"anthropic-version": "2023-06-01",
	})
	if err != nil {
		return nil, fmt.Errorf("github.com/pardnchiu/go-pkg/http: GET: %w", err)
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("github.com/pardnchiu/go-pkg/http: GET: http %d", status)
	}

	ids := make([]string, 0, len(data.Data))
	for _, m := range data.Data {
		id := strings.TrimSpace(m.ID)
		if id == "" {
			continue
		}
		if filter.TextOnly && !llmrouter.IsTextModel(id) {
			continue
		}
		ids = append(ids, id)
	}
	return ids, nil
}
