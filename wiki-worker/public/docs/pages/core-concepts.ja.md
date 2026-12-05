# Agent 契約

`Agent` はすべてのプロバイダーが実装する唯一のインターフェースです。それ以外の機能はすべて型アサーションで取り出します。

## Agent インターフェース

```go
type Agent interface {
	Name() string
	Send(ctx context.Context, messages []Message, toolDefs []Tool, reasoning Reasoning, mode Mode) (*Output, int, error)
}
```

`Send` は 2 番目の戻り値として上流の HTTP ステータスを返すため、呼び出し側はエラー文字列ではなくステータスコードで分岐できます。

## オプション機能

機能を持たない agent では、アサーションが失敗します。

| オプションのインターフェース | メソッド | 実装しているプロバイダー |
|---|---|---|
| `StreamAgent` | `SendStream` | `claude-code` と `agy` を除くすべてのプロバイダー。`cloudflare` は常に `ErrStreamUnsupported` を返します |
| `ReasoningAgent` | `ReasoningLimits` | `deepseek`、`cloudflare`、`compat`、`claude-code`、`agy` を除くすべてのプロバイダー |
| `ImageAgent` | `GenerateImage` | `openai`、`codex`、`gemini`、`xai`、`grok`、`openrouter` |
| `STTAgent` | `Transcribe` | `openai`、`gemini`、`openrouter` |
| `TTSAgent` | `Speak` | `openai`、`gemini`、`openrouter` |
| `DecisionAgent` | `Decide` | `openrouter`。`router.NewDecision` が返す `typesafe` agent はこのインターフェースのみを実装します |

## フラグではなくインターフェースを使う理由

機能の違いを型システムで表現するためにこの分け方をしています。「この agent にそれができるか」は 1 回のアサーションで判定でき、ベンダーごとの機能一覧表を手作業で保守する必要がありません。

## 関連ページ

- [モデルルーティング](/ja/core-concepts-routing): `router.New` がアダプターを選ぶ仕組み
- [インターフェースとルーター](/ja/api-reference): インターフェースの完全なシグネチャ
- [判定質問](/ja/core-concepts-decisions): `DecisionAgent` による型付きの質問
