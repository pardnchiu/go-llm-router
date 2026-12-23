# ヘルパー関数

Agent インターフェースの外にある、単独で使えるヘルパー関数です。

## HTTP とモデルのチェック

| シンボル | シグネチャ | 説明 |
|---|---|---|
| `NewHTTPClient` | `func() *http.Client` | 全体のタイムアウトは `TimeoutHTTPLong`（15 分） |
| `NewStreamHTTPClient` | `func() *http.Client` | 全体のタイムアウト `TimeoutHTTPLong` に加え、`http.DefaultTransport` の複製に `TimeoutHTTPShort`（15 秒）のレスポンスヘッダータイムアウトを設定します。`codex`、`grok` / `xai`、および Codex / Grok の OAuth リクエストで使われます |
| `SupportTemperature` | `func(providerName, model string) bool` | Claude、`gpt-5` 系、`deepseek-reasoner`、Gemini のプレビュー版は temperature を受け付けません |
| `ResponsesAPI` | `func(providerName, model string) bool` | Chat Completions ではなく Responses を選ぶかを判定します。`openai` の Responses パスでは、system メッセージを先頭の `developer` input 項目として送ります。`copilot` では、モデルの `supported_endpoints` に `/responses` も `/chat/completions` も含まれない場合にのみ適用されます |
| `summary.VoiceReply` (`core/api_key/gemini/summary`) | `func(ctx context.Context, text string) (string, error)` | 320 文字を超えるテキストを Gemini で読み上げ向けの返答に要約します |

## タイミング定数

| シンボル | 値 | 用途 |
|---|---|---|
| `TimeoutHTTPShort` | 15 s | レスポンスヘッダーのタイムアウト、モデル一覧 / 使用量の照会、OAuth コールバックサーバーの読み書き、Copilot のモデル検索とデバイスフローのポーリング用クライアント |
| `TimeoutHTTPLong` | 15 min | リクエスト用クライアント全体のタイムアウト |
| `TimeoutWait` | 10 min | デバイスコードのポーリング（Codex、Copilot）の上限と、Gemini ストリームのアイドル時間 |
| `IntervalBackoff` | 5 s | サーバーが間隔を返さない場合のデバイスコードのポーリング間隔、および Copilot の `slow_down` で加算される幅 |
| `ExpiryToken` | 1 h | トークンレスポンスに `expires_in` がない場合の Codex / Grok トークンの有効期間、および Gemini のコンテキストキャッシュの TTL |
| `ExpirySafety` | 60 s | トークンの更新や Gemini キャッシュの期限切れ扱いを始める、有効期限前の余裕 |

## セッション

| シンボル | シグネチャ | 説明 |
|---|---|---|
| `WithSessionID` | `func(ctx context.Context, id string) context.Context` | 前後の空白を取り除いたセッション ID を付与します。ID が空の場合は `ctx` をそのまま返します |
| `SessionID` | `func(ctx context.Context) string` | 付与された ID。なければ `""` |
| `SessionUUID` | `func(ctx context.Context) string` | ID の SHA-256 を UUID 形式にしたもの。ID が付与されていなければ `""` |
| `WithCacheTTL` | `func(ctx context.Context, ttl string) context.Context` | `"1h"` などのプロンプトキャッシュ TTL を、前後の空白を取り除いて付与します。値が空の場合は `ctx` をそのまま返します |
| `CacheTTL` | `func(ctx context.Context) string` | 付与された TTL。なければ `""` |

## Temperature

| シンボル | シグネチャ | 説明 |
|---|---|---|
| `Temperature` | `int` | `TemperatureNone`、`TemperatureLow`、`TemperatureMedium`、`TemperatureHigh` |
| `WithTemperature` | `func(ctx context.Context, t Temperature) context.Context` | リクエストに temperature の上書きを付与 |
| `ApplyTemperature` | `func(ctx context.Context, body map[string]any)` | context に従って `body["temperature"]` を書き換えるか削除。ボディに `temperature` がなければ何もしない |
| `TEMPERATURE_LOW` / `TEMPERATURE_MEDIUM` / `TEMPERATURE_HIGH` | `const` | 0.3（プロバイダーのデフォルト）/ 0.7 / 0.9 |

## アプリ識別と User-Agent

API キー型プロバイダーのリクエストに適用される、プロセス全体のアプリ識別設定です。

| シンボル | シグネチャ / 値 | 説明 |
|---|---|---|
| `DEFAULT_APP_NAME` | `"pardnchiu/go-llm-router"` | `SetApp` 未呼び出し時のデフォルト `App.Name` |
| `DEFAULT_APP_URL` | `"https://github.com/pardnchiu/go-llm-router"` | `SetApp` 未呼び出し時のデフォルト `App.URL` |
| `App` | `struct { Name, URL string }` | `CurrentApp` が返すアプリ識別情報 |
| `SetApp` | `func(name, url string)` | プロセス全体の `App` をアトミックに設定（前後の空白を除去）。`name` が空の場合は無視 |
| `CurrentApp` | `func() App` | 設定済みの `App` を返します。未設定時は `{DEFAULT_APP_NAME, DEFAULT_APP_URL}` |
| `WithUserAgent` | `func(client *http.Client) *http.Client` | `client` のシャローコピーを返し、リクエストに `User-Agent` ヘッダーがない場合に `CurrentApp().Name` を自動付与する `Transport` でラップします |

- API キー型プロバイダー（`claude`、`openai`、`gemini`、`deepseek`、`mistral`、`nvidia`、`ollamacloud`、`cloudflare`、`compat`、`typesafe`、および `core/grok` の `xai` API キーモード）は HTTP クライアントを `WithUserAgent` でラップします。
- `openrouter` はチャット、モデル一覧、使用量照会の各リクエストで `User-Agent`、`X-OpenRouter-Title`、`HTTP-Referer`（`App.URL` が空でない場合）を送信します。
- OAuth トークン型プロバイダー（`codex`、`copilot`、`grok` の OAuth モード）には `WithUserAgent` は適用されません。

## リクエストヘルパー

| シンボル | シグネチャ | 説明 |
|---|---|---|
| `WithPreloadTools` | `func(ctx context.Context, names []string) context.Context` | `claude-code` と `agy` が最初からスキーマを埋め込むツール名。空のリストでは `ctx` をそのまま返す |
| `PreloadTools` | `func(ctx context.Context) []string` | 付与された名前。なければ `nil` |
| `StripReasoning` | `func(messages []Message) []Message` | `ReasoningContent` を空にした `messages` のコピー。OpenAI 互換プロバイダーと `copilot` が送信前に適用 |

## 関連ページ

- [セッションキャッシュキー](/ja/core-concepts-sessions): キーと TTL を使うプロバイダー
- [temperature の上書き](/ja/core-concepts-temperature)：`temperature` を送るプロバイダー
