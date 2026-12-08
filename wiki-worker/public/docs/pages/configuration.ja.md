# プロバイダー認証情報

各プロバイダーの接頭辞に必要な `router.Config` のフィールドを説明します。

## router.Config

このライブラリは環境変数を読みません。認証情報はすべて呼び出し側が渡します。

```go
type Config struct {
	Name    string // provider@model
	APIKey  string
	Token   any    // *llmrouter.CopilotToken / *llmrouter.CodexToken / *llmrouter.GrokToken
	BaseURL string // compat endpoint
	AccountID string // cloudflare
	GatewayID string // cloudflare
	EnableBinary bool   // claude-code, agy
	StateDir     string // claude-code, agy
}
```

## プロバイダーごとの必須フィールド

| 接頭辞 | 必須 | 備考 |
|---|---|---|
| `claude-code@` | `EnableBinary: true` | ログイン済みの `claude` CLI が `PATH` 上に必要です。任意の `StateDir` でセッションを永続化します。`EnableBinary` がないと、`New` は `[Denied] claudecode: New: EnableBinary is required` を返します |
| `agy@` | `EnableBinary: true` | ログイン済みの Antigravity CLI `agy` が `PATH` 上に必要です。任意の `StateDir` でセッションを永続化します。テキストのみで、画像は破棄されます。`EnableBinary` がないと、`New` は `[Denied] agy: New: EnableBinary is required` を返します |
| `codex@` | `Token`（`*llmrouter.CodexToken`） | `ChatGPT-Account-Id` ヘッダーを送ります。トークンがないと `[Invalid] codex: New: Token is required` を返します |
| `grok@` | `Token`（`*llmrouter.GrokToken`） | xAI の OAuth サブスクリプション |
| `copilot@` | `Token`（`*llmrouter.CopilotToken`） | さらに短期間有効なセッショントークンに交換します |
| `claude@` | `APIKey` | — |
| `openai@` | `APIKey` | 新しい世代のモデルは自動的に Responses API に切り替わります |
| `gemini@` | `APIKey` | プレフィックスが 4096 トークンに達すると `cachedContents` を作成します |
| `xai@` | `APIKey` | console.x.ai の API キー。`grok@` と同じパッケージです。`APIKey` と `Token` のどちらもないと、`New` は `[Invalid] grok: New: APIKey or Token is required` を返します |
| `deepseek@` | `APIKey` | — |
| `mistral@` | `APIKey` | — |
| `nvidia@` | `APIKey` | — |
| `ollama-cloud@` | `APIKey` | — |
| `openrouter@` | `APIKey` | — |
| `cloudflare@` | `APIKey` + `AccountID` | AI Gateway 経由で実行します。任意の `GatewayID` のデフォルトは `default` です |
| `compat@` / `compat[name]@` | `BaseURL` | `BaseURL` が空の場合は `http://localhost:11434/v1` になります。`APIKey` は任意で、空の場合は `Authorization` ヘッダーを送りません |
| `typesafe@` | `APIKey` | `router.New` ではなく `router.NewDecision` で生成します。キーは `console.typesafe.ai/keys` で取得します |

## 関連ページ

- [Claude Code CLI](/ja/core-concepts-claude-code): `EnableBinary` と `StateDir`
- [OAuth トークン](/ja/configuration-oauth): Copilot、Codex、Grok 用の `Token` の取得
- [カスタムエンドポイント](/ja/configuration-endpoints): `BaseURL`、`AccountID`、`GatewayID` の例
