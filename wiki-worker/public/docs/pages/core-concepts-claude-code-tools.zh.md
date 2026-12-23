# Claude Code 工具呼叫

兩個 CLI 都無法以原生方式提供你的工具，因此 `claude-code@` 與 `agy@` 把 `toolDefs` 轉成文字協定，再從 CLI 回覆中解析出工具呼叫。兩者共用 `core/oauth/binary/texttool` 套件。

## 模型看到的內容

各供應商以 `texttool` 組出 prompt：`prompts/base.md`（依循 `<system_prompt>` 區塊、以純文字回覆）中的 `{.DEFAULT_TOOL}` 佔位由供應商填入自己的原生工具說明，有工具時再加上 `prompts/protocol.md`。`claude-code` 填入「You have no native tools.」並以 `--system-prompt` 傳入；`agy` 填入 `search_web` 規則，寫進它產生的 agent 檔。

`toolDefs` 非空時，程序以工具版 prompt 啟動，第一輪帶上 `<tools>` 區塊：

```text
<tools>
names: read_file, search_web, find_tools
find_tools: {"name":"find_tools","description":"...","parameters":{...}}
</tools>
```

只列出工具名稱。唯一例外是名為 `find_tools` 的工具：它的完整定義會一併放入，prompt 要求模型在呼叫其他工具前，先以 `{"query": "select:NAME[,NAME]"}`（或關鍵字）呼叫 `find_tools` 取得 schema。傳入較多工具時，請宣告一個會回傳所請求 schema 的 `find_tools` 工具。工具清單在兩輪之間改變時，會送出新的 `<tools>` 區塊取代舊的。

想讓指定工具不必先經過 `find_tools` 就能使用，可用 `llmrouter.WithPreloadTools` 列出名稱，它們的完整定義會和 `find_tools` 一起內嵌：

```go
ctx = llmrouter.WithPreloadTools(ctx, []string{"read_file", "run_command"})
```

不在 `toolDefs` 中的名稱會被忽略，空清單則不改動 `ctx`。

之後的輪次以 `<user>`、`<assistant>`、`<system>`、`<tool_result name="...">` 區塊送出；先前 assistant 的工具呼叫以 `<tool_call>` 行重播。`texttool.WriteInitial` 與 `texttool.WriteMessages` 透過 `Writer` 介面（`WriteText`、`WriteImage`）輸出這些區塊，由各供應商決定圖片怎麼送：`claude-code` 以圖片區塊轉送，`agy` 換成文字。

協定 prompt 也告知模型：回覆中的每個區塊都照寫出的內容執行，同一則回覆後面的文字無法撤回或更正已寫出的呼叫，寫錯要等 `<tool_result>` 回來後再修正。位於 code fence 或反引號內的區塊只顯示為文字、不會執行。

## agy 的原生 search_web

`agy` 保留一個原生工具 `search_web`。prompt 要求模型以原生方式呼叫 `search_web`、不放進 `<tool_call>` 區塊，所有網路搜尋都用它：它取代 `<tools>` 中列出或 system prompt 提到的任何網路搜尋工具，那些工具不會透過 `<tool_call>` 呼叫。回覆同時需要 `<tool_call>` 區塊時，先完成搜尋。`search_web` 的呼叫不會回到呼叫端，只會收到最終文字與你自己的工具呼叫。

## 可接受的呼叫格式

prompt 要求模型以下列格式回覆：

```text
<tool_call name="read_file">{"path": "README.md"}</tool_call>
```

解析器也接受模型自行產生的其他形狀：

| 形狀 | 參數 |
|---|---|
| `<tool_call name="X">{json}</tool_call>` | JSON body 原樣使用（JSON 字串值內未轉義的原始控制字元 `< 0x20` 會自動轉義為 `\uXXXX`，但前面緊接 `\` 者除外）；body 內含結尾標籤時仍完整讀取；JSON body 完整且後面直接是回覆結尾或下一個開頭標籤時，可省略 `</tool_call>` |
| `<invoke name="X">` 搭配 `<parameter name="k">v</parameter>` 子元素 | 重組為 JSON 物件；每個值能以 JSON 解析就解析，否則保留為字串 |
| `<invoke_tool name="X">` 搭配參數 | 同 `invoke` |
| `<invoke_tool>` 搭配 `name` 與 `arguments` 參數 | 名稱與參數由這兩個參數讀取 |

帶命名空間前綴的標籤（`<ns:invoke>`）與 `</parameter_name>` 結尾標籤同樣接受。開頭標籤也允許在 `name=` 前使用任意空白（含換行），並可在名稱後以可選空白加上 `:` 取代 `>`（例如 `<tool_call name="X":{json}`）。上述任一標籤都可帶 JSON body 或 `<parameter>` 子元素。

## 不算呼叫的情況

| 情況 | 結果 |
|---|---|
| 標籤位於 fenced code block 或 inline code 內 | 保留為文字 |
| `<tool_call name="x">{}</tool_call>` | 捨棄（佔位，不是呼叫） |
| 名稱為空的呼叫 | 捨棄 |
| body 為空 | 參數設為 `{}` |
| 標籤沒有結尾標籤，且不是「完整 JSON body 後接回覆結尾或下一個開頭標籤」 | 該標籤及其後所有文字保留為文字 |

## 產出的 Output

`texttool.ParseReply` 把回覆轉成 `Output` 訊息。每個解析出的呼叫成為一個 `ToolCall`，`Type` 為 `"function"`，ID 為 `call_` 加 24 個十六進位字元，`FinishReason` 為 `tool_calls`。呼叫區塊以外的文字保留在 `Content`。

至少解析出一個呼叫時，剩餘文字會再處理：仍含協定標籤（殘留的 `</tool_call>`、放在 code fence 內或自我閉合的呼叫區塊）時 `Content` 清空；只剩空的標籤對時 `Content` 設為 `Processing`。回覆既無文字也無呼叫時回傳 `texttool.ErrEmptyReply`，包裝為 `claude: [Upstream] reply: neither an answer nor tool calls`（或 `agy: ...`）。

## 相關頁面

- [Claude Code CLI](/zh/core-concepts-claude-code)：前置需求與程序生命週期
- [Antigravity CLI](/zh/core-concepts-agy)：`agy` 的前置需求與程序生命週期
- [工具呼叫](/zh/core-concepts-tool-calls)：共用的工具與結果形狀
