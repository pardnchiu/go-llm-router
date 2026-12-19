# 工具呼叫

如何在所有供應商之間宣告工具並回傳工具結果。

## 宣告工具

工具定義採 OpenAI 形狀，`Parameters` 是 `json.RawMessage`，直接放 JSON Schema：

```go
tools := []llmrouter.Tool{{
	Type: "function",
	Function: llmrouter.ToolFunction{
		Name:        "get_weather",
		Description: "Get the current weather for a city",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`),
	},
}}
```

## 回傳結果

回傳結果以 `Role: "tool"` 搭配 `ToolCallID` 帶回，`ToolCallID` 即 assistant 回合中 `ToolCall.ID` 的原值。Gemini 本身沒有呼叫 ID：轉接層把 `ToolCall.ID` 設為函式名稱，並將 `ToolCallID` 作為 `functionResponse` 的 name 送回。Gemini 另外會在 `ToolCall.ThoughtSignature` 附上簽章，**必須原樣回傳**，否則下一回合會被拒絕。Gemini 會從 `Arguments` 重建每次呼叫的參數；`Arguments` 或工具的 `Parameters` 不是合法 JSON 時，`Send`／`SendStream` 會在送出請求前回傳 `[Invalid] gemini: tool call ... arguments`／`tool ... parameters`，空值則照常通過。

## 伺服器端工具：X 搜尋

`x_search` 是在 xAI 端執行的工具。一次請求中，Grok 可依關鍵字或語意搜尋 X、查詢使用者、讀取完整討論串，再根據結果回答。你的程式不必執行它，也不會收到它的工具呼叫。

| 項目 | 行為 |
|---|---|
| 供應商 | `xai`（API key）與 `grok`（OAuth） |
| 模型 | 所有 `grok-*` 對話模型；`imagine` 圖片與影片模型除外（`grok.SupportsXSearch`） |
| 何時附加 | 請求已宣告至少一個 function 工具時才附加；沒帶工具的請求不會附加 |
| 收到什麼 | 最終回答文字與你自己的 function 呼叫；搜尋步驟以 `custom_tool_call` 項目回傳，`Send` 與 `SendStream` 都會略過 |
| 費用 | xAI 對每次搜尋另外計費，與 token 分開；一個問題可能觸發多次，實測同一題依模型搜尋 3 到 27 次 |
| 關閉方式 | 目前沒有選項；請求不帶工具，或改用 Grok 以外的供應商 |

```go
agent, _ := router.New(router.Config{
	Name:   "xai@grok-4.3",
	APIKey: os.Getenv("XAI_API_KEY"),
})
out, _, _ := agent.Send(ctx, []llmrouter.Message{
	{Role: "user", Content: "What did @xai post this week?"},
}, tools, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

`tools` 為任意非空的 function 工具清單，例如上方的 `get_weather`；有帶工具才會附加 `x_search`。

## 原生工具：agy 的 search_web

`search_web` 是 `agy` CLI 的原生工具。所有 `agy@` agent 都能呼叫，不論有沒有帶 `toolDefs`；它在 CLI 內執行，你的程式不必執行它，也不會收到它的工具呼叫。

| 項目 | 行為 |
|---|---|
| 供應商 | 僅 `agy` |
| 何時可用 | 一律可用；不帶工具與帶工具的 agent 都宣告了 `search_web` |
| 何時使用 | 所有網路搜尋，以及需要最新或外部資訊、而 `toolDefs` 沒有工具能提供的回答 |
| 你自己的搜尋工具 | `toolDefs` 中或 system prompt 提到的網路搜尋工具會被 `search_web` 取代，不會以 `ToolCall` 回傳 |
| 順序 | 同一則回覆也要呼叫你的工具時，先完成搜尋 |
| 收到什麼 | 最終回答文字與你自己的工具呼叫；`search_web` 的步驟不會回傳 |
| 關閉方式 | 目前沒有選項；改用 `agy` 以外的供應商 |

## CLI 供應商

`claude-code` 與 `agy` 使用相同的 `Tool` 定義、回傳相同形狀的 `ToolCall`，但 CLI 不會把它們當成原生工具：工具會轉成文字協定，再從回覆中解析出來。見 [Claude Code 工具呼叫](/zh/core-concepts-claude-code-tools)。

## 相關頁面

- [訊息型別](/zh/api-reference-messages)：`Tool`、`ToolCall`、`ToolCallFunction` 欄位
- [串流](/zh/core-concepts-streaming)：工具呼叫以 `tool_call` 事件抵達
