# 介面與工廠

Agent 介面、`router` 工廠，以及各供應商套件的匯出。所有型別位於 `github.com/pardnchiu/go-llm-router/core`（該目錄宣告的 package 名為 `llmrouter`），工廠位於 `core/router`。

## 介面

```go
type Agent interface {
	Name() string
	Send(ctx context.Context, messages []Message, toolDefs []Tool, reasoning Reasoning, mode Mode) (*Output, int, error)
}

type StreamAgent interface {
	SendStream(ctx context.Context, messages []Message, toolDefs []Tool, reasoning Reasoning, mode Mode) (<-chan StreamEvent, error)
}

type ReasoningAgent interface {
	ReasoningLimits() (min, max Reasoning)
}

type ImageAgent interface {
	GenerateImage(ctx context.Context, prompt string, opts ImageOptions) (*ImageResult, error)
}

type STTAgent interface {
	Transcribe(ctx context.Context, audio []byte, opts STTOptions) (*STTResult, error)
}

type TTSAgent interface {
	Speak(ctx context.Context, text string, opts TTSOptions) (*TTSResult, error)
}

type DecisionAgent interface {
	Decide(ctx context.Context, state any, questions map[string]DecisionQuestion) (*DecisionResult, error)
}
```

## router

| 符號 | 簽名 | 說明 |
|---|---|---|
| `router.Config` | `struct{ Name, APIKey string; Token any; BaseURL, AccountID, GatewayID string; EnableBinary bool; StateDir string }` | `Name` 為 `provider@model`；`EnableBinary`／`StateDir` 僅用於 `claude-code@` 與 `agy@` |
| `router.New` | `func(config Config) (llmrouter.Agent, error)` | 依前綴建構 Agent；未知前綴且含 `@` 時改寫為 `compat[<prefix>]@<model>` |
| `router.NewDecision` | `func(config Config) (llmrouter.DecisionAgent, error)` | 以 `Name` 與 `APIKey` 建構 `typesafe@` 或 `openrouter@` 的決策 agent；其他前綴回傳 `[Invalid] router.NewDecision: ...` |

## 供應商名稱

`core` 為每個供應商前綴宣告一個常數，不含結尾的 `@`。以 `llmrouter.PROVIDER_GEMINI + "@" + model` 組出名稱；`Providers()` 回傳 `compat` 以外的所有對話前綴，依 CLI（`claude-code`、`agy`）→ OAuth（`codex`、`grok`、`copilot`）→ API key（`claude`、`openai`、`gemini`、`xai`、`openrouter`、`deepseek`、`mistral`、`nvidia`、`ollama-cloud`、`cloudflare`）分組排列，不含 `typesafe`。

| 常數 | 值 |
|---|---|
| `PROVIDER_CLAUDE_CODE` | `claude-code` |
| `PROVIDER_AGY` | `agy` |
| `PROVIDER_CODEX` | `codex` |
| `PROVIDER_GROK` | `grok`（xAI OAuth 訂閱） |
| `PROVIDER_COPILOT` | `copilot` |
| `PROVIDER_CLAUDE` | `claude` |
| `PROVIDER_OPENAI` | `openai` |
| `PROVIDER_GEMINI` | `gemini` |
| `PROVIDER_XAI` | `xai`（xAI API key） |
| `PROVIDER_OPENROUTER` | `openrouter` |
| `PROVIDER_DEEPSEEK` | `deepseek` |
| `PROVIDER_MISTRAL` | `mistral` |
| `PROVIDER_NVIDIA` | `nvidia` |
| `PROVIDER_OLLAMA_CLOUD` | `ollama-cloud` |
| `PROVIDER_CLOUDFLARE` | `cloudflare` |
| `PROVIDER_COMPAT` | `compat` |
| `PROVIDER_TYPESAFE` | `typesafe`（僅決策，經 `router.NewDecision`） |

## 供應商套件

每個供應商套件皆提供 `New(llmrouter.Config) (*Agent, error)`、`(*Agent).Name()` 與 `Models(ctx, llmrouter.Config, llmrouter.ModelFilter) ([]string, error)`。`core/api_key/compat` 沒有 `Models`；`claudecode.Models`、`agy.Models`、`typesafe.Models` 只接受 `(ctx, llmrouter.Config)`，不接受篩選條件。`core/api_key/typesafe` 只做決策：其 `Agent` 有 `Name` 與 `Decide`，沒有 `Send`。`core/grok` 服務兩個前綴：`grok.New` 帶 `Token`（`*llmrouter.GrokToken`）時回報 `grok@<model>`，否則需要 `APIKey` 並回報 `xai@<model>`；兩者呼叫同一組 xAI API，只差 `Authorization` header。

| 套件 | 前綴 | 額外匯出 |
|---|---|---|
| `core/oauth/binary/claudecode` | `claude-code@` | `Usage`、`CheckBinary`、`Is` |
| `core/oauth/binary/agy` | `agy@` | `Usage`、`CheckBinary`、`Is`；`agy -p /usage` 表格標籤 `QUOTA_*` |
| `core/oauth/codex` | `codex@` | `Usage` |
| `core/grok` | `grok@`（`Token`）/ `xai@`（`APIKey`） | `Usage`、`SupportsXSearch` |
| `core/oauth/copilot` | `copilot@` | `Usage`、`ModelInfos` |
| `core/api_key/claude` | `claude@` | Messages API 傳輸型別 `Output`、`Content` |
| `core/api_key/openai` | `openai@` | `ImageInput`、`ReadImageStream`、`ImageInstructions` |
| `core/api_key/gemini` | `gemini@` | `ModelInfos`；`:generateContent` 傳輸型別 `Content`、`Part`、`InlineData`、`FunctionCall`、`FunctionResponse`、`Output` |
| `core/api_key/openrouter` | `openrouter@` | `Usage`；`(*Agent).Decide` |
| `core/api_key/deepseek` | `deepseek@` | `Usage` |
| `core/api_key/mistral` | `mistral@` | `ModelInfos` |
| `core/api_key/nvidia` | `nvidia@` | — |
| `core/api_key/ollamacloud` | `ollama-cloud@` | — |
| `core/api_key/cloudflare` | `cloudflare@` | — |
| `core/api_key/compat` | `compat@` / `compat[name]@` | — |
| `core/api_key/typesafe` | `typesafe@`（經 `router.NewDecision`） | `(*Agent).Decide` |

`core/oauth/binary/agy` 另外匯出驅動 CLI 用的常數：

| 常數 | 值 | 意義 |
|---|---|---|
| `AGENT_PLAIN` / `AGENT_TOOL` | `go-llm-router-plain` / `go-llm-router-tool` | 寫入暫存 workspace 並傳給 `--agent` 的自訂 agent 名稱（不含／含工具定義） |
| `IDLE_TIMEOUT` / `REAP_INTERVAL` | `15 * time.Minute` / `time.Minute` | 每個 session 的程序閒置超過 `IDLE_TIMEOUT` 即回收；回收檢查間隔為 `REAP_INTERVAL` |
| `STDERR_LIMIT` / `MAX_OUTPUT_LINE` | `8 << 10` / `64 << 20` | 錯誤訊息保留的 CLI stderr 位元組數／可接受的最長 stream-json 行 |
| `STATUS_SUCCESS` | `SUCCESS` | 成功回合的 `result.status`；其他狀態轉為 `[Upstream]` 錯誤 |
| `STEP_STATE_DONE` / `EVENT_STEP_UPDATE` / `EVENT_RESULT` | `DONE` / `step_update` / `result` | stream-json 事件名稱；用量由狀態為 `DONE` 的 `step_update` 加總，收到 `result` 即結束該回合 |
| `QUOTA_GROUP_GEMINI` / `QUOTA_GROUP_OTHER` | `Gemini Models` / `Claude and GPT models` | `agy -p /usage` 的額度群組；`gemini*` 模型由 `Usage` 讀 Gemini 群組 |
| `QUOTA_FIVE_HOUR` / `QUOTA_WEEK` | `Five Hour Limit Remaining` / `Weekly Limit Remaining` | 讀入 `UsageRemaining.FiveHour` / `Week` 的列 |

各 Go 套件名即路徑最後一段（`claudecode`、`agy`、`codex`、`grok`、`copilot`、`ollamacloud`、`openrouter`...），import 不需要 alias。

## 共用傳輸輔助

沒有前綴、由多個轉接層匯入的套件。

| 套件 | 使用者 | 匯出 |
|---|---|---|
| `core/oauth/copilot/response`（package `response`；import alias `oauthcopilotresponse`） | `openai`、`codex`、`copilot`、`grok` / `xai` | `ConvertInput`、`ConvertTools`、`ConvertOutput`；Responses API 傳輸型別 `Output`、`ToolCall` |
| `core/oauth/binary/texttool` | `claude-code`、`agy` | 包裝 CLI 的供應商共用的文字工具呼叫協定：`ParseReply`、`ErrEmptyReply`、`SplitSystem`、`SpecOf`、`RenderTools`、`Fingerprint`、`Fingerprints`、`ToolNames`、`AnswerIndex`、`AnswerText`、`ContentText`、`Writer`、`WriteInitial`、`WriteMessages`、`BasePrompt`、`ProtocolPrompt`、`DEFAULT_TOOL` |

`core/grok` 對 `https://api.x.ai/v1/responses` 一律要求串流，因此非串流 `Send` 也是讀取 SSE 再組成單一 `Output` 回傳。至少有一個 function 工具且 `grok.SupportsXSearch(model)` 為 true（`imagine` 以外的 `grok-*` 模型）時，請求會附加 `{"type":"x_search"}`。request body 組裝與 SSE 解析皆為套件內部實作。

## 相關頁面

- [Agent 契約](/zh/core-concepts)：能力為何拆成獨立介面
