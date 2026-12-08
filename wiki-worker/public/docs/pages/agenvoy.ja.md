# Agenvoy での go-llm-router の使われ方

[Agenvoy](https://agenvoy.com/ja/) は自分のマシン上で 24 時間 365 日動作する Go 製のローカル AI Agent ハーネスです。モデルプロバイダーへの呼び出しはすべて go-llm-router を経由しており、リポジトリにはベンダー固有のコードが残っていません。このページでは Agenvoy のソースに基づき、各サブシステムが呼び出す go-llm-router の API を対応付けます。

## 経緯

go-llm-router は Agenvoy のコミット [2741d4a](https://github.com/agenvoy/Agenvoy/commit/2741d4a3be70c5bfac1bba9e1d5d54a65db15acd) から独立したパッケージとして切り出されました。Agenvoy v0.28.17 以降、Agenvoy の LLM プロバイダーはすべてこのパッケージから提供されています。現在 Agenvoy は `github.com/pardnchiu/go-llm-router v1.0.0` に依存しており、ソース内の 76 ファイルが import しています。

## サブシステムの対応表

| Agenvoy のサブシステム | ソース | 使用している go-llm-router の API | Agenvoy のドキュメント |
| --- | --- | --- | --- |
| モデルレジストリとチャット | `internal/app/agentRegistry.go` | `router.New`、`router.Config`、`Agent.Send`、`StreamAgent.SendStream`、`ErrStreamUnsupported` | [プロバイダー](https://agenvoy.com/ja/providers) |
| Claude Code と Antigravity のサブスクリプション | `internal/app/agentRegistry.go`、`internal/agents/keychain` | `EnableBinary`、`StateDir`、`claudecode.Is`、`claudecode.CheckBinary`、`agy.Is`、`agy.CheckBinary`、`WithSessionID`、`WithCacheTTL` | [Claude Code](https://agenvoy.com/ja/providers-claude-code) |
| サブスクリプションのログインとトークン更新 | `internal/runtime/tui/commandModelAdd.go`、`internal/runtime/routes/handler/providers.go`、`internal/agents/keychain` | `oauth/login/copilot.LoginWithCallback`、`oauth/login/codex.Login`、`oauth/login/grok.LoginWithCallback`、`EnsureFresh`、`EnsureFreshSession` | [Providers API](https://agenvoy.com/ja/rest-api-providers) |
| モデル一覧 | `internal/agents/probe` | 各プロバイダーパッケージの `Models`（`ModelFilter{TextOnly: true}`）、`claudecode.Models`、`agy.Models` | [モデルルーティング](https://agenvoy.com/ja/providers-routing-tiers) |
| 判定モデル | `internal/agents/decision` | `router.NewDecision`、`DecisionAgent.Decide`、`DecisionQuestion`、`typesafe.Models`、`ModelFilter{DecisionOnly: true}` | [TypeSafe](https://agenvoy.com/ja/providers-typesafe-overview) |
| 画像生成 | `internal/agents/image` | `router.New`、`ImageAgent.GenerateImage`、`ImageOptions` | [プロバイダー](https://agenvoy.com/ja/providers) |
| 音声認識 / 音声合成 | `internal/agents/audio` | `router.New`、`Transcribe` + `STTOptions`、`Speak` | [プロバイダー](https://agenvoy.com/ja/providers) |
| クォータ表示 | `internal/utils/event.go`、`internal/runtime/tui/commandProviderUsage.go` | `Usage` と `UsageRemaining`（`codex`、`grok`、`copilot`、`openrouter`、`deepseek`、`claude-code`、`agy`） | [Providers API](https://agenvoy.com/ja/rest-api-providers) |
| OpenAI 互換 API | `internal/runtime/routes/handler/chatCompletions` | `Message`、`ContentPart`、`ImageURL`、`Tool`、`ToolCall`、`Usage`、`ParseReasoning` | [REST API](https://agenvoy.com/ja/rest-api-overview) |

## モデルレジストリとチャット

Agenvoy のモデルはすべて `resolvedAgent` です。呼び出しのたびに、その `provider@model` 用の API キー、OAuth トークン、Cloudflare の `AccountID`/`GatewayID`、または `BaseURL` を keychain から読み込み、`router.Config` を組み立てて `router.New` に渡します。そのため Agenvoy でモデルを追加・切り替えるのは名前を変えるだけで、[モデルルーティング](/ja/core-concepts-routing)と同じルールで解決されます。

- 通常の応答は `Agent.Send` を使います。ストリーミング出力ではまず `StreamAgent` を型アサーションし、失敗すると `ErrStreamUnsupported` を返すため、Agenvoy は非ストリーミングの経路にフォールバックします
- `router.Config` には常に `EnableBinary: true` を設定し、`StateDir` には Agenvoy のセッションディレクトリを指定します
- 起動時に各モデルを `router.New` で一度構築し、初期化に失敗したモデルはレジストリから外されます

## Claude Code サブスクリプション

`claude-code@<model>` を使うと、Agenvoy は API キーなしで Claude サブスクリプション上で動作します（[Claude Code CLI](/ja/core-concepts-claude-code) を参照）。Agenvoy はその上に 2 つの処理を加えています。

- `claudecode.CheckBinary` でローカルの `claude` CLI の存在を確認し、なければそのモデルを非表示にします
- `WithSessionID` で Agenvoy のセッション ID を渡し、1 つの会話が 1 つの Claude Code プロセスを使い続けるようにします。セッションのモデルと推論レベルが固定されている場合は `WithCacheTTL(ctx, "1h")` も設定します（[セッションキャッシュキー](/ja/core-concepts-sessions)を参照）

`agy@<model>` は Antigravity サブスクリプションで同じ経路をたどります（[Antigravity CLI](/ja/core-concepts-agy) を参照）。`agy.CheckBinary` は `agy` CLI がない場合にそのモデルを非表示にし、同じセッションコンテキストによって 1 つの会話が 1 つの Antigravity CLI プロセスを使い続けます。`agy` はキャッシュ TTL を読み取りません。

## サブスクリプションのログインとトークン更新

TUI の `/model add` ピッカーと REST の `providers` ハンドラーは同じログイン関数を共有しています。Copilot はデバイスコードを使い（`LoginWithCallback` が `DeviceCode` を画面に渡します）、Codex と Grok はブラウザで認可を行います。各 `router.Config` を組み立てる前に、keychain が `EnsureFresh`（Codex、Grok）または `EnsureFreshSession`（Copilot）でトークンを更新します。フローは [OAuth トークン](/ja/configuration-oauth)を参照してください。

## 判定モデル

Agenvoy は「この検索結果は目的に関係しているか」「このバックグラウンドコマンドの出力は報告する価値があるか」といった yes/no の質問を、メインのチャットモデルではなく判定モデルに任せます。

- 利用できるモデルは `typesafe.Models` と `openrouter.Models(..., ModelFilter{DecisionOnly: true})` から取得します
- `router.NewDecision` が `DecisionAgent` を構築し、`Decide` は複数の質問を一度に送信します。`Confidence` がしきい値に達した回答だけが使われます
- `search_web` と `fetch_page` の内容のフィルタリング、ファイルと履歴の関連性の判定、バックグラウンドコマンドの出力の監視に使われます

型と結果は[判定質問](/ja/core-concepts-decisions)を参照してください。

## 画像と音声

- 画像：`openai`、`codex`、`xai`、`grok`、`gemini`、`openrouter` の画像モデルを `router.New` で構築し、`GenerateImage` で呼び出します（[画像生成](/ja/core-concepts-images)を参照）
- 音声：`openai`、`gemini`、`openrouter` の STT/TTS モデルを `Transcribe` と `Speak` で呼び出します（[音声出力](/ja/core-concepts-speech)を参照）

## クォータ表示

TUI、`GET /v1/model/quota`、`GET /v1/providers/quota` が表示する残りクォータは、各プロバイダーパッケージの `Usage` から取得します。残高がある場合は金額として、それ以外は 5 時間 / 週 / 合計の割合として表示されます。各値の意味は[残高とクォータ](/ja/configuration-quota)を参照してください。

## OpenAI 互換 API

Agenvoy は `POST /v1/chat/completions` を提供しています。リクエストボディは go-llm-router の `Message` 型と `Tool` 型にそのままデコードされ、`reasoning_effort` は `ParseReasoning` で検証され、ストリーミングされる `Usage` と `ToolCall` も同じ型を再利用します。そのため、OpenAI 互換のクライアントであれば Agenvoy を通じて go-llm-router がサポートするすべてのプロバイダーにアクセスできます。型については[メッセージ型](/ja/api-reference-messages)を参照してください。
