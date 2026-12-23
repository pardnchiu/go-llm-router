# 輔助函式

Agent 介面之外的獨立輔助函式。

## HTTP 與模型判斷

| 符號 | 簽名 | 說明 |
|---|---|---|
| `NewHTTPClient` | `func() *http.Client` | 整體 timeout 為 `TimeoutHTTPLong`（15 分鐘） |
| `NewStreamHTTPClient` | `func() *http.Client` | 整體 timeout 為 `TimeoutHTTPLong`，並在複製的 `http.DefaultTransport` 上設 `TimeoutHTTPShort`（15 秒）response header timeout；`codex`、`grok` / `xai` 與 Codex／Grok OAuth 請求使用 |
| `SupportTemperature` | `func(providerName, model string) bool` | Claude、`gpt-5` 系列、`deepseek-reasoner`、Gemini preview 不接受 |
| `ResponsesAPI` | `func(providerName, model string) bool` | 決定走 Responses 或 Chat Completions；`openai` 走 Responses 時，system 訊息以開頭的 `developer` input 項目送出；`copilot` 僅在模型的 `supported_endpoints` 未列 `/responses` 與 `/chat/completions` 時採用 |
| `summary.VoiceReply`（`core/api_key/gemini/summary`） | `func(ctx context.Context, text string) (string, error)` | 超過 320 字元時以 Gemini 壓成可朗讀版本 |

## 時間常數

| 符號 | 值 | 用途 |
|---|---|---|
| `TimeoutHTTPShort` | 15 秒 | Response header timeout、模型清單／用量查詢、OAuth callback server 讀寫、Copilot 模型查詢與 device flow 輪詢 client |
| `TimeoutHTTPLong` | 15 分鐘 | 請求 client 的整體 timeout |
| `TimeoutWait` | 10 分鐘 | Device code 輪詢上限（Codex、Copilot）與 Gemini 串流閒置窗口 |
| `IntervalBackoff` | 5 秒 | 伺服器未給 device code 輪詢間隔時的預設值，以及 Copilot 收到 `slow_down` 時增加的間隔 |
| `ExpiryToken` | 1 小時 | Codex／Grok 權杖回應未帶 `expires_in` 時的效期，以及 Gemini context cache TTL |
| `ExpirySafety` | 60 秒 | 權杖提前刷新、Gemini 快取提前視為過期的緩衝 |

## Session

| 符號 | 簽名 | 說明 |
|---|---|---|
| `WithSessionID` | `func(ctx context.Context, id string) context.Context` | 附加去除空白後的 session ID；ID 為空時原樣回傳 `ctx` |
| `SessionID` | `func(ctx context.Context) string` | 已附加的 ID，沒有則回 `""` |
| `SessionUUID` | `func(ctx context.Context) string` | 以 SHA-256 雜湊 ID 並格式化為 UUID；未附加 ID 時回 `""` |
| `WithCacheTTL` | `func(ctx context.Context, ttl string) context.Context` | 附加去除空白後的 prompt 快取 TTL（如 `"1h"`）；值為空時原樣回傳 `ctx` |
| `CacheTTL` | `func(ctx context.Context) string` | 已附加的 TTL，沒有則回 `""` |

## Temperature

| 符號 | 簽名 | 說明 |
|---|---|---|
| `Temperature` | `int` | `TemperatureNone`、`TemperatureLow`、`TemperatureMedium`、`TemperatureHigh` |
| `WithTemperature` | `func(ctx context.Context, t Temperature) context.Context` | 為該次請求掛上 temperature 覆寫 |
| `ApplyTemperature` | `func(ctx context.Context, body map[string]any)` | 依 context 改寫或移除 `body["temperature"]`；body 沒有 `temperature` 時不動作 |
| `TEMPERATURE_LOW` / `TEMPERATURE_MEDIUM` / `TEMPERATURE_HIGH` | `const` | 0.3（供應商預設）／0.7／0.9 |

## 應用識別與 User-Agent

套用於各 API 金鑰供應商請求的程序全域應用識別設定。

| 符號 | 簽名／值 | 說明 |
|---|---|---|
| `DEFAULT_APP_NAME` | `"pardnchiu/go-llm-router"` | 未呼叫 `SetApp` 時的預設 `App.Name` |
| `DEFAULT_APP_URL` | `"https://github.com/pardnchiu/go-llm-router"` | 未呼叫 `SetApp` 時的預設 `App.URL` |
| `App` | `struct { Name, URL string }` | 由 `CurrentApp` 回傳的應用識別結構 |
| `SetApp` | `func(name, url string)` | 以原子操作設定全域 `App` 識別（自動去除前後空白）；`name` 為空時忽略 |
| `CurrentApp` | `func() App` | 回傳已設定的 `App`，未設定時回傳 `{DEFAULT_APP_NAME, DEFAULT_APP_URL}` |
| `WithUserAgent` | `func(client *http.Client) *http.Client` | 回傳 `client` 淺拷貝並包裝 `Transport`，在請求未設 `User-Agent` 時自動帶入 `CurrentApp().Name` |

- API 金鑰供應商（`claude`、`openai`、`gemini`、`deepseek`、`mistral`、`nvidia`、`ollamacloud`、`cloudflare`、`compat`、`typesafe`，以及 `core/grok` 的 `xai` API 金鑰模式）均以 `WithUserAgent` 包裝 HTTP client。
- `openrouter` 於對話、模型清單與用量查詢請求同步送出 `User-Agent`、`X-OpenRouter-Title` 與 `HTTP-Referer`（`App.URL` 非空時）。
- OAuth 權杖供應商（`codex`、`copilot` 與 `grok` OAuth 模式）不套用 `WithUserAgent`。

## 請求輔助函式

| 符號 | 簽名 | 說明 |
|---|---|---|
| `WithPreloadTools` | `func(ctx context.Context, names []string) context.Context` | `claude-code` 與 `agy` 預先內嵌 schema 的工具名稱；空清單回傳原 `ctx` |
| `PreloadTools` | `func(ctx context.Context) []string` | 已掛上的名稱，沒有則為 `nil` |
| `StripReasoning` | `func(messages []Message) []Message` | 複製 `messages` 並清空 `ReasoningContent`；OpenAI 相容供應商與 `copilot` 送出前套用 |

## 相關頁面

- [對話快取鍵](/zh/core-concepts-sessions)：哪些供應商使用此鍵與 TTL
- [覆寫 Temperature](/zh/core-concepts-temperature)：哪些供應商會送 `temperature`
