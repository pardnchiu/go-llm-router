# Agenvoy 如何使用 go-llm-router

[Agenvoy](https://agenvoy.com/zh/) 是以 Go 打造、24 小時跑在你電腦上的本地 AI agent harness；它所有與模型供應商的通訊都經過 go-llm-router，倉庫內不再保留任何供應商專屬程式碼。本頁對照 Agenvoy 原始碼，列出每個子系統呼叫了哪些 go-llm-router API。

## 由來

go-llm-router 自 Agenvoy commit [2741d4a](https://github.com/agenvoy/Agenvoy/commit/2741d4a3be70c5bfac1bba9e1d5d54a65db15acd) 抽離為獨立套件；自 Agenvoy v0.28.17 起，Agenvoy 的 LLM 供應商全面改由本套件提供。Agenvoy 目前依賴 `github.com/pardnchiu/go-llm-router v1.0.0`，原始碼中有 76 個檔案引用本套件。

## 子系統對照

| Agenvoy 子系統 | 原始碼位置 | 使用的 go-llm-router API | Agenvoy 文件 |
| --- | --- | --- | --- |
| 模型註冊與對話 | `internal/app/agentRegistry.go` | `router.New`、`router.Config`、`Agent.Send`、`StreamAgent.SendStream`、`ErrStreamUnsupported` | [供應商](https://agenvoy.com/zh/providers) |
| Claude Code 與 Antigravity 訂閱 | `internal/app/agentRegistry.go`、`internal/agents/keychain` | `EnableBinary`、`StateDir`、`claudecode.Is`、`claudecode.CheckBinary`、`agy.Is`、`agy.CheckBinary`、`WithSessionID`、`WithCacheTTL` | [Claude Code](https://agenvoy.com/zh/providers-claude-code) |
| 訂閱登入與權杖刷新 | `internal/runtime/tui/commandModelAdd.go`、`internal/runtime/routes/handler/providers.go`、`internal/agents/keychain` | `oauth/login/copilot.LoginWithCallback`、`oauth/login/codex.Login`、`oauth/login/grok.LoginWithCallback`、`EnsureFresh`、`EnsureFreshSession` | [供應商 API](https://agenvoy.com/zh/rest-api-providers) |
| 模型清單 | `internal/agents/probe` | 各供應商套件的 `Models` 搭配 `ModelFilter{TextOnly: true}`、`claudecode.Models`、`agy.Models` | [模型路由](https://agenvoy.com/zh/providers-routing-tiers) |
| 決策模型 | `internal/agents/decision` | `router.NewDecision`、`DecisionAgent.Decide`、`DecisionQuestion`、`typesafe.Models`、`ModelFilter{DecisionOnly: true}` | [TypeSafe](https://agenvoy.com/zh/providers-typesafe-overview) |
| 圖片生成 | `internal/agents/image` | `router.New`、`ImageAgent.GenerateImage`、`ImageOptions` | [供應商](https://agenvoy.com/zh/providers) |
| 語音轉文字／文字轉語音 | `internal/agents/audio` | `router.New`、`Transcribe` + `STTOptions`、`Speak` | [供應商](https://agenvoy.com/zh/providers) |
| 額度顯示 | `internal/utils/event.go`、`internal/runtime/tui/commandProviderUsage.go` | `Usage` 與 `UsageRemaining`（`codex`、`grok`、`copilot`、`openrouter`、`deepseek`、`claude-code`、`agy`） | [供應商 API](https://agenvoy.com/zh/rest-api-providers) |
| OpenAI 相容 API | `internal/runtime/routes/handler/chatCompletions` | `Message`、`ContentPart`、`ImageURL`、`Tool`、`ToolCall`、`Usage`、`ParseReasoning` | [REST API](https://agenvoy.com/zh/rest-api-overview) |

## 模型註冊與對話

Agenvoy 的每個模型都是一個 `resolvedAgent`：每次呼叫時從 keychain 讀出該 `provider@model` 的金鑰、OAuth 權杖、Cloudflare `AccountID`／`GatewayID` 或 `BaseURL`，組成 `router.Config` 後交給 `router.New`。因此在 Agenvoy 新增或切換模型只是換一個名稱，路由規則與 [模型路由](/zh/core-concepts-routing) 相同。

- 一般回覆走 `Agent.Send`；需要逐字輸出時先斷言 `StreamAgent`，失敗時回傳 `ErrStreamUnsupported`，由 Agenvoy 改走非串流路徑
- `router.Config` 一律帶 `EnableBinary: true` 與 Agenvoy 的 sessions 目錄作為 `StateDir`
- 啟動時對每個模型先 `router.New` 一次，初始化失敗的模型不會進入註冊表

## Claude Code 訂閱

`claude-code@<model>` 讓 Agenvoy 以 Claude 訂閱執行，不需要 API 金鑰（見 [Claude Code](/zh/core-concepts-claude-code)）。Agenvoy 對它額外做兩件事：

- 以 `claudecode.CheckBinary` 確認本機有 `claude` CLI，沒有時從模型清單隱藏
- 以 `WithSessionID` 把 Agenvoy 的 session ID 傳入，讓同一個對話沿用同一個 Claude Code 程序；session 已固定模型與推理等級時再加上 `WithCacheTTL(ctx, "1h")`（見 [Session 與快取](/zh/core-concepts-sessions)）

`agy@<model>` 以 Antigravity 訂閱走相同路徑（見 [Antigravity CLI](/zh/core-concepts-agy)）：本機沒有 `agy` CLI 時以 `agy.CheckBinary` 隱藏其模型，相同的 session context 讓同一個對話沿用同一個 Antigravity CLI 程序；`agy` 不讀取快取 TTL。

## 訂閱登入與權杖刷新

TUI 的 `/model add` 與 REST `providers` handler 共用同一組登入函式：Copilot 用 device code（`LoginWithCallback` 回傳 `DeviceCode` 給畫面顯示），Codex 與 Grok 開瀏覽器授權。之後每次組 `router.Config` 前，keychain 以 `EnsureFresh`（Codex、Grok）或 `EnsureFreshSession`（Copilot）刷新權杖。流程細節見 [OAuth 權杖](/zh/configuration-oauth)。

## 決策模型

Agenvoy 把「這段搜尋結果與目標相不相關」「背景指令的輸出是否值得回報」這類是非題交給決策模型，而不是主對話模型：

- 可選模型來自 `typesafe.Models` 與 `openrouter.Models(..., ModelFilter{DecisionOnly: true})`
- 由 `router.NewDecision` 建立 `DecisionAgent`，以 `Decide` 一次送出多題，只採用 `Confidence` 達門檻的答案
- 用於 `search_web`、`fetch_page` 的內容過濾、檔案與歷史紀錄的相關性判斷，以及背景指令輸出的監看

型別與回傳值見 [決策 API](/zh/core-concepts-decisions)。

## 圖片與語音

- 圖片：`openai`、`codex`、`xai`、`grok`、`gemini`、`openrouter` 的圖片模型，以 `router.New` 建立後呼叫 `GenerateImage`（見 [圖片生成](/zh/core-concepts-images)）
- 語音：`openai`、`gemini`、`openrouter` 的 STT／TTS 模型，分別呼叫 `Transcribe` 與 `Speak`（見 [語音](/zh/core-concepts-speech)）

## 額度顯示

TUI 與 `GET /v1/model/quota`、`GET /v1/providers/quota` 顯示的剩餘額度，來自各供應商套件的 `Usage`：回傳餘額時顯示金額，否則顯示 5 小時／週／總量百分比。各值的意義見 [額度查詢](/zh/configuration-quota)。

## OpenAI 相容 API

Agenvoy 對外提供 `POST /v1/chat/completions`，請求本體直接解析成 go-llm-router 的 `Message`、`Tool` 型別，`reasoning_effort` 以 `ParseReasoning` 驗證；串流回應中的 `Usage` 與 `ToolCall` 也沿用同一組型別。任何 OpenAI 相容客戶端因此都能透過 Agenvoy 使用 go-llm-router 支援的所有供應商。訊息型別見 [訊息型別](/zh/api-reference-messages)。
