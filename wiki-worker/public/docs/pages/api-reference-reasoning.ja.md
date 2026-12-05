# 推論とモード

リクエストごとに推論の強度（reasoning effort）とサービスティアを設定する定数と関数です。

## 推論

| シンボル | シグネチャ |
|---|---|
| `Reasoning` 定数 | `ReasoningNone`、`ReasoningLow`、`ReasoningMedium`、`ReasoningHigh`、`ReasoningXHigh`、`ReasoningMax`。`ReasoningDefault = ReasoningMedium` |
| `(Reasoning).String` | `func() string` |
| `ParseReasoning` | `func(s string) (Reasoning, bool)`。エイリアス `minimal` / `extra` / `ultra` |
| `ClampReasoning` | `func(r, lo, hi Reasoning, provider, model string) Reasoning` |
| `OpenAIEffortRange` | `func(model string) (low, high Reasoning)` |

## モード

| シンボル | シグネチャ |
|---|---|
| `Mode` 定数 | `ModeDefault`、`ModeFast` |
| `(Mode).String` | `func() string` |
| `ParseMode` | `func(s string) (Mode, bool)` |
| `SupportFast` | `func(providerName, model string) bool` |
| `WarnFastDowngrade` | `func(providerName, model, tier string)` |

## 関連ページ

- [推論レベル](/ja/core-concepts-reasoning)
- [Fast モード](/ja/core-concepts-fast-mode)
