# 推論レベル

6 段階の `llmrouter.Reasoning` レベルが各ベンダーにどう対応するか、そしてモデルがそのレベルに対応できない場合に何が起きるかを説明します。

## レベル

各レベルはベンダー独自の仕組みに対応します。Claude の thinking バジェット（4.5 / 4.1）または adaptive thinking のエフォート（新しいモデル）、Gemini の thinking 設定、OpenAI の reasoning effort です。

| レベル | 文字列 | 別名 |
|---|---|---|
| `ReasoningNone` | `none` | — |
| `ReasoningLow` | `low` | `minimal` |
| `ReasoningMedium` | `medium`（デフォルト） | — |
| `ReasoningHigh` | `high` | — |
| `ReasoningXHigh` | `xhigh` | `extra` |
| `ReasoningMax` | `max` | `ultra` |

## モデルの範囲への丸め込み

モデルの範囲外のリクエストは拒否されず、最も近い有効な値に丸め込まれ、debug レベルでログに記録されます。`ReasoningAgent` を実装するアダプターはすべて `Send` の中でこれを行っています。実際に使われるレベルを事前に知りたい場合にだけ、自分で `ClampReasoning` を呼び出してください。

```go
if limited, ok := agent.(llmrouter.ReasoningAgent); ok {
	low, high := limited.ReasoningLimits()
	reasoning = llmrouter.ClampReasoning(reasoning, low, high, "openai", "gpt-5.1")
}
```

`cloudflare`、`compat` はレベルを無視します。`claude-code` はレベルをエフォートとして CLI に渡し、`none` は `low` として送ります。`agy` も同じように対応付けたうえで、モデルが公開している最も近いエフォートを送ります。バリアントのないモデルにはエフォートを送りません（[Antigravity CLI](/ja/core-concepts-agy#推論と出力の対応付け) を参照）。

失敗させるより丸め込むほうがよいのは、呼び出し側は通常、複数のモデルで共有する 1 つの設定を持っているからです。上限の低いモデルをその上限で動かすほうが、リクエスト全体を失敗させるよりも呼び出し側の意図に近くなります。

## Claude モデルの範囲

`claude` はモデル ID から範囲と `none` の扱いを決めます。

| モデル ID に含まれる文字列 | 範囲 | `none` のときに送る内容 |
|---|---|---|
| `-4-5`, `-4-1` | `none`–`high`（thinking バジェット） | thinking なし、`temperature` 0.3（`TEMPERATURE_LOW`） |
| `opus-5` | `low`–`max` | 送らない。`none` は `low` に丸め込まれる |
| `sonnet-5` | `none`–`max` | `thinking: {"type": "between_tools"}` |
| `fable`, `mythos` | `none`–`max` | `thinking` フィールドなし |
| その他の ID | `none`–`max` | `thinking: {"type": "disabled"}` |

## Gemini と DeepSeek の範囲

`gemini` はモデル ID から範囲を決め、範囲を超えるレベルは上限に丸めます：

| モデル ID | 範囲 | 送信方法 |
|---|---|---|
| `gemini-3*`、`gemini-4*`、`*-latest` | `low`–`high` | `thinkingConfig.thinkingLevel` |
| `gemini-2.5-*` | `none`–`high` | `thinkingConfig.thinkingBudget`：0（`2.5-pro` は 128）/ 1024 / 8192 / 16384 |
| その他のモデル | `none` のみ | `thinkingConfig` なし |

`deepseek` は `none` から `max` までを受け付け、レベルを `reasoning_effort` として送ります。

## 関連ページ

- [Fast モード](/ja/core-concepts-fast-mode): リクエストごとに指定できるもう 1 つの設定
- [推論とモードのシンボル](/ja/api-reference-reasoning): シグネチャ
