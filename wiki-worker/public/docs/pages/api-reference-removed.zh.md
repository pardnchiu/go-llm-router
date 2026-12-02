# 已移除 API

已不存在的匯出符號、移除它們的版本，以及替代做法。

## v1.0.0

v1.0.0 依驗證方式重新分組供應商套件，把三個 Grok 套件合併為 `core/grok`，並對調 Grok 供應商名稱（`grok@` 改為 OAuth 訂閱、`xai@` 為 API key；`grok-oauth@` 不再被辨識，會落入 router 的 compat fallback）。下列搬移的套件除非該列另有說明，匯出內容在新路徑下維持不變。

| 符號 | 套件 | 狀態 | 最後存在版本 | 替代做法 |
|---|---|---|---|---|
| `PROVIDER_GROK_OAUTH` | `core` | 移除於 v1.0.0 | v0.10.5 | `llmrouter.PROVIDER_GROK`（`grok`，OAuth）；API key 供應商改為 `llmrouter.PROVIDER_XAI`（`xai`） |
| `Config.EnableClaude` | `core`、`core/router` | 移除於 v1.0.0（更名） | v0.10.5 | `Config.EnableBinary`，`claude-code@` 與 `agy@` 皆需要 |
| `New`、`Models`、`Usage`、`Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/grokOauth`（package `grokoauth`） | 移除於 v1.0.0 | v0.10.5 | `core/grok` 的 `grok.New`（帶 `Token`）、`grok.Models`、`grok.Usage` |
| `RequestImage` | `core/grok` | 移除於 v1.0.0 | v0.10.5 | `(*grok.Agent).GenerateImage` |
| `ResponsesAPI`、`BuildBody`、`ParseSSEStream` | `core/xai` | 移除於 v1.0.0 | v0.10.5 | 無公開替代；改為 `core/grok` 內部實作 |
| `SupportsXSearch` | `core/xai` | 移除於 v1.0.0（搬移） | v0.10.5 | `grok.SupportsXSearch` |
| `Content`、`Output`、`Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/claude` | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/api_key/claude` |
| `ImageInput`、`ReadImageStream`、`Agent.Name`、`Agent.Send`、`Agent.SendStream`、`Agent.Speak`、`Agent.Transcribe` | `core/openai` | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/api_key/openai` |
| `Content`、`FunctionCall`、`FunctionResponse`、`InlineData`、`ModelInfos`、`Output`、`Part`、`Agent.Name`、`Agent.Send`、`Agent.SendStream`、`Agent.Speak`、`Agent.Transcribe` | `core/gemini` | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/api_key/gemini` |
| `VoiceReply` | `core/gemini/summary` | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/api_key/gemini/summary` |
| `Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/deepseek` | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/api_key/deepseek` |
| `ModelInfos`、`Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/mistral` | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/api_key/mistral` |
| `Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/nvidia` | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/api_key/nvidia` |
| `Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/cloudflare` | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/api_key/cloudflare` |
| `Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/compat` | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/api_key/compat` |
| `Agent.Decide`、`Agent.Name` | `core/typesafe` | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/api_key/typesafe` |
| `Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/ollamaCloud` | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/api_key/ollamacloud` |
| `Agent.Decide`、`Agent.Name`、`Agent.Send`、`Agent.SendStream`、`Agent.Speak`、`Agent.Transcribe` | `core/openRouter` | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/api_key/openrouter` |
| `CheckBinary`、`Is`、`Agent.Name`、`Agent.Send`、`limitedBuffer.String`、`limitedBuffer.Write` | `core/claudeCode`（package `claudeCode`） | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/oauth/binary/claudecode`（package `claudecode`）；文字工具呼叫協定位於 `core/oauth/binary/texttool` |
| `Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/openaiCodex`（package `openaicodex`） | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/oauth/codex`（package `codex`） |
| `ModelInfos`、`Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/copilot` | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/oauth/copilot` |
| `ConvertInput`、`ConvertOutput`、`ConvertTools`、`Output`、`ToolCall` | `core/copilot/response`（package `copilotResponse`） | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/oauth/copilot/response`（package `response`，alias `oauthcopilotresponse`） |
| `ClearToken`、`DeviceCode`、`EnsureFresh`、`HasToken`、`Load`、`Login`、`LoginWithCallback`、`LoginWithDeviceCode` | `core/oauth/codex`（package `oauthCodex`） | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/oauth/login/codex`（package `codex`，alias `oauthlogincodex`） |
| `ClearToken`、`DeviceCode`、`EnsureFreshSession`、`GopilotAccessToken`、`HasToken`、`Load`、`LoginWithCallback` | `core/oauth/copilot`（package `oauthCopilot`） | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/oauth/login/copilot`（package `copilot`，alias `oauthlogincopilot`） |
| `ClearToken`、`EnsureFresh`、`HasToken`、`Load`、`LoginWithCallback`、`Submit` | `core/oauth/grok`（package `oauthGrok`） | 移除於 v1.0.0（搬移） | v0.10.5 | 同名符號移至 `core/oauth/login/grok`（package `grok`，alias `oauthlogingrok`） |

## v0.9.3

| 符號 | 套件 | 狀態 | 最後存在版本 | 替代做法 |
|---|---|---|---|---|
| `Usage` | `core/ollamaCloud` | 移除於 v0.9.3 | v0.9.2 | 無公開替代；Ollama Cloud 自 2026-08-31 計價調整後改為回報花費而非額度上限 |

## v0.9.0

v0.9.0 把供應商名稱收斂為 `core` 的共用常數；`Name()` 輸出不變。

| 符號 | 套件 | 狀態 | 最後存在版本 | 替代做法 |
|---|---|---|---|---|
| `Prefix` | `core/claude` | 移除於 v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_CLAUDE + "@"` |
| `Prefix` | `core/cloudflare` | 移除於 v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_CLOUDFLARE + "@"` |
| `Prefix` | `core/copilot` | 移除於 v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_COPILOT + "@"` |
| `Prefix` | `core/deepseek` | 移除於 v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_DEEPSEEK + "@"` |
| `Prefix` | `core/gemini` | 移除於 v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_GEMINI + "@"` |
| `Prefix` | `core/grok` | 移除於 v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_GROK + "@"` |
| `Prefix` | `core/grokOauth` | 移除於 v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_GROK_OAUTH + "@"` |
| `Prefix` | `core/mistral` | 移除於 v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_MISTRAL + "@"` |
| `Prefix` | `core/nvidia` | 移除於 v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_NVIDIA + "@"` |
| `Prefix` | `core/ollamaCloud` | 移除於 v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_OLLAMA_CLOUD + "@"` |
| `Prefix` | `core/openRouter` | 移除於 v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_OPENROUTER + "@"` |
| `Prefix` | `core/openai` | 移除於 v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_OPENAI + "@"` |
| `Prefix` | `core/openaiCodex` | 移除於 v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_CODEX + "@"` |

## v0.5.3

| 符號 | 套件 | 狀態 | 最後存在版本 | 替代做法 |
|---|---|---|---|---|
| `ImageOptions` | `core/openaiCodex` | 移除於 v0.5.3 | v0.5.2 | 透過 `ImageAgent.GenerateImage` 使用所有圖片供應商共用的 `llmrouter.ImageOptions` |

## v0.3.0

v0.3.0 以型別化的 `llmrouter.Reasoning` 取代字串形式的推理等級，字串輔助函式一併移除。

| 符號 | 套件 | 狀態 | 最後存在版本 | 替代做法 |
|---|---|---|---|---|
| `ReasoningDisabled` | `core` | 移除於 v0.3.0 | v0.2.0 | 與 `ReasoningNone` 比較 |
| `ClampReasoningLevel` | `core` | 移除於 v0.3.0 | v0.2.0 | `ClampReasoning` |
| `FloorReasoningLevel` | `core` | 移除於 v0.3.0 | v0.2.0 | `ClampReasoning` |
| `MinReasoningLevel` | `core` | 移除於 v0.3.0 | v0.2.0 | `ReasoningAgent.ReasoningLimits`（下限） |
| `MaxReasoningLevel` | `core` | 移除於 v0.3.0 | v0.2.0 | `ReasoningAgent.ReasoningLimits`（上限） |
| `SupportReasoningEffort` | `core` | 移除於 v0.3.0 | v0.2.0 | `ReasoningAgent` 型別斷言 |
| `SupportsReasoningSwitch` | `core` | 移除於 v0.3.0 | v0.2.0 | `ReasoningAgent` 型別斷言 |
| `GetThinkingType` | `core` | 移除於 v0.3.0 | v0.2.0 | 無公開替代；各轉接層內部對映 `Reasoning` |
| `GetThinkingConfig` | `core` | 移除於 v0.3.0 | v0.2.0 | 無公開替代；各轉接層內部對映 `Reasoning` |
| `ThinkingBudget` | `core` | 移除於 v0.3.0 | v0.2.0 | 無公開替代；各轉接層內部對映 `Reasoning` |
| `RateLimitCooldown` | `core` | 移除於 v0.3.0 | v0.2.0 | 無公開替代 |

## 相關頁面

- [推理等級](/zh/core-concepts-reasoning)
- [版本紀錄](/released/)
