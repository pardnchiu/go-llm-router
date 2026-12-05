# OAuth トークン

Copilot、Codex、Grok のトークンの保存場所、ログイン方法、更新の仕組みを説明します。

## キーチェーンへの保存

3 つの OAuth プロバイダーのトークンは、`go-pkg/filesystem/keychain` によってシステムのキーチェーン（macOS キーチェーン、Linux の `secret-tool`）に保存されます。

| プロバイダー | キーチェーンのキー | ログイン |
|---|---|---|
| Copilot | `COPILOT_OAUTH_TOKEN` | デバイスフロー。`LoginWithCallback` が表示用の `*DeviceCode` を渡します |
| Codex | `CODEX_OAUTH_TOKEN` | PKCE のブラウザーコールバック（`LoginWithCallback` が認可 URL を渡す）またはデバイスコード（`LoginWithDeviceCode` が `*DeviceCode` を渡す）。`Login` は両方を実行し、先に完了したほうを採用します |
| Grok | `GROK_OAUTH_TOKEN` | PKCE のブラウザーコールバック。ブラウザーがローカルのコールバックに到達できない場合は、`Submit` が貼り付けられたコードまたはコールバック URL を受け取ります |

3 つとも読み取り時に旧キー `agenvoy.copilot.token`、`agenvoy.codex.token`、`agenvoy.grok-oauth.token` にフォールバックするため、既存のインストールでは再ログインは不要です。

## ローカルのブラウザーなしでログインする

リモートやヘッドレスのマシンでは、`localhost` へのブラウザーコールバックは届きません。その場合は次の 2 つの方法を使います。

| プロバイダー | 方法 | 動作 |
|---|---|---|
| Codex | デバイスコード | `onCode` が `VerificationURI`（`https://auth.openai.com/codex/device`）、`UserCode`、`ExpiresAt` を受け取り、ユーザーは任意のデバイスでコードを入力します。デバイスコードログインが有効でないアカウントには `device code login is not enabled for this account; use the browser login` が返ります |
| Grok | 貼り付け | 認可後、ユーザーはコードまたはリダイレクト先の URL 全体をコピーします。`Submit` はその `state` を保留中のログインと照合して完了させます。`error` を含む URL ではそのエラーを返します。同じログインへの 2 回目の送信や、待機中のログインがない状態での送信は拒否されます |

Codex と Copilot のデバイスコードのポーリングは同じタイミングを使います。間隔はサーバーの `interval`（なければ `llmrouter.IntervalBackoff` の 5 秒）で、`llmrouter.TimeoutWait`（10 分）またはサーバーの有効期限のどちらか早いほうで停止します。Copilot が `slow_down` を返すと間隔に 5 秒加算してポーリングを続けます。

## 保存済みトークンの使用

```go
token, err := oauthlogincodex.Load()
if err != nil {
	return err
}
agent, err := router.New(router.Config{Name: "codex@gpt-5.1-codex", Token: token})
```

`core/oauth/login/copilot`、`core/oauth/login/codex`、`core/oauth/login/grok` のログイン用パッケージの名前は、プロバイダーパッケージと同じ `copilot`、`codex`、`grok` です。`oauthlogincopilot`、`oauthlogincodex`、`oauthlogingrok` としてインポートしてください（`oauthlogincodex "github.com/pardnchiu/go-llm-router/core/oauth/login/codex"`）。Grok のトークンは `Name: "grok@<model>"` で `router.New` に渡します。`xai@` は代わりに API キーを受け取ります。何も保存されていない場合 `Load` は `nil, nil` を返し、その後 `router.New` が `Token is required`（Grok では `[Invalid] grok: New: APIKey or Token is required`）で失敗します。

## 更新

`EnsureFresh`（Codex、Grok）は有効期限の `llmrouter.ExpirySafety`（60 秒）前になると OAuth トークンを更新し、新しいトークンをキーチェーンに書き戻します。`EnsureFreshSession`（Copilot）はセッションの有効期限の 60 秒前になると、保存されている GitHub トークンを新しい短期のセッショントークンに交換し、メモリ上にのみ保持します。`expires_in` のない Codex / Grok のトークンレスポンスは、`llmrouter.ExpiryToken`（1 時間）有効とみなされます。どちらも agent が認証ヘッダーを組み立てるたびに実行されるため、長時間動くプロセスでも独自の更新スケジューラーは不要です。

## 関連ページ

- [OAuth 関数](/ja/api-reference-oauth): `Load`、`Login`、`LoginWithCallback`、`LoginWithDeviceCode`、`Submit`、`EnsureFresh` のシグネチャ
