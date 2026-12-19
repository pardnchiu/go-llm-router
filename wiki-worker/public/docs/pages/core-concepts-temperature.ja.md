# temperature の上書き

リクエストが `context` を通じてサンプリング temperature を指定する方法と、それを反映するプロバイダーです。

## デフォルト値

`temperature` を送るプロバイダーは、context で上書きされない限り `TEMPERATURE_LOW`（0.3）を送ります。フィールドはモデルが受け付ける場合にだけ含まれます：

| プロバイダー | `temperature` を送る条件 |
|---|---|
| `openai`、`copilot`、`deepseek` | `SupportTemperature` がモデルの受け付けを示すとき（Chat Completions のボディ） |
| `mistral`、`nvidia`、`ollama-cloud`、`openrouter`、`compat` | 常に送る |
| `claude` | `-4-5` / `-4-1` モデルで推論レベルが `none`（thinking なし）のとき |
| `gemini` | thinking バジェットのモデル（`gemini-2.5-*`）と推論しないモデル。`generationConfig` 内に入れる |
| `codex`、`xai`、`grok`、`claude-code`、`agy` | 送らない |

## リクエストごとの上書き

```go
ctx = llmrouter.WithTemperature(ctx, llmrouter.TemperatureHigh)

out, _, err := agent.Send(ctx, messages, nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

| レベル | 効果 |
|---|---|
| `TemperatureNone` | `temperature` を削除し、ベンダーのデフォルトに任せる |
| `TemperatureLow` | `TEMPERATURE_LOW`（0.3） |
| `TemperatureMedium` | `TEMPERATURE_MEDIUM`（0.7） |
| `TemperatureHigh` | `TEMPERATURE_HIGH`（0.9） |

- 上書きはすでに `temperature` を含むボディだけを書き換え、フィールドを追加しないため、`temperature` を拒否するモデルはそのまま動作します。
- `WithTemperature` を使わない場合は 0.3 のままです。
- `Send` と `SendStream` の両方に適用されます。

## 関連ページ

- [推論レベル](/ja/core-concepts-reasoning)：`claude` と `gemini` のどの推論パスが `temperature` を送るか
- [ヘルパー](/ja/api-reference-helpers#temperature)：シグネチャ
