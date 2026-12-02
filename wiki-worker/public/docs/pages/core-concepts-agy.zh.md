# Antigravity CLI

`agy@` 供應商如何把本機安裝的 Antigravity CLI 當作模型後端，以及如何讓每段對話各自維持一個 CLI 程序。

## 前置需求

`agy` 執行檔必須在 `PATH` 中且已登入（先執行一次 `agy`）。此供應商須明確啟用：`EnableBinary` 不為 `true` 時 `router.New` 直接失敗，與 `claude-code` 共用同一個開關。

```go
agent, err := router.New(router.Config{
	Name:         "agy@gemini-4-hydrogen",
	EnableBinary: true,
	StateDir:     filepath.Join(home, ".myapp", "sessions"),
})
```

| 欄位 | 作用 |
|---|---|
| `Name` | `agy@<model>`；model 原樣傳給 `agy --model`。請使用 `agy.Models` 回傳的基礎 ID，由推理等級決定 effort（見下文） |
| `EnableBinary` | 必填；`false` 時回傳 `[Denied] agy: New: EnableBinary is required` |
| `StateDir` | 選填；啟用程序重啟後接續對話（見下文） |

`agy.CheckBinary()` 會在執行前回報 CLI 不存在（`[Not found] agy: CLI not in PATH ...`），`agy.Is(name)` 判斷 `provider@model` 名稱是否屬於此供應商。此 Agent 只實作 `Send`：沒有 `SendStream`、`ReasoningLimits`、圖片與語音能力，`Mode` 參數會被忽略，回傳的狀態碼一律為 `0`。

## 每段對話一個程序

每個程序都執行 `agy --agent <name> --input-format stream-json --output-format stream-json --disable-slash-commands --model <model>`，工作目錄為系統暫存目錄下產生的 workspace（`go-llm-router-agy/<hash>/`）。workspace 內有兩個自訂 agent：`.agents/agents/go-llm-router-plain.md` 與 `.agents/agents/go-llm-router-tool.md`，`toolDefs` 非空時使用 `go-llm-router-tool`。兩者皆設定 `excludeDefaultComponents: true`、不沿用自訂內容與 MCP server，只開放 CLI 原生的 `search_web` 工具。`--disable-slash-commands` 讓以 `/` 開頭的使用者文字當成一般文字送給模型，而不是執行 CLI 指令。開頭的 `system` 訊息合併後，以 `<system_prompt>` 區塊放在第一輪 user 訊息中送出。

| context | 行為 |
|---|---|
| 未設定 session ID | 每次 `Send` 啟動新程序；送出完整歷史，結束後程序退出並刪除該對話 |
| 已設定 `WithSessionID` | 每個 session、模型、system prompt 與 `toolDefs` 是否為空的組合對應一個常駐程序，之後只送出上一輪之後新增的訊息 |

沿用規則與 `claude-code` 相同：只要呼叫端送來的歷史仍以已送出的內容開頭就沿用程序；若較早的歷史被改寫但最新一則回答仍在，則只送出該回答之後的訊息。推理等級改變或歷史分岔會以完整歷史開始新對話。閒置 15 分鐘的程序會被停止。

## 接續與清理

同時具備 session ID 與非空的 `StateDir` 時，對話會被保存：CLI 的 conversation ID 與已送出歷史的指紋寫入 `<StateDir>/<sessionID>/.agy/<slot>.json`。程式重啟後，下一次呼叫以 `--conversation <id>` 啟動 `agy`，不必重送歷史；接續的這一輪失敗時，會以完整歷史重新開始一次。屬於其他仍存活程序的狀態檔會被忽略。不讀取 `WithCacheTTL`，是否保存只取決於 `StateDir`。

關閉對話時會執行 `agy conversations clean --yes <id>`，再刪除 `~/.gemini/antigravity-cli/brain/<id>`，因為 `clean` 不會刪這個目錄（其中的 transcript 含思考文字）。關閉發生在：無 session 的 `Send` 結束後、新對話取代舊對話時、任一輪失敗後（同時刪除狀態檔），以及未設定 `StateDir` 時閒置程序被回收。設定 `StateDir` 時，回收只停止程序，對話保留以供接續。

## 推理與輸出對映

推理等級先決定目標 effort，再從模型在 `agy models` 中公布的 effort（以 `-low` ... `-max` 結尾的 ID 歸到同一個基礎 ID）挑最接近的一個以 `--effort` 送出：取不高於目標的最高 effort，都高於目標時取最低的。沒有 effort 變體的模型不帶 `--effort`。

| `Reasoning` | 目標 effort |
|---|---|
| `ReasoningMedium` | `medium` |
| `ReasoningHigh` | `high` |
| `ReasoningXHigh` | `xhigh` |
| `ReasoningMax` | `max` |
| 其他等級 | `low` |

CLI 的 `result` 事件轉成單一 `Output` choice；status 不是 `SUCCESS` 時回傳 `[Upstream] agy: status <status>: <error>`。用量為本輪所有狀態為 `DONE` 的 `step_update` 事件加總：`input_tokens`、`output_tokens`、`cache_read_tokens` 分別填入 `Usage.Input`、`Output`、`CacheRead`，`CacheCreate` 固定為 `0`。`result` 事件本身的 usage 是整段對話的累計值，因此不採用。`output_tokens` 已包含思考 token；CLI 不輸出思考文字，因此沒有推理內容。context 取消時會終止程序並回傳 `[Canceled] agy: turn: ...`。CLI 只接受文字：所有圖片 part 都換成文字 `[image omitted: agy accepts text input only]`。

## 模型與額度

`agy.Models(ctx, config)` 在程式生命週期內執行一次 `agy models`，回傳去掉 effort 後綴的基礎模型 ID。`agy.Usage(ctx, config)` 執行 `agy -p /usage`，回傳 `config.Model` 所屬額度群組的 5 小時與每週剩餘百分比：以 `gemini` 開頭的 ID 讀 `Gemini Models`，其他 ID 讀 `Claude and GPT models`。`Model` 為空時回傳 `[Invalid]` 錯誤。

## 為什麼用 stream-json 而不是 ACP

`agy` 也提供 Agent Client Protocol 伺服器（`agy acp`），但此 provider 刻意改用 headless stream-json 模式。

- **一致性**：與 `claude-code` 採用相同打包方式（每個 session 一個 stream-json 程序、共用 `texttool` 協定、只實作 `Send`），兩個 CLI provider 以同一套模式開發與維護；Claude Code 本身不支援 ACP。
- **ACP 多出的能力沒有用處**：ACP 主要多出的是串流思考內容（`agent_thought_chunk`），在 CLI provider 沒有 `SendStream` 的情況下無處可送；等這點改變時再評估是否改用 ACP。

## 相關頁面

- [Claude Code 工具呼叫](/zh/core-concepts-claude-code-tools)：共用的文字工具協定與原生 `search_web` 規則
- [Claude Code CLI](/zh/core-concepts-claude-code)：另一個以 CLI 運作的供應商
- [對話快取鍵](/zh/core-concepts-sessions)：`WithSessionID`
- [餘額與配額](/zh/configuration-quota)：`agy.Usage` 訂閱額度
