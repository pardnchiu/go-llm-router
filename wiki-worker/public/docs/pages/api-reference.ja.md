# インターフェースとルーター

Agent インターフェース、`router` ファクトリー、各プロバイダーパッケージがエクスポートするものをまとめています。型は `github.com/pardnchiu/go-llm-router/core`（パッケージ名 `llmrouter`）にあり、ファクトリーは `core/router` にあります。

## インターフェース

```go
type Agent interface {
	Name() string
	Send(ctx context.Context, messages []Message, toolDefs []Tool, reasoning Reasoning, mode Mode) (*Output, int, error)
}

type StreamAgent interface {
	SendStream(ctx context.Context, messages []Message, toolDefs []Tool, reasoning Reasoning, mode Mode) (<-chan StreamEvent, error)
}

type ReasoningAgent interface {
	ReasoningLimits() (min, max Reasoning)
}

type ImageAgent interface {
	GenerateImage(ctx context.Context, prompt string, opts ImageOptions) (*ImageResult, error)
}

type STTAgent interface {
	Transcribe(ctx context.Context, audio []byte, opts STTOptions) (*STTResult, error)
}

type TTSAgent interface {
	Speak(ctx context.Context, text string, opts TTSOptions) (*TTSResult, error)
}

type DecisionAgent interface {
	Decide(ctx context.Context, state any, questions map[string]DecisionQuestion) (*DecisionResult, error)
}
```

## router

| シンボル | シグネチャ | 説明 |
|---|---|---|
| `router.Config` | `struct{ Name, APIKey string; Token any; BaseURL, AccountID, GatewayID string; EnableBinary bool; StateDir string }` | `Name` は `provider@model`。`EnableBinary` / `StateDir` は `claude-code@` と `agy@` にのみ適用されます |
| `router.New` | `func(config Config) (llmrouter.Agent, error)` | プレフィックスに対応する Agent を構築します。`@` を含む未知のプレフィックスは `compat[<prefix>]@<model>` になります |
| `router.NewDecision` | `func(config Config) (llmrouter.DecisionAgent, error)` | `Name` と `APIKey` から `typesafe@` または `openrouter@` の判定 Agent を構築します。それ以外のプレフィックスは `[Invalid] router.NewDecision: ...` を返します |

## プロバイダー名

`core` はプロバイダーのプレフィックスごとに、末尾の `@` を除いた定数を 1 つずつ宣言しています。名前は `llmrouter.PROVIDER_GEMINI + "@" + model` のように組み立てます。`Providers()` は `compat` を除くすべてのチャット用プレフィックスを、CLI（`claude-code`、`agy`）→ OAuth（`codex`、`grok`、`copilot`）→ API キー（`claude`、`openai`、`gemini`、`xai`、`openrouter`、`deepseek`、`mistral`、`nvidia`、`ollama-cloud`、`cloudflare`）の順にグループ化して返すため、`typesafe` は含まれません。

| 定数 | 値 |
|---|---|
| `PROVIDER_CLAUDE_CODE` | `claude-code` |
| `PROVIDER_AGY` | `agy` |
| `PROVIDER_CODEX` | `codex` |
| `PROVIDER_GROK` | `grok`（xAI の OAuth サブスクリプション） |
| `PROVIDER_COPILOT` | `copilot` |
| `PROVIDER_CLAUDE` | `claude` |
| `PROVIDER_OPENAI` | `openai` |
| `PROVIDER_GEMINI` | `gemini` |
| `PROVIDER_XAI` | `xai`（xAI の API キー） |
| `PROVIDER_OPENROUTER` | `openrouter` |
| `PROVIDER_DEEPSEEK` | `deepseek` |
| `PROVIDER_MISTRAL` | `mistral` |
| `PROVIDER_NVIDIA` | `nvidia` |
| `PROVIDER_OLLAMA_CLOUD` | `ollama-cloud` |
| `PROVIDER_CLOUDFLARE` | `cloudflare` |
| `PROVIDER_COMPAT` | `compat` |
| `PROVIDER_TYPESAFE` | `typesafe`（判定専用。`router.NewDecision` 経由） |

## プロバイダーパッケージ

すべてのプロバイダーパッケージは `New(llmrouter.Config) (*Agent, error)`、`(*Agent).Name()`、`Models(ctx, llmrouter.Config, llmrouter.ModelFilter) ([]string, error)` を公開しています。`core/api_key/compat` には `Models` がなく、`claudecode.Models`、`agy.Models`、`typesafe.Models` はフィルターなしの `(ctx, llmrouter.Config)` を受け取ります。`core/api_key/typesafe` は判定専用で、その `Agent` は `Name` と `Decide` を持ちますが `Send` はありません。`core/grok` は 2 つのプレフィックスを担当します。`grok.New` に `Token`（`*llmrouter.GrokToken`）を渡すと `grok@<model>` を名乗り、そうでなければ `APIKey` が必須で `xai@<model>` を名乗ります。どちらも同じ xAI API を呼び出し、違いは `Authorization` ヘッダーだけです。

| パッケージ | プレフィックス | 追加のエクスポート |
|---|---|---|
| `core/oauth/binary/claudecode` | `claude-code@` | `Usage`、`CheckBinary`、`Is` |
| `core/oauth/binary/agy` | `agy@` | `Usage`、`CheckBinary`、`Is`。`agy -p /usage` テーブルの `QUOTA_*` ラベル |
| `core/oauth/codex` | `codex@` | `Usage` |
| `core/grok` | `grok@`（`Token`）/ `xai@`（`APIKey`） | `Usage`、`SupportsXSearch` |
| `core/oauth/copilot` | `copilot@` | `Usage`、`ModelInfos` |
| `core/api_key/claude` | `claude@` | Messages API のワイヤー型 `Output`、`Content` |
| `core/api_key/openai` | `openai@` | `ImageInput`、`ReadImageStream`、`ImageInstructions` |
| `core/api_key/gemini` | `gemini@` | `ModelInfos`。`:generateContent` のワイヤー型 `Content`、`Part`、`InlineData`、`FunctionCall`、`FunctionResponse`、`Output` |
| `core/api_key/openrouter` | `openrouter@` | `Usage`。`(*Agent).Decide` |
| `core/api_key/deepseek` | `deepseek@` | `Usage` |
| `core/api_key/mistral` | `mistral@` | `ModelInfos` |
| `core/api_key/nvidia` | `nvidia@` | — |
| `core/api_key/ollamacloud` | `ollama-cloud@` | — |
| `core/api_key/cloudflare` | `cloudflare@` | — |
| `core/api_key/compat` | `compat@` / `compat[name]@` | — |
| `core/api_key/typesafe` | `typesafe@`（`router.NewDecision` 経由） | `(*Agent).Decide` |

`core/oauth/binary/agy` は、CLI を操作するために使う定数もエクスポートしています。

| 定数 | 値 | 意味 |
|---|---|---|
| `AGENT_PLAIN` / `AGENT_TOOL` | `go-llm-router-plain` / `go-llm-router-tool` | 一時ワークスペースに書き出され `--agent` に渡されるカスタム Agent 名（ツール定義なし / あり） |
| `IDLE_TIMEOUT` / `REAP_INTERVAL` | `15 * time.Minute` / `time.Minute` | アイドル状態のセッションごとのプロセスは `IDLE_TIMEOUT` 後に回収され、回収処理は `REAP_INTERVAL` ごとに確認します |
| `STDERR_LIMIT` / `MAX_OUTPUT_LINE` | `8 << 10` / `64 << 20` | エラーメッセージ用に保持する CLI の stderr のバイト数 / 受け付ける stream-json の行の最大長 |
| `STATUS_SUCCESS` | `SUCCESS` | 成功したターンの `result.status`。それ以外のステータスは `[Upstream]` エラーになります |
| `STEP_STATE_DONE` / `EVENT_STEP_UPDATE` / `EVENT_RESULT` | `DONE` / `step_update` / `result` | stream-json のイベント名。使用量は状態が `DONE` の `step_update` イベントから合算され、`result` でターンが終了します |
| `QUOTA_GROUP_GEMINI` / `QUOTA_GROUP_OTHER` | `Gemini Models` / `Claude and GPT models` | `agy -p /usage` のクォータグループ。`Usage` は `gemini*` モデルに対して Gemini グループを選びます |
| `QUOTA_FIVE_HOUR` / `QUOTA_WEEK` | `Five Hour Limit Remaining` / `Weekly Limit Remaining` | `UsageRemaining.FiveHour` / `Week` に読み込まれる行 |

各 Go パッケージ名はパスの最後の要素（`claudecode`、`agy`、`codex`、`grok`、`copilot`、`ollamacloud`、`openrouter`、...）なので、いずれも import alias は不要です。

## 共有ワイヤーヘルパー

プレフィックスを持たず、複数のアダプターが import するパッケージです。

| パッケージ | 利用元 | エクスポート |
|---|---|---|
| `core/oauth/copilot/response`（パッケージ `response`、import alias `oauthcopilotresponse`） | `openai`、`codex`、`copilot`、`grok` / `xai` | `ConvertInput`、`ConvertTools`、`ConvertOutput`。Responses API のワイヤー型 `Output`、`ToolCall` |
| `core/oauth/binary/texttool` | `claude-code`、`agy` | CLI をラップするプロバイダー向けのテキスト版ツール呼び出しプロトコル：`ParseReply`、`ErrEmptyReply`、`SplitSystem`、`SpecOf`、`RenderTools`、`Fingerprint`、`Fingerprints`、`ToolNames`、`AnswerIndex`、`AnswerText`、`ContentText`、`Writer`、`WriteInitial`、`WriteMessages`、`BasePrompt`、`ProtocolPrompt`、`DEFAULT_TOOL` |

`core/grok` は常に `https://api.x.ai/v1/responses` にストリームを要求するため、非ストリーミングの `Send` は SSE のボディを読み取り、組み立てた 1 つの `Output` を返します。関数ツールが 1 つ以上あり、かつ `grok.SupportsXSearch(model)` が true になるモデル（`imagine` を除く `grok-*` モデル）の場合、リクエストに `{"type":"x_search"}` が追加されます。ボディの構築処理と SSE パーサーはパッケージ内部に閉じています。

## 関連ページ

- [Agent 契約](/ja/core-concepts)：各機能が別々のインターフェースになっている理由
