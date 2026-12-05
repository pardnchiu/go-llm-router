# アーキテクチャ

`go-llm-router` は 3 つの層で構成されています。契約層（`core`）、組み立て層（`core/router`）、そしてプロバイダーアダプターです。このページでは層同士の関係だけを示します。モジュールごとの図、シーケンス図、状態遷移図は[アーキテクチャドキュメントの全体版](https://github.com/pardnchiu/go-llm-router/blob/master/doc/architecture.md)にあります。

## 概要

```mermaid
graph TB
    App[Caller] --> Router[router.New]
    Router --> Registry[newFn prefix table]
    Registry --> KeyAgents[API-key agents core/api_key]
    Registry --> GrokAgent[xai / grok agent core/grok]
    Registry --> OAuthAgents[OAuth agents core/oauth]
    Registry --> CompatAgent[compat agent]
    Registry --> CLIAgents[claude-code / agy agents core/oauth/binary]
    KeyAgents --> Core[core contracts]
    GrokAgent --> Core
    OAuthAgents --> Core
    CompatAgent --> Core
    CLIAgents --> Core
    CLIAgents --> TextTool[texttool protocol]
    CLIAgents --> CLI[claude / agy CLI process]
    OAuthAgents --> Login[core/oauth/login]
    GrokAgent --> Login
    Login --> Keychain[go-pkg keychain]
    Core --> Stream[Stream event normalization]
    Core --> Usage[Usage normalization]
    Core --> Media[Image / audio interfaces]
```

## 層

| 層 | パッケージ | 責務 | 依存の方向 |
|---|---|---|---|
| 契約 | `core` | Agent インターフェース、メッセージと使用量の型、推論レベル、モード、モデル分類、SSE の正規化、オプションのマルチモーダルインターフェース | どのプロバイダーにも依存しない |
| 組み立て | `core/router` | `provider@model` から Agent を構築し、未知のプレフィックスを compat に書き換える | `core` とすべてのプロバイダーに依存 |
| アダプター | API キー：`core/api_key/{claude,openai,gemini,deepseek,mistral,nvidia,ollamacloud,openrouter,cloudflare,compat,typesafe}`、両方の認証方式：`core/grok`、OAuth：`core/oauth/codex`、`core/oauth/copilot`、ローカル CLI：`core/oauth/binary/claudecode`、`core/oauth/binary/agy` | メッセージ変換、ワイヤーフォーマットの差異吸収、モデル一覧、オプション機能 | `core` と共有ヘルパーに依存 |
| 共有ヘルパー | `core/oauth/copilot/response`、`core/oauth/binary/texttool` | Responses API の入力・ツール・出力の変換、CLI プロバイダー向けテキスト版ツール呼び出しプロトコル（プロンプト、応答の解析、トランスクリプトの描画） | `core` に依存 |
| 認証情報 | `core/oauth/login/copilot`、`core/oauth/login/codex`、`core/oauth/login/grok` | ログインフロー、トークンの保存と更新 | `core` と go-pkg の keychain に依存 |
| ユーティリティ | `core/api_key/gemini/summary` | `VoiceReply`：320 文字を超えるテキストを Gemini で読み上げ用の要約に書き換える。キーは keychain の `GEMINI_API_KEY` から読み込む | go-pkg のみに依存 |

多数の LLM API を呼び出す他のツールのうち、LiteLLM、Bifrost、GoModel は別サービスとしてデプロイする AI ゲートウェイという位置付けですが、`go-llm-router` は Go プログラムに import するライブラリで、間にプロキシを挟みません。OpenRouter はホスト型の統一インターフェースですが、ここでは各プロバイダーをそれぞれの API キーまたは OAuth トークンで直接呼び出し、`openrouter` 自体も 16 のプロバイダープレフィックスの 1 つです。LangChainGo、Eino、Genkit はチェーン、Agent、RAG のためのアプリケーションフレームワークですが、このプロジェクトはプロバイダー呼び出し層だけを扱い、単体で使います。go-openai と openai-go は OpenAI API に特化していますが、ここでは 1 つの `Agent` インターフェースで 16 のプロバイダープレフィックスを切り替えます。同じく複数のプロバイダーをラップする gollm、GoAI、Jetify AI、Python ライブラリの any-llm と比べると、`go-llm-router` は `provider@model` 文字列ルーティング、ローカルの Claude Code と Antigravity CLI のドライバー、keychain に保存する Copilot / Codex / Grok の OAuth、クォータと残高の照会、キャッシュトークンを保持する使用量の正規化を備えています。

## アダプターのグループ

| グループ | パッケージ | ワイヤーフォーマット |
|---|---|---|
| OpenAI 互換 | `openai`、`deepseek`、`mistral`、`nvidia`、`openrouter`、`ollamacloud`、`compat` | Chat Completions。OpenAI の新しい世代は Responses に切り替わります |
| Cloudflare | `cloudflare` | Workers AI の `/ai/run` に `{model, input}` ボディを AI Gateway（`cf-aig-gateway-id`）経由で送信。ストリーミングなし |
| Anthropic | `claude` | Messages API。4.5 / 4.1 モデルでは `budget_tokens` による thinking、より新しいモデルでは adaptive thinking と `output_config.effort` |
| Google | `gemini` | 生の JSON Schema ツール（`parametersJsonSchema`）と `cachedContents` によるプレフィックスキャッシュを使う `:generateContent` |
| xAI | `grok` | Responses API と画像エンドポイント。1 つのパッケージが `xai`（API キー）と `grok`（OAuth）を担当し、違いは `Authorization` ヘッダーだけです |
| OAuth プロキシ | `copilot`、`codex` | セッショントークンが必要なベンダー内部のエンドポイント：`copilot` はモデルの `supported_endpoints` に `/responses` があれば Responses、`/chat/completions` だけなら Chat Completions、どちらもなければ `ResponsesAPI` を使い、`codex` は常に ChatGPT バックエンドの Responses エンドポイントを使います |
| ローカル CLI | `claudecode`、`agy` | stdin/stdout 上の stream-JSON（`claude -p`、`agy --input-format stream-json`）、セッションごとに 1 プロセス、`texttool` によるテキストプロトコルのツール呼び出し |

`agy` は `claudecode` と同じパッケージ構成を保つため、ACP（`agy acp`）ではなく CLI のヘッドレス stream-json モードを使います。CLI アダプターは `Send` しか実装していないため、ACP がストリーミングする思考テキストには受け手がありません。[Antigravity CLI](/ja/core-concepts-agy) を参照してください。

## 横断的な原則

| 原則 | 意味 |
|---|---|
| 一方向の依存 | アダプターは `core` と共有ヘルパー（`openai`、`codex`、`copilot`、`grok` は `core/oauth/copilot/response`、`claudecode` と `agy` は `core/oauth/binary/texttool`）に依存します。`codex`、`copilot`、`grok` はトークン更新のためにそれぞれの `core/oauth/login` パッケージも呼び出します。アダプター間の依存の例外は 1 つだけで、`codex` が `openai` の画像ヘルパーを再利用しています |
| 機能はインターフェース | ストリーミング、推論の上下限、画像、STT、TTS は、フラグや設定フィールドではなくオプションのインターフェースです |
| エラーはステータスを保持 | `Send` はアップストリームの HTTP ステータスを返します。ストリームの失敗は `Provider` / `Code` / `Body` を保持した `*llmrouter.StreamError` にラップされます |
| 読み取り上限は契約層に定義 | ストリーミングしない音声ボディは 64 MiB、エラーボディは 8 KiB、エラーフレームは 512 バイト、JSON ボディは 64 KiB で、いずれも `core` に一度だけ定義されています |
| HTTP クライアントとタイミングの共有 | `llmrouter.NewHTTPClient` は 15 分のタイムアウトを設定します。`NewStreamHTTPClient` は `codex`、`xai`、`grok` と OAuth ログインのリクエスト向けに 15 秒のレスポンスヘッダータイムアウトを追加します。タイムアウト、ポーリングのバックオフ、有効期限のマージンは、すべてのアダプターが共有する `core` の定数です |

## さらに読む

- [アーキテクチャドキュメントの全体版](https://github.com/pardnchiu/go-llm-router/blob/master/doc/architecture.md)：モジュールごとの図、リクエストのシーケンス、OAuth とストリームの状態遷移
- [Agent 契約](/ja/core-concepts)：Agent インターフェースとオプション機能
- [モデルルーティング](/ja/core-concepts-routing)：`provider@model` の解決方法
- [インターフェースとルーター](/ja/api-reference)：エクスポートされるインターフェースとプロバイダーパッケージ
