# 快速開始

安裝 `go-llm-router`，用 `provider@model` 取得 Agent，並送出第一個請求。

## 需求

- Go 1.25 以上
- `github.com/pardnchiu/go-pkg` v0.13.14（唯一直接相依，`go get` 時自動取得）
- 目標供應商的憑證：API 金鑰、Copilot／Codex／Grok 的 OAuth 權杖，或 CLI 供應商所需、位於 `PATH` 且已登入的 CLI（`claude-code` 用 `claude`、`agy` 用 `agy`，兩者皆需 `EnableBinary: true`）
- `core/oauth` 透過 go-pkg keychain 保存權杖：darwin 用 macOS Keychain，其他平台用 `secret-tool`，失敗時退回 `.secrets` 檔

## 安裝

```bash
go get github.com/pardnchiu/go-llm-router
```

從原始碼建置：

```bash
git clone https://github.com/pardnchiu/go-llm-router.git
cd go-llm-router
go build ./...
```

## 送出第一個請求

`Send` 固定五個參數：context、訊息、工具定義（可傳 `nil`）、`Reasoning` 等級、`Mode`。所有供應商共用這組簽名，換模型不必改請求迴圈。

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/pardnchiu/go-llm-router/core"
	"github.com/pardnchiu/go-llm-router/core/router"
)

func main() {
	agent, err := router.New(router.Config{
		Name:   "claude@claude-opus-5",
		APIKey: os.Getenv("ANTHROPIC_API_KEY"),
	})
	if err != nil {
		log.Fatalf("router.New: %v", err)
	}

	out, code, err := agent.Send(context.Background(),
		[]llmrouter.Message{{Role: "user", Content: "用一句話說明 Go 的 generics。"}},
		nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
	if err != nil {
		log.Fatalf("Send: http %d: %v", code, err)
	}
	if len(out.Choices) == 0 {
		log.Fatal("no choices returned")
	}

	fmt.Println(out.Choices[0].Message.Content)
	fmt.Printf("input=%d output=%d cache_read=%d\n",
		out.Usage.Input, out.Usage.Output, out.Usage.CacheRead)
}
```

錯誤回傳會同時帶上游 HTTP 狀態碼，因此重試策略可以直接依 `code` 判斷，不需要解析錯誤字串。

## 遇到 429 或逾時改用下一家供應商
每個轉接層都把上游狀態碼放在 `code` 回傳，備援鏈只是呼叫端自己的一個迴圈。[`llmrouter.HTTPErrorLabel`](/zh/api-reference-decisions#httperrorlabel) 把狀態碼與錯誤歸類：`Unavailable` 涵蓋 429、503、529 與完全沒有回應，`Timeout` 涵蓋 408、504、524 與 context 逾時。下面的迴圈只在這兩類時改試下一個 `provider@model`；其他類別立即回傳，金鑰錯誤或請求格式錯誤才不會被下一家供應商掩蓋。
```go
func sendWithFallback(ctx context.Context, names []string, keys map[string]string, msgs []llmrouter.Message, perAttempt time.Duration) (*llmrouter.Output, error) {
	var lastErr error
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		agent, err := router.New(router.Config{Name: name, APIKey: keys[name]})
		if err != nil {
			return nil, err
		}
		attemptCtx, cancel := context.WithTimeout(ctx, perAttempt)
		out, code, err := agent.Send(attemptCtx, msgs, nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
		cancel()
		if err == nil {
			return out, nil
		}
		lastErr = fmt.Errorf("%s: http %d: %w", agent.Name(), code, err)
		switch llmrouter.HTTPErrorLabel(code, err) {
		case "Timeout", "Unavailable":
			continue
		default:
			return nil, lastErr
		}
	}
	return nil, lastErr
}
```
```go
names := []string{"openai@gpt-5.1", "gemini@gemini-3-pro", "deepseek@deepseek-chat"}
keys := map[string]string{
	"openai@gpt-5.1":         os.Getenv("OPENAI_API_KEY"),
	"gemini@gemini-3-pro":    os.Getenv("GEMINI_API_KEY"),
	"deepseek@deepseek-chat": os.Getenv("DEEPSEEK_API_KEY"),
}
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
defer cancel()
out, err := sendWithFallback(ctx, names, keys,
	[]llmrouter.Message{{Role: "user", Content: "Summarize Go generics in one sentence."}},
	30*time.Second)
```

每次嘗試有自己的期限，外層 `ctx` 限制整條鏈的總時間，單一供應商卡住也不會耗盡全部時間。`names` 的順序就是你的成本與品質優先序：`router.New` 與 `Send` 不會自行重試或切換供應商。
這個迴圈該放在程式內，還是另外部署 gateway 服務，屬於部署上的取捨，請見 [LLM gateway 與 LLM router 的差別](https://pardn.io/zh/guides/llm-gateway-vs-router/)。
## 下一步

- [模型路由](/zh/core-concepts-routing)：改 `Name` 就能換供應商
- [串流](/zh/core-concepts-streaming)：以事件形式接收回應
- [模型篩選](/zh/core-concepts-model-filters)：列出供應商提供的模型
- [供應商憑證](/zh/configuration)：各供應商需要的欄位
