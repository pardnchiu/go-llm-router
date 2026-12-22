package deepseek

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
	go_pkg_http "github.com/pardnchiu/go-pkg/http"
)

const balanceAPI = "https://api.deepseek.com/user/balance"

type balanceResponse struct {
	IsAvailable  bool `json:"is_available"`
	BalanceInfos []struct {
		Currency     string `json:"currency"`
		TotalBalance string `json:"total_balance"`
	} `json:"balance_infos"`
}

func Usage(ctx context.Context, config llmrouter.Config) (llmrouter.UsageRemaining, error) {
	if config.APIKey == "" {
		return llmrouter.UsageRemaining{}, fmt.Errorf("Usage: APIKey is required")
	}

	client := llmrouter.WithUserAgent(&http.Client{Timeout: llmrouter.TimeoutHTTPShort})
	data, status, err := go_pkg_http.GET[balanceResponse](ctx, client, balanceAPI, map[string]string{
		"Authorization": "Bearer " + config.APIKey,
	})
	if err != nil {
		return llmrouter.UsageRemaining{}, fmt.Errorf("github.com/pardnchiu/go-pkg/http: GET: %w", err)
	}
	if status != http.StatusOK {
		return llmrouter.UsageRemaining{}, fmt.Errorf("github.com/pardnchiu/go-pkg/http: GET: http %d", status)
	}
	if len(data.BalanceInfos) == 0 {
		return llmrouter.UsageRemaining{}, fmt.Errorf("no balance_infos returned")
	}

	balance, err := strconv.ParseFloat(data.BalanceInfos[0].TotalBalance, 64)
	if err != nil {
		return llmrouter.UsageRemaining{}, fmt.Errorf("strconv.ParseFloat: %w", err)
	}
	return llmrouter.UsageRemaining{Balance: &balance}, nil
}
