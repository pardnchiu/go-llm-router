# 覆寫 Temperature

請求如何經由 `context` 指定取樣 temperature，以及哪些供應商會套用。

## 預設值

會送出 `temperature` 的供應商，在 context 未覆寫時一律送 `TEMPERATURE_LOW`（0.3）。只有模型接受時才帶這個欄位：

| 供應商 | 何時送出 `temperature` |
|---|---|
| `openai`、`copilot`、`deepseek` | `SupportTemperature` 判定模型接受時（Chat Completions body） |
| `mistral`、`nvidia`、`ollama-cloud`、`openrouter`、`compat` | 一律送出 |
| `claude` | `-4-5`／`-4-1` 模型且推理等級為 `none`（不開 thinking） |
| `gemini` | thinking budget 模型（`gemini-2.5-*`）與不推理的模型，寫入 `generationConfig` |
| `codex`、`xai`、`grok`、`claude-code`、`agy` | 不送 |

## 單次請求覆寫

```go
ctx = llmrouter.WithTemperature(ctx, llmrouter.TemperatureHigh)

out, _, err := agent.Send(ctx, messages, nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

| 等級 | 效果 |
|---|---|
| `TemperatureNone` | 移除 `temperature`，改用供應商預設值 |
| `TemperatureLow` | `TEMPERATURE_LOW`（0.3） |
| `TemperatureMedium` | `TEMPERATURE_MEDIUM`（0.7） |
| `TemperatureHigh` | `TEMPERATURE_HIGH`（0.9） |

- 覆寫只改寫已帶 `temperature` 的 body，不會新增欄位，因此不接受 `temperature` 的模型照常運作。
- 沒有呼叫 `WithTemperature` 時維持 0.3。
- `Send` 與 `SendStream` 都會套用。

## 相關頁面

- [推理等級](/zh/core-concepts-reasoning)：`claude` 與 `gemini` 哪些推理路徑會送 `temperature`
- [輔助函式](/zh/api-reference-helpers#temperature)：簽名
