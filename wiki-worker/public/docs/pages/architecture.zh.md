# 架構

`go-llm-router` 分成三層：契約層（`core`）、組裝層（`core/router`）、供應商轉接層（各 provider 套件）。本頁只放整體層級關係，模組級展開、序列圖與狀態機在 [完整架構文件](https://github.com/pardnchiu/go-llm-router/blob/master/doc/architecture.zh.md)。

## 概覽

```mermaid
graph TB
    App[呼叫端] --> Router[router.New]
    Router --> Registry[newFn 前綴表]
    Registry --> KeyAgents[金鑰型 Agent core/api_key]
    Registry --> GrokAgent[xai / grok Agent core/grok]
    Registry --> OAuthAgents[OAuth 型 Agent core/oauth]
    Registry --> CompatAgent[compat Agent]
    Registry --> CLIAgents[claude-code / agy Agent core/oauth/binary]
    KeyAgents --> Core[core 契約層]
    GrokAgent --> Core
    OAuthAgents --> Core
    CompatAgent --> Core
    CLIAgents --> Core
    CLIAgents --> TextTool[texttool 文字協定]
    CLIAgents --> CLI[claude / agy CLI 程序]
    OAuthAgents --> Login[core/oauth/login]
    GrokAgent --> Login
    Login --> Keychain[go-pkg keychain]
    Core --> Stream[串流事件正規化]
    Core --> Usage[用量正規化]
    Core --> Media[圖片 / 語音介面]
```

## 分層

| 層 | 套件 | 職責 | 相依方向 |
|---|---|---|---|
| 契約層 | `core` | Agent 介面、訊息與用量型別、推理等級、模式、模型分類、SSE 正規化、多模態選用介面 | 不相依任何 provider |
| 組裝層 | `core/router` | 由 `provider@model` 查表建構 Agent；未知前綴改寫為 compat | 相依 `core` 與全部 provider |
| 轉接層 | API key：`core/api_key/{claude,openai,gemini,deepseek,mistral,nvidia,ollamacloud,openrouter,cloudflare,compat,typesafe}`；兩種驗證共用：`core/grok`；OAuth：`core/oauth/codex`、`core/oauth/copilot`；本機 CLI：`core/oauth/binary/claudecode`、`core/oauth/binary/agy` | 訊息轉換、線路格式差異、模型清單、選用能力 | 相依 `core` 與共用輔助 |
| 共用輔助 | `core/oauth/copilot/response`、`core/oauth/binary/texttool` | Responses API 輸入／工具／輸出轉換；CLI 供應商的文字工具呼叫協定（prompt、回覆解析、對話轉寫） | 相依 `core` |
| 憑證層 | `core/oauth/login/copilot`、`core/oauth/login/codex`、`core/oauth/login/grok` | 登入流程、權杖保存與換新 | 相依 `core` 與 go-pkg keychain |
| 工具層 | `core/api_key/gemini/summary` | `VoiceReply`：超過 320 字元的文字以 Gemini 改寫成可朗讀摘要，金鑰取自 keychain 的 `GEMINI_API_KEY` | 只相依 go-pkg |

在同樣串接多家 LLM API 的工具中，LiteLLM、Bifrost、GoModel 定位為需另外部署的 AI gateway；`go-llm-router` 則是直接 import 進 Go 程式的函式庫，中間沒有 proxy。OpenRouter 是託管的統一介面服務；本專案以各家自己的 API key 或 OAuth token 直連供應商，`openrouter` 本身也是 16 個 provider prefix 之一。LangChainGo、Eino、Genkit 是處理 chains、agents、RAG 的應用框架；本專案只負責供應商呼叫層，可單獨使用。go-openai 與 openai-go 專注 OpenAI API；本專案以同一個 `Agent` 介面切換 16 個 provider prefix。與同樣包裝多家供應商的 gollm、GoAI、Jetify AI 及 Python 函式庫 any-llm 相比，`go-llm-router` 提供 `provider@model` 字串路由、驅動本機 Claude Code 與 Antigravity CLI、Copilot／Codex／Grok OAuth 與 keychain 儲存、額度與餘額查詢，以及保留 cache token 的 usage 正規化。什麼情況仍值得另外部署 gateway，請見 [LLM gateway 與 LLM router 的差別](https://pardn.io/zh/guides/llm-gateway-vs-router/)；在程式內遇到 429 或逾時改用下一家的寫法，見[快速開始](/zh/getting-started#遇到-429-或逾時改用下一家供應商)。

## 轉接層分群

| 群組 | 套件 | 線路格式 |
|---|---|---|
| OpenAI 相容 | `openai`、`deepseek`、`mistral`、`nvidia`、`openrouter`、`ollamacloud`、`compat` | Chat Completions；OpenAI 新世代模型改走 Responses |
| Cloudflare | `cloudflare` | Workers AI `/ai/run`，以 `{model, input}` body 經 AI Gateway（`cf-aig-gateway-id`）送出；不支援串流 |
| Anthropic | `claude` | Messages API；4.5／4.1 模型用 `budget_tokens` thinking，較新模型用 adaptive thinking 加 `output_config.effort` |
| Google | `gemini` | `:generateContent`，工具以 `parametersJsonSchema` 傳送原始 JSON Schema，並使用 `cachedContents` 前綴快取 |
| xAI | `grok` | Responses API + 圖片端點；同一套件服務 `xai`（API key）與 `grok`（OAuth），兩者只差 `Authorization` header |
| OAuth 代理 | `copilot`、`codex` | 廠商內部端點，需 session 權杖：`copilot` 在模型的 `supported_endpoints` 含 `/responses` 時一律走 Responses、只列 `/chat/completions` 時走 Chat Completions、兩者皆無時由 `ResponsesAPI` 判斷，`codex` 一律走 ChatGPT 後端的 Responses 端點 |
| 本機 CLI | `claudecode`、`agy` | 以 stdin/stdout 交換 stream-JSON（`claude -p`、`agy --input-format stream-json`），每個 session 一個程序，工具呼叫經 `texttool` 走文字協定 |

`agy` 採用 CLI 的 headless stream-json 模式而非 ACP（`agy acp`），以維持與 `claudecode` 相同的打包方式；ACP 可串流的思考內容，在 CLI 轉接層只實作 `Send` 時用不到。參見 [Antigravity CLI](/zh/core-concepts-agy)。

## 跨切原則

| 原則 | 內容 |
|---|---|
| 單向相依 | 轉接層相依 `core` 與共用輔助（`openai`、`codex`、`copilot`、`grok` 用 `core/oauth/copilot/response`；`claudecode` 與 `agy` 用 `core/oauth/binary/texttool`）；`codex`、`copilot`、`grok` 另呼叫各自的 `core/oauth/login` 套件刷新權杖。轉接層之間的例外僅一處：`codex` 共用 `openai` 的圖片 helper |
| 能力以介面表達 | 串流、推理上下限、圖片、STT、TTS 皆為選用介面，不用旗標或設定欄位表示 |
| 錯誤帶狀態碼 | `Send` 回傳上游 HTTP 狀態；串流錯誤包成 `*llmrouter.StreamError` 保留 `Provider` / `Code` / `Body` |
| 讀取上限固定在契約層 | 非串流音訊 body 64 MiB、錯誤 body 8 KiB、錯誤 frame 512 bytes、JSON body 64 KiB，由 `core` 統一定義 |
| HTTP client 與時間值共用 | `llmrouter.NewHTTPClient` 提供 15 分鐘 timeout；`NewStreamHTTPClient` 另加 15 秒 response header timeout，供 `codex`、`xai`、`grok` 與 OAuth 登入請求使用；timeout、輪詢 backoff、到期緩衝皆為 `core` 常數，所有轉接層共用 |

## 延伸閱讀

- [完整架構文件](https://github.com/pardnchiu/go-llm-router/blob/master/doc/architecture.zh.md)：模組詳細圖、資料流序列圖、OAuth 與串流狀態機
- [Agent 契約](/zh/core-concepts)：Agent 介面與選用能力
- [模型路由](/zh/core-concepts-routing)：`provider@model` 如何解析
- [介面與工廠](/zh/api-reference)：匯出介面與供應商套件
