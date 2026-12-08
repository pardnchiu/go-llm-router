# モデルルーティング

`router.New` が `provider@model` という名前から Agent を作る仕組みと、プロバイダーの切り替え方を説明します。

## provider@model の解決

`router.New` は名前を `@` で分割し、接頭辞をテーブルで検索します。

| 入力 | 結果 |
|---|---|
| `claude@claude-opus-5` | `core/api_key/claude` の agent |
| `claude-code@sonnet` | `core/oauth/binary/claudecode` の agent。`EnableBinary: true` が必要 |
| `agy@gemini-4-hydrogen` | `core/oauth/binary/agy` の agent。`EnableBinary: true` が必要 |
| `xai@grok-4.3` | `APIKey`（console.x.ai のキー）で認証する `core/grok` の agent |
| `grok@grok-4.3` | OAuth の `Token`（Grok サブスクリプション）で認証する `core/grok` の agent |
| `compat[lmstudio]@qwen3-30b` | `core/api_key/compat`。`Name()` は `lmstudio@qwen3-30b` を返す |
| `groq@llama-3.3-70b`（未知の接頭辞） | `compat[groq]@llama-3.3-70b` に書き換えられる。`Name()` は `groq@llama-3.3-70b` を返す |
| `groq`（`@` なし） | `unknown provider` エラー |

既知の接頭辞は `core` の `PROVIDER_*` 定数です。`llmrouter.Providers()` は `compat` と判定専用の `typesafe` を除くすべてを、CLI（`claude-code`、`agy`）、OAuth（`codex`、`grok`、`copilot`）、API キー（`claude`、`openai`、`gemini`、`xai`、`openrouter`、`deepseek`、`mistral`、`nvidia`、`ollama-cloud`、`cloudflare`）の順にグループ化して返します。角かっこ内のインスタンス名を使うと、1 つの compat アダプターで複数のエンドポイントを同時に表せます。`Name()` はそのインスタンス名を保持するため、ログや使用量の集計でもそれぞれを区別できます。v1 より前の `grok-oauth@` 接頭辞はもう既知ではないため、エラーにはならず、他の未知の接頭辞と同様に compat へフォールバックします。

## プロバイダーの切り替え

変わるのは `Name` だけです。

```go
agent, err := router.New(router.Config{Name: "openai@gpt-5.1", APIKey: os.Getenv("OPENAI_API_KEY")})
agent, err = router.New(router.Config{Name: "gemini@gemini-3-pro", APIKey: os.Getenv("GEMINI_API_KEY")})
agent, err = router.New(router.Config{Name: "deepseek@deepseek-chat", APIKey: os.Getenv("DEEPSEEK_API_KEY")})
```

## 未知の接頭辞

未知の接頭辞は OpenAI 互換アダプターにフォールバックします。`BaseURL` にベンダーのエンドポイントを設定してください。設定しない場合、アダプターは `http://localhost:11434/v1` に接続します。

```go
agent, err := router.New(router.Config{
	Name:    "groq@llama-3.3-70b",
	BaseURL: "https://api.groq.com/openai/v1",
	APIKey:  os.Getenv("GROQ_API_KEY"),
})
```

## 関連ページ

- [プロバイダー認証情報](/ja/configuration): 接頭辞ごとの必須フィールド
- [カスタムエンドポイント](/ja/configuration-endpoints): compat と Cloudflare の設定
