# OAuth 関数

`core/oauth/login/copilot`、`core/oauth/login/codex`、`core/oauth/login/grok` の関数群です。パッケージ名はプロバイダーパッケージと同じ `copilot`、`codex`、`grok` なので、`oauthlogincopilot`、`oauthlogincodex`、`oauthlogingrok` のエイリアスでインポートしてください。

## 関数

| 関数 | Copilot (`oauthlogincopilot`) | Codex (`oauthlogincodex`) / Grok (`oauthlogingrok`) |
|---|---|---|
| `Load` | `func() (*llmrouter.CopilotToken, error)` | `func() (*llmrouter.CodexToken, error)` / `func() (*llmrouter.GrokToken, error)` |
| `HasToken` | `func() bool` | `func() bool` |
| `ClearToken` | `func() error` | `func() error` |
| `LoginWithCallback` | `func(ctx context.Context, onCode func(*DeviceCode)) (*llmrouter.CopilotToken, error)` | `func(ctx context.Context, onURL func(string)) (*llmrouter.CodexToken, error)` / `(*llmrouter.GrokToken, error)` |
| `Login` | — | Codex のみ：`func(ctx context.Context, onURL func(string), onCode func(*DeviceCode)) (*llmrouter.CodexToken, error)`。ブラウザーのコールバックとデバイスコードのログインを同時に実行し、最初に得られたトークンを返します。両方失敗した場合は 2 つのエラーを結合して返します |
| `LoginWithDeviceCode` | — | Codex のみ：`func(ctx context.Context, onCode func(*DeviceCode)) (*llmrouter.CodexToken, error)` |
| `Submit` | — | Grok のみ：`func(input string) error`。貼り付けられた認可コードまたはコールバック URL 全体で、保留中の `LoginWithCallback` を完了させます |
| `EnsureFresh` | — | `func(ctx context.Context, token *llmrouter.CodexToken) (*llmrouter.CodexToken, error)` / `GrokToken` 版も同様 |
| `EnsureFreshSession` | `func(ctx context.Context, token *llmrouter.CopilotToken, refresh *llmrouter.CopilotRefreshToken) (*llmrouter.CopilotRefreshToken, error)` | — |

## Copilot デバイスフローの型

| 型 | フィールド |
|---|---|
| `DeviceCode` | `DeviceCode`、`UserCode`、`VerificationURI`、`ExpiresIn`、`Interval`。`onCode` に渡されるので、呼び出し側は `UserCode` と `VerificationURI` を表示できます |
| `GopilotAccessToken` | `AccessToken`、`TokenType`、`Scope`、`Error`。デバイスフローでアクセストークンをポーリングしたときのレスポンス |

## Codex デバイスコードの型

| 型 | フィールド |
|---|---|
| `DeviceCode` (`oauthlogincodex`) | `VerificationURI`、`UserCode`、`ExpiresAt`。`onCode` に渡されるので、呼び出し側は `UserCode` の入力先と期限を表示できます |

## トークンの型

トークンの型 `CopilotToken`、`CopilotRefreshToken`、`CodexToken`、`GrokToken` は `core` にあります。`CodexToken` と `GrokToken` は `Expired() bool` を公開しています。

## 関連ページ

- [OAuth トークン](/ja/configuration-oauth): キーチェーンのキーとログインフロー
