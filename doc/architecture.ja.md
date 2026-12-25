# go-llm-router - アーキテクチャ

最終更新：2026-12-25

> [README](./README.ja.md) に戻る

## 目次

- [概要](#概要)
- [モジュール: core](#モジュール-core)
- [モジュール: router](#モジュール-router)
- [モジュール: プロバイダーアダプター](#モジュール-プロバイダーアダプター)
- [モジュール: ストリーミング](#モジュール-ストリーミング)
- [モジュール: oauth](#モジュール-oauth)
- [モジュール: マルチモーダル](#モジュール-マルチモーダル)
- [モジュール: 判定](#モジュール-判定)
- [モジュール: モデル一覧とフィルター](#モジュール-モデル一覧とフィルター)
- [データフロー](#データフロー)
- [ステートマシン](#ステートマシン)

## 概要

```mermaid
graph TB
    App[呼び出し側] --> Router[router.New]
    App --> DecisionRouter[router.NewDecision]
    DecisionRouter --> DecisionAgents[typesafe / openrouter 判定 Agent]
    DecisionAgents --> Core
    Router --> Registry[newFn プレフィックステーブル]
    Registry --> KeyAgents[API キー方式の Agent]
    Registry --> OAuthAgents[OAuth Agent]
    Registry --> CompatAgent[compat Agent]
    Registry --> CLIAgent[claude-code / agy Agent]

    KeyAgents --> Core[core 契約]
    OAuthAgents --> Core
    CompatAgent --> Core
    CLIAgent --> Core
    CLIAgent --> TextTool[core/oauth/binary/texttool]
    CLIAgent --> LocalCLI[ローカルの claude / agy CLI]

    OAuthAgents --> OAuth[core/oauth/login]
    OAuth --> Keychain[go-pkg keychain]

    Core --> Stream[ストリームイベントの正規化]
    Core --> Usage[使用量の正規化]
    Core --> Media[画像 / 音声インターフェース]
    Core --> Decision[判定インターフェース]
    Core --> HTTP[go-pkg http]
```

`core` は契約と共通の振る舞いを定義し、具体的なプロバイダーを一切知りません。プロバイダーパッケージは `core` に一方向で依存します。プロバイダーパッケージは認証方式ごとにまとめられています：`core/api_key/*`（API キー）、`core/oauth/{codex,copilot}`（OAuth トークン。ログインとリフレッシュのフローは `core/oauth/login/*`）、`core/oauth/binary/*`（ローカル CLI バイナリ）。`core/grok` は同じ xAI API に対して API キー（`xai`）と OAuth トークン（`grok`）の両方を扱うため、独立した位置に置かれています。共通のワイヤーロジックは 2 つのヘルパーパッケージにあります：`core/oauth/copilot/response`（Responses の入力 / ツール変換。`copilot`、`openai`、`codex`、`grok` が使用）と `core/oauth/binary/texttool`（テキストの `<tool_call>` プロトコル、そのプロンプト、トランスクリプトのレンダリング。`claudecode` と `agy` が使用）。プロバイダー間の直接 import は 1 つだけで、`codex` が `openai` の画像ヘルパーを再利用しています。

## モジュール: core

Agent 契約、メッセージと使用量の型、そしてすべてのプロバイダーが共有する推論 / モード / ストリーミング / モデル分類のロジックを保持します。

```mermaid
graph TB
    subgraph core
        Type[type.go<br/>Agent / Message / Output / Usage]
        Reasoning[reasoning.go<br/>Reasoning / ModelFilter]
        Mode[mode.go<br/>Mode / SupportFast]
        Provider[provider.go<br/>SupportTemperature / ResponsesAPI]
        Stream[stream.go<br/>OpenStream / StreamChat / StreamResponses]
        SSE[sse.go<br/>ScanSSE]
        Idle[idle.go<br/>WatchIdle / TouchIdle / DecodeFrame]
        Prefix[prefix.go<br/>PROVIDER_* / Providers]
        Image[image.go<br/>ImageAgent / ImagePixelSize]
        Audio[audio.go<br/>STTAgent / TTSAgent / WrapPCM16]
        DecisionFile[decision.go<br/>DecisionAgent / DecisionBody / HTTPErrorLabel]
        Session[session.go<br/>WithSessionID / SessionUUID]
        Temp[temperature.go<br/>WithTemperature / ApplyTemperature]
        Preload[preload_tools.go<br/>WithPreloadTools / PreloadTools]
        AppID[app.go<br/>SetApp / CurrentApp / WithUserAgent]
    end
    Stream --> SSE
    Stream --> Idle
    Image --> Type
    Audio --> Type
    DecisionFile --> Type
    Reasoning --> Type
```

| ファイル | 役割 |
|---|---|
| `type.go` | `Agent` / `StreamAgent` インターフェース、メッセージとツールの型、`Usage.UnmarshalJSON` によるプロバイダー横断のフィールド吸収 |
| `reasoning.go` | 6 段階の推論レベル、エイリアスの解析、`ClampReasoning`、マーカーによるモデル分類と `ModelFilter` |
| `mode.go` | `default` / `fast` モードとベンダーごとの fast tier 対応 |
| `provider.go` | `temperature` 対応、Responses API へのルーティング、共有 HTTP クライアント |
| `stream.go` / `sse.go` | SSE のスキャン、2 つのストリーム形式のイベント正規化、エラーのラップ |
| `idle.go` | ストリームのウォッチドッグ：アイドルおよびコンテンツなしのプローブ、退化した繰り返しの検出、単発のデコード不能フレームの許容 |
| `prefix.go` | `PROVIDER_*` プレフィックス定数と `Providers()` |
| `image.go` / `audio.go` | オプションのマルチモーダルインターフェースと、サイズ、サンプルレート、WAV フレーミング用の純粋なヘルパー |
| `decision.go` | `DecisionAgent`、質問と回答の型、共有のリクエストビルダーとレスポンスデコーダー、HTTP エラーのラベル付け |
| `session.go` | context スコープのセッション ID。UUID にハッシュ化され、プロバイダーがプロンプトキャッシュのキーまたはアフィニティヘッダーとして送信します。要求されたキャッシュ TTL も保持。CLI プロバイダーは、ID が単一の安全なパス要素であれば生の ID を、そうでなければ UUID を状態フォルダー名に使用 |
| `temperature.go` | context スコープの temperature 上書きと `TEMPERATURE_*` プリセット |
| `preload_tools.go` | CLI プロバイダーがスキーマを埋め込むツール名の context スコープのリスト |
| `app.go` | プロセス全体の原子的アプリ識別子（`SetApp` / `CurrentApp`）と、API キーおよび Grok クライアントが使う `WithUserAgent` HTTP transport ラッパー |

## モジュール: router

唯一の組み立て地点で、`provider@model` 文字列を具体的な Agent に変換します。

```mermaid
graph TB
    Name["名前: provider@model"] --> Cut[プレフィックスとモデルに分割]
    Cut --> Lookup{プレフィックスが newFn にある？}
    Lookup -- はい --> Build[そのコンストラクターを呼ぶ]
    Lookup -- "いいえ、@ あり" --> Rewrite["compat[prefix]@model に書き換え"]
    Lookup -- "いいえ、@ なし" --> Err[unknown provider エラー]
    Rewrite --> Build
    Build --> Agent[llmrouter.Agent]
```

プレフィックスには角括弧付きのインスタンス名（`compat[lmstudio]@model`）も付けられます。`compatPrefix` がそれを取り出して Agent の `Name()` のプレフィックスにするため、1 つの compat アダプターで複数のエンドポイントを同時に表せます。

`router.NewDecision` は判定 Agent 用の 2 つ目の小さなファクトリーで、`typesafe@` と `openrouter@` だけを受け付け、`llmrouter.DecisionAgent` を返します。

## モジュール: プロバイダーアダプター

すべてのプロバイダーパッケージは同じファイル構成を使い、変換ロジックだけが異なります。

```mermaid
graph TB
    subgraph provider
        New[new.go<br/>Agent 構造体 / Name]
        Send[send.go<br/>メッセージ変換 / 非ストリームリクエスト]
        StreamFile[stream.go<br/>ストリーミングリクエスト]
        Models[models.go<br/>モデル一覧 + フィルター]
        ReasoningFile[reasoning.go<br/>ReasoningLimits]
        Extra[usage.go / image.go / audio.go<br/>オプション機能]
    end
    New --> Send
    New --> StreamFile
    Send --> CoreHTTP[core / go-pkg http]
    StreamFile --> CoreStream[llmrouter.OpenStream]
    Models --> Filter[ModelFilter]
```

| グループ | パッケージ | ワイヤー形式 |
|---|---|---|
| OpenAI 互換 | `openai`, `deepseek`, `mistral`, `nvidia`, `openrouter`, `ollamacloud`, `cloudflare`, `compat` | Chat Completions。新しい世代の OpenAI モデルは Responses に切り替え、システムプロンプトを先頭の `developer` input 項目として送信 |
| Anthropic | `claude` | thinking budget 変換付きの Messages API |
| Google | `gemini` | 生の JSON Schema ツール（`parametersJsonSchema`）と `cachedContents` を使う `:generateContent` |
| xAI | `grok`（API キーなら `xai@`、OAuth トークンなら `grok@`） | 両プレフィックス共通のボディビルダーと SSE パーサーを持つ Responses API（関数ツールがあるとサーバー側の `x_search` ツールを追加）と画像エンドポイント。プレフィックスの違いは `Authorization` ヘッダーのみ |
| TypeSafe | `typesafe` | 判定専用の `/v1/systemone`。チャット経路なし |
| OAuth プロキシ | `copilot`, `codex` | セッショントークンが必要なベンダー内部の Responses エンドポイント |
| Claude Code CLI | `claudecode` | HTTP なし：ローカルの `claude -p` プロセスを stream-json で駆動し、共有の `texttool` `<tool_call>` プロトコルでツールをレンダリングし、セッションごとに 1 プロセスを保持（アイドルのものは 15 分後に回収） |
| Antigravity CLI | `agy` | HTTP なし：ネイティブの `search_web` だけを公開する専用カスタム Agent を通じてローカルの `agy` stream-json プロセスを駆動し、共有の `texttool` プロトコルでツールをレンダリングし、テキストのみを送信（画像はプレースホルダーに置換）、セッションごとに 1 プロセスを保持（アイドルのものは 15 分後に回収）。`StateDir` があれば `--conversation` で再開し、なければプロセス終了時に会話とその `brain/` トランスクリプトを削除 |

`agy` は Agent Client Protocol（`agy acp`）ではなく、意図的に CLI のヘッドレス stream-json モードを使っています。2 つの CLI プロバイダーは `claudecode` と同じ構成（セッションごとに 1 つの stream-json プロセス、共有の `texttool` プロトコル、`Send` のみ）にそろえているため、1 つのパターンとして開発・保守できます。Claude Code にはネイティブの ACP がありません。ACP の主な追加要素は思考テキストのストリーミング（`agent_thought_chunk`）ですが、CLI プロバイダーが `SendStream` を公開していない間は何ももたらしません。`agy` を ACP に切り替える価値を再検討するのは、その状況が変わったときだけです。

## モジュール: ストリーミング

2 つの上流形式は 1 つのイベント型にまとめられるため、呼び出し側が両者を区別することはありません。

```mermaid
graph LR
    Req[OpenStream] --> Check{Content-Type}
    Check -- text/event-stream --> Scan[ScanSSE]
    Check -- その他すべて --> Unsupported[StreamError + ErrStreamUnsupported]
    Scan --> Chat[StreamChat<br/>Chat Completions]
    Scan --> Responses[StreamResponses<br/>Responses API]
    Chat --> Events[StreamEvent チャネル]
    Responses --> Events
    Events --> Text[text]
    Events --> Reason[reasoning]
    Events --> Tool[tool_call]
    Events --> UsageEvt[usage]
    Events --> Done[done / error]
```

`OpenStream` はすべての SSE ボディを `WatchIdle` でラップします。SSE を自前で解析する `Send` 経路（`codex`、`xai`、`grok`）も同様にラップします。データのない、またはコンテンツのないプローブが 3 回連続するか、直近の出力に退化した繰り返しがあると、`context.DeadlineExceeded` をラップした `[Timeout]` エラーでストリームを終了するため、呼び出し側は通常のタイムアウトと同じようにリトライできます。単発のデコード不能フレームはスキップされ、3 回連続した場合にのみストリームが失敗します。ストリームに長さの上限はありませんが、1 つのフレームが 64 MiB を超えると `[Limit]` エラーで終了します。エラーに引用されるフレームは 512 バイト、エラーボディは 8 KiB で切り詰められます。

## モジュール: oauth

3 つの OAuth ログインフロー（`core/oauth/login/{copilot,codex,grok}`）はすべて同じ骨格を共有し、トークンを keychain に保存します。

```mermaid
graph TB
    subgraph oauth
        Login[LoginWithCallback / Login<br/>device flow / PKCE / device code]
        Submit[Submit<br/>貼り付けたコード、Grok]
        Store[Load / HasToken / ClearToken]
        Fresh[EnsureFresh / EnsureFreshSession]
    end
    Submit --> Login
    Login --> Keychain[(keychain)]
    Store --> Keychain
    Fresh --> Keychain
    Fresh --> Agent[Agent.authHeader]
    Agent --> Upstream[プロバイダーのエンドポイント]
```

`Load` はまず現在のキーを読み、なければ旧来の `agenvoy.*` キーにフォールバックします。Copilot は短期間有効なセッショントークンへの交換をもう 1 回追加で行います。Codex と Grok のコールバックサーバーは最初に `state` を確認し、一致しないリクエストを無視するため、無関係なリクエストでログインが終了することはありません。コールバックが繰り返されてもログインは停止しません。HTTP 200 以外、またはアクセストークンのないトークン応答は拒否され、エラーになります。

## モジュール: マルチモーダル

```mermaid
graph TB
    ImageAgent[llmrouter.ImageAgent] --> OpenAIImg[openai<br/>/v1/images/*]
    ImageAgent --> CodexImg[codex<br/>Responses image_generation]
    ImageAgent --> GeminiImg[gemini<br/>:generateContent]
    ImageAgent --> GrokImg[xai / grok<br/>/v1/images/*]
    ImageAgent --> OpenRouterImg[openrouter<br/>/api/v1/images]
    STT[llmrouter.STTAgent] --> OpenAISTT[openai<br/>/v1/audio/transcriptions]
    STT --> GeminiSTT[gemini<br/>逐語トランスクリプト]
    STT --> OpenRouterSTT[openrouter<br/>/api/v1/audio/transcriptions]
    TTS[llmrouter.TTSAgent] --> OpenAITTS[openai<br/>/v1/audio/speech]
    TTS --> GeminiTTS[gemini<br/>AUDIO モダリティ + WrapPCM16]
    TTS --> OpenRouterTTS[openrouter<br/>/api/v1/audio/speech + WrapPCM16]
```

画像と音声のモデルは Agent のモデルそのものです。`codex` だけはバックエンドでチャットモデルから生成します。音声ダウンロードの上限は `openai` が 64 MiB、より長いテキストを受け付けるモデルを持つ `openrouter` が 256 MiB です。超過した音声は切り詰められず、`[Limit]` エラーになります。

## モジュール: 判定

```mermaid
graph TB
    NewDecision[router.NewDecision] --> TypeSafeAgent[typesafe.Agent<br/>判定専用]
    NewDecision --> OpenRouterAgent[openrouter.Agent]
    NewRouter[router.New] --> OpenRouterAgent
    TypeSafeAgent --> Body[llmrouter.DecisionBody]
    OpenRouterAgent --> Body
    Body --> TypeSafeAPI[typesafe<br/>/v1/systemone]
    Body --> OpenRouterAPI[openrouter<br/>/api/alpha/decisions]
    TypeSafeAPI --> Decode[DecisionResponse.Result]
    OpenRouterAPI --> Decode
    Decode --> Result[llmrouter.DecisionResult]
```

2 つの上流は同じリクエスト / レスポンス形式を使うため、アダプターは `core/decision.go` の 1 つのビルダーと 1 つのデコーダーを共有し、エンドポイントとヘッダーだけが異なります。`core/api_key/typesafe` は `Send` なしで `DecisionAgent` を実装しているため、`router.New` のプレフィックスではなく専用のファクトリーを持ちます。上流の失敗は `HTTPErrorLabel` でラベル付けされ、リクエストの検証はネットワーク呼び出しの前に `DecisionBody` で行われます。

## モジュール: モデル一覧とフィルター

```mermaid
graph LR
    Models[provider.Models] --> Markers[モデル ID マーカー<br/>llmrouter.MatchModelFilter]
    Models --> Catalog[ベンダーのカタログ]
    Models --> TextOnlyOnly[TextOnly のみ<br/>llmrouter.IsTextModel]
    Markers --> MarkerProviders[openai / gemini / xai / grok<br/>4 つのフラグすべて。ImageOnly は動画を除外]
    Catalog --> OpenRouterCat[openrouter<br/>/images/models, ?output_modalities=speech / transcription / decisions]
    Catalog --> CloudflareCat[cloudflare<br/>Workers AI のタスク名]
    TextOnlyOnly --> TextProviders[claude / copilot / deepseek / mistral / nvidia / ollama-cloud / codex]
    Models --> Infos[ModelInfos<br/>thinking / efforts / endpoints]
```

3 つの戦略が共存しています。`openai`、`gemini`、`xai`、`grok` は `MatchModelFilter` でモデル ID を分類し、4 つのフラグすべてに従います。`openrouter` は自前のカタログを読みます：`ImageOnly` は `/api/v1/images/models`（`/api/v1/images` が受け付けるカタログそのもの）から、`TTSOnly` / `STTOnly` / `DecisionOnly` は `/api/v1/models?output_modalities=speech` / `transcription` / `decisions` から取得します。`cloudflare` は Workers AI のタスク名（`Text Generation` / `Automatic Speech Recognition` / `Text-to-Speech`）で絞り込み、`ImageOnly` は無視します。その他のプロバイダーはすべて `TextOnly` にのみ従います。`typesafe.Models` はフィルターを受け取らず、判定モデルだけを列挙します。

## データフロー

```mermaid
sequenceDiagram
    participant Caller as 呼び出し側
    participant Router as router.New
    participant Agent as provider.Agent
    participant Core as core
    participant API as プロバイダーのエンドポイント

    Caller->>Router: Config{Name, APIKey/Token}
    Router-->>Caller: llmrouter.Agent
    Caller->>Agent: Send / SendStream
    Agent->>Core: ClampReasoning / SupportFast / SupportTemperature / ApplyTemperature
    Agent->>Agent: メッセージとツールを変換
    Agent->>API: HTTP リクエスト
    alt ストリーミング
        API-->>Agent: SSE フレーム
        Agent->>Core: StreamChat / StreamResponses
        Core-->>Caller: StreamEvent チャネル
    else 非ストリーミング
        API-->>Agent: JSON
        Agent->>Core: Usage.UnmarshalJSON
        Agent-->>Caller: Output + ステータスコード
    end
```

## ステートマシン

OAuth トークンのライフサイクル：

```mermaid
stateDiagram-v2
    [*] --> LoggedOut
    LoggedOut --> LoggedIn: LoginWithCallback
    LoggedIn --> Valid: EnsureFresh（期限切れでない）
    LoggedIn --> Refreshing: 期限まで 60 秒未満
    Refreshing --> Valid: リフレッシュ成功
    Refreshing --> LoggedOut: リフレッシュ失敗
    Valid --> LoggedIn: 次のリクエスト
    LoggedIn --> LoggedOut: ClearToken
```

ストリームイベントのライフサイクル：

```mermaid
stateDiagram-v2
    [*] --> Connecting
    Connecting --> Streaming: Content-Type が text/event-stream
    Connecting --> Failed: 非 SSE または上流エラー
    Streaming --> Streaming: text / reasoning / tool_call / usage
    Streaming --> Completed: done
    Streaming --> Failed: error フレーム
    Streaming --> Failed: アイドル / 繰り返しによるタイムアウト、または不正フレーム 3 回
    Completed --> [*]
    Failed --> [*]
```

***

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
