# 供應商憑證

各供應商前綴需要哪些 `router.Config` 欄位。

## router.Config

函式庫本身不讀任何環境變數，憑證一律由呼叫端傳入。

```go
type Config struct {
	Name    string // provider@model
	APIKey  string
	Token   any    // *llmrouter.CopilotToken / *llmrouter.CodexToken / *llmrouter.GrokToken
	BaseURL string // compat 端點
	AccountID string // cloudflare
	GatewayID string // cloudflare
	EnableBinary bool   // claude-code、agy
	StateDir     string // claude-code、agy
}
```

## 各供應商需要的欄位

| 前綴 | 必要欄位 | 備註 |
|---|---|---|
| `claude-code@` | `EnableBinary: true` | 需要 `PATH` 中已登入的 `claude` CLI；選填 `StateDir` 保存 session。未設 `EnableBinary` 時 `New` 回 `[Denied] claudecode: New: EnableBinary is required` |
| `agy@` | `EnableBinary: true` | 需要 `PATH` 中已登入的 Antigravity CLI `agy`；選填 `StateDir` 保存 session。僅支援文字，圖片會被捨棄。未設 `EnableBinary` 時 `New` 回 `[Denied] agy: New: EnableBinary is required` |
| `codex@` | `Token`（`*llmrouter.CodexToken`） | 帶 `ChatGPT-Account-Id` header；缺權杖時回 `[Invalid] codex: New: Token is required` |
| `grok@` | `Token`（`*llmrouter.GrokToken`） | xAI OAuth 訂閱 |
| `copilot@` | `Token`（`*llmrouter.CopilotToken`） | 另需換取短期 session token |
| `claude@` | `APIKey` | — |
| `openai@` | `APIKey` | 新世代模型自動改走 Responses API |
| `gemini@` | `APIKey` | 前綴達 4096 token 時自動建立 `cachedContents` |
| `xai@` | `APIKey` | console.x.ai 的 API key；與 `grok@` 同一套件。`APIKey` 與 `Token` 皆未提供時 `New` 回 `[Invalid] grok: New: APIKey or Token is required` |
| `deepseek@` | `APIKey` | — |
| `mistral@` | `APIKey` | — |
| `nvidia@` | `APIKey` | — |
| `ollama-cloud@` | `APIKey` | — |
| `openrouter@` | `APIKey` | — |
| `cloudflare@` | `APIKey` + `AccountID` | 走 AI Gateway；`GatewayID` 選填，留空時預設 `default` |
| `compat@` / `compat[name]@` | `BaseURL` | `BaseURL` 留空時預設 `http://localhost:11434/v1`；`APIKey` 選填，留空時不送 `Authorization` header |
| `typesafe@` | `APIKey` | 以 `router.NewDecision` 建立，不走 `router.New`；key 由 `console.typesafe.ai/keys` 取得 |

## 相關頁面

- [Claude Code CLI](/zh/core-concepts-claude-code)：`EnableBinary` 與 `StateDir`
- [OAuth 權杖](/zh/configuration-oauth)：取得 Copilot／Codex／Grok 的 `Token`
- [自訂端點](/zh/configuration-endpoints)：`BaseURL`、`AccountID`、`GatewayID` 範例
