# go-llm-router - ドキュメント

最終更新：2026-12-25

> [README](./README.ja.md) に戻る

## 目次

- [前提条件](#前提条件)
- [インストール](#インストール)
- [設定](#設定)
- [使い方](#使い方)
- [API リファレンス](#api-リファレンス)

## 前提条件

- Go 1.25 以降
- `github.com/pardnchiu/go-pkg` v0.13.14（唯一の直接依存で、`go get` で取得されます）
- 少なくとも 1 つのプロバイダー認証情報：
  - API キー方式：Anthropic、OpenAI、Gemini、xAI、DeepSeek、Mistral、NVIDIA、Ollama Cloud、OpenRouter、Cloudflare Workers AI
  - OAuth 方式：GitHub Copilot のサブスクリプション、ChatGPT（Codex）アカウント、Grok アカウント
  - セルフホストまたはサードパーティの任意の OpenAI 互換エンドポイント（`compat`）
  - `claude` CLI をインストールしてログイン済みの Claude Code サブスクリプション（`claude-code`）
  - `agy` CLI をインストールしてログイン済みの Antigravity サブスクリプション（`agy`）
- macOS Keychain または Linux の `secret-tool`（OAuth プロバイダーのみ。トークンは `go-pkg/filesystem/keychain` を通じて保存されます）

## インストール

### モジュール依存として

```bash
go get github.com/pardnchiu/go-llm-router
```

### ソースから

```bash
git clone https://github.com/pardnchiu/go-llm-router.git
cd go-llm-router
go build ./...
```

### v0.10.x からのアップグレード

v1.0.0 ではパッケージを認証方式ごとに移動し、いくつかの識別子を改名しています。import と保存済みのプロバイダー名を更新してください：

- API キー方式のプロバイダー：`core/<name>` → `core/api_key/<name>`（`ollamaCloud` / `openRouter` ディレクトリは `ollamacloud` / `openrouter` になりました）
- `core/claudeCode` → `core/oauth/binary/claudecode`、`core/copilot` → `core/oauth/copilot`（`copilot/response` は package `response` になりました）、`core/openaiCodex` → `core/oauth/codex`（package `codex`）
- OAuth ログインフロー：`core/oauth/{codex,copilot,grok}` → `core/oauth/login/{codex,copilot,grok}`、パッケージ名は `codex` / `copilot` / `grok` に変更
- `core/grokOauth` と `core/xai` は `core/grok` に統合。プロバイダー名は `grok`（API キー）→ `xai`、`grok-oauth` → `grok` に変わり、`PROVIDER_GROK_OAUTH` は削除されました。旧来の `grok-oauth@` という名前は `compat` にフォールバックします
- `Config.EnableClaude` → `Config.EnableBinary`

## 設定

### ライブラリ本体

ライブラリは環境変数を一切読みません。呼び出し側はすべての認証情報を `router.Config` で渡します。OAuth プロバイダーのトークンはシステムの keychain に保存されます：

| プロバイダー | Keychain キー | 取得方法 |
|---|---|---|
| Copilot | `COPILOT_OAUTH_TOKEN` | `core/oauth/login/copilot.LoginWithCallback`（device flow） |
| Codex | `CODEX_OAUTH_TOKEN` | `core/oauth/login/codex.LoginWithCallback`（PKCE ブラウザー認可） |
| Grok | `GROK_OAUTH_TOKEN` | `core/oauth/login/grok.LoginWithCallback`（PKCE ブラウザー認可） |

3 つとも読み取り時に旧来のキー `agenvoy.<provider>.token` へフォールバックします。

`claude-code` と `agy` は独自の認証情報を保存しません。ローカルでログイン済みの `claude` / `agy` CLI を駆動し、`router.Config.EnableBinary` が `true` でない限り構築を拒否します（`New` は `[Denied] claudecode: New: EnableBinary is required` / `[Denied] agy: New: EnableBinary is required` を返します）。

`agy` は ACP（`agy acp`）ではなく CLI のヘッドレス stream-json モードで CLI を駆動し、`claude-code` と同じ構成を保つことで、2 つの CLI プロバイダーが 1 つの実装パターンを共有します。これらのプロバイダーは `Send` しか実装していないため、ACP がストリーミングする思考テキストには受け手がありません。

### アプリケーション識別子と User-Agent

起動時に `llmrouter.SetApp(name, url)` を 1 回呼ぶと、外部向け HTTP リクエストにアプリケーション情報を付与できます：

```go
llmrouter.SetApp("my-app", "https://example.com")
```

API キー方式のプロバイダー（`core/api_key/*`）と Grok API キークライアントは `llmrouter.WithUserAgent` で HTTP クライアントをラップし、`User-Agent` が未設定のときに `CurrentApp().Name`（デフォルトは `pardnchiu/go-llm-router`）を設定します。OpenRouter も `Send`、`Models`、`Usage` で `HTTP-Referer` と `X-Title` に `CurrentApp().URL` と `CurrentApp().Name` を使用します。空の名前は無視されます。

## 使い方

### 基本：Agent を解決してリクエストを送る

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/pardnchiu/go-llm-router/core"
	"github.com/pardnchiu/go-llm-router/core/router"
)

func main() {
	agent, err := router.New(router.Config{
		Name:   "claude@claude-opus-5",
		APIKey: os.Getenv("ANTHROPIC_API_KEY"),
	})
	if err != nil {
		log.Fatalf("router.New: %v", err)
	}

	out, code, err := agent.Send(context.Background(),
		[]llmrouter.Message{{Role: "user", Content: "Summarize Go generics in one sentence."}},
		nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
	if err != nil {
		log.Fatalf("Send: http %d: %v", code, err)
	}
	if len(out.Choices) == 0 {
		log.Fatal("no choices returned")
	}

	fmt.Println(out.Choices[0].Message.Content)
	fmt.Printf("input=%d output=%d cache_read=%d\n",
		out.Usage.Input, out.Usage.Output, out.Usage.CacheRead)
}
```

### ストリーミング

`SendStream` は型アサーションで取得するオプションのインターフェースです。ストリーミング非対応の Agent ではアサーションが失敗します。

```go
streamAgent, ok := agent.(llmrouter.StreamAgent)
if !ok {
	return fmt.Errorf("%s does not support streaming", agent.Name())
}

events, err := streamAgent.SendStream(ctx, messages, nil, llmrouter.ReasoningHigh, llmrouter.ModeDefault)
if err != nil {
	var streamErr *llmrouter.StreamError
	if errors.As(err, &streamErr) {
		return fmt.Errorf("%s: http %d: %s", streamErr.Provider, streamErr.Code, streamErr.Body)
	}
	if errors.Is(err, llmrouter.ErrStreamUnsupported) {
		return fmt.Errorf("upstream returned a non-SSE response")
	}
	return err
}

for evt := range events {
	switch evt.Type {
	case llmrouter.StreamEventText:
		fmt.Print(evt.TextDelta)
	case llmrouter.StreamEventReasoning:
		fmt.Print(evt.ReasoningDelta)
	case llmrouter.StreamEventToolCall:
		fmt.Printf("\n[tool] %s %s\n", evt.ToolCall.Name, evt.ToolCall.Arguments)
	case llmrouter.StreamEventUsage:
		fmt.Printf("\n[usage] in=%d out=%d\n", evt.Usage.Input, evt.Usage.Output)
	case llmrouter.StreamEventError:
		return evt.Err
	case llmrouter.StreamEventDone:
		fmt.Printf("\n[done] %s\n", evt.FinishReason)
	}
}
```

すべての SSE レスポンスはストリーミング中に監視されます。3 回連続のプローブ（初回は 30 秒後、以降 10 秒ごと）でデータがない、またはテキスト・推論・ツール呼び出しのいずれのコンテンツも含まないデータしかない場合、あるいは直近 16 KiB の出力が退化した繰り返しに陥った場合、ストリームは `context.DeadlineExceeded` をラップした `[Timeout]` エラーで終了します。遅いコンシューマーを待っている時間はカウントされず、SSE の keep-alive コメントはストリームを維持します。単発のデコード不能フレームはスキップされ、3 回連続すると `[Upstream]` エラーでストリームが終了します。Gemini は数分間黙って推論することがあるため、初回プローブを `TimeoutWait`（10 分）に遅らせ、代わりに HTTP/2 ping で切断を検出します（フレームなしで 30 秒経過後に送信し、応答なしで 20 秒経過すると切断）。1 つのフレームが 64 MiB を超えると、ストリームは `[Limit]` エラーで終了します。ストリーム全体の長さに上限はありません。

### 推論レベルと fast モード

```go
reasoning, ok := llmrouter.ParseReasoning("xhigh") // none / low / medium / high / xhigh / max
if !ok {
	reasoning = llmrouter.ReasoningDefault          // medium
}

// モデルに対応範囲を問い合わせる。範囲外の要求は範囲内に収められる
if limited, ok := agent.(llmrouter.ReasoningAgent); ok {
	low, high := limited.ReasoningLimits()
	reasoning = llmrouter.ClampReasoning(reasoning, low, high, "claude", "claude-opus-5")
}

mode := llmrouter.ModeDefault
if llmrouter.SupportFast("claude", "claude-opus-5") {
	mode = llmrouter.ModeFast
}

out, _, err := agent.Send(ctx, messages, nil, reasoning, mode)
```

### temperature の上書き

```go
ctx = llmrouter.WithTemperature(ctx, llmrouter.TemperatureHigh) // None / Low / Medium / High

out, _, err := agent.Send(ctx, messages, nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

プロバイダーが `temperature` を送る場合、デフォルトは `TEMPERATURE_LOW`（0.3）です。`claude` は `-4-5` / `-4-1` で `none` のときだけ、`gemini` は thinking budget または推論なしのモデルでのみ送ります。`WithTemperature` はこの値を `TEMPERATURE_LOW` / `TEMPERATURE_MEDIUM` / `TEMPERATURE_HIGH`（0.3 / 0.7 / 0.9）で上書きし、`TemperatureNone` はフィールドを削除します。上書きはすでに `temperature` を含むリクエストにのみ作用するため、これを拒否するモデル（`SupportTemperature`）や temperature フィールドを持たないプロバイダー（`codex`、`xai` / `grok`、`claude-code`、`agy`）には影響しません。対象は `claude`、`compat`、`deepseek`、`gemini`（`generationConfig` 内）、`mistral`、`nvidia`、`ollama-cloud`、`openai`、`openrouter`、`copilot` の `Send` と `SendStream` です。

### CLI プロバイダーへのツールスキーマの事前読み込み

```go
ctx = llmrouter.WithPreloadTools(ctx, []string{"read_file", "run_command"})

out, _, err := agent.Send(ctx, messages, tools, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

`claude-code` と `agy` はツールをテキストで表現します：プロンプトにはすべてのツール名を列挙し、スキーマは `find_tools` のものだけを埋め込むため、残りはモデルが必要に応じて参照します。`WithPreloadTools` は指定したツールのスキーマも埋め込み、API や OAuth のプロバイダーと同様に最初から使えるようにします。リクエストのツールに含まれない名前は無視され、空のリストでは `ctx` は変わりません。

### ツール呼び出し

```go
params := json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`)

tools := []llmrouter.Tool{{
	Type: "function",
	Function: llmrouter.ToolFunction{
		Name:        "get_weather",
		Description: "Get the current weather for a city",
		Parameters:  params,
	},
}}

out, _, err := agent.Send(ctx, messages, tools, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
if err != nil {
	return err
}
for _, call := range out.Choices[0].Message.ToolCalls {
	fmt.Println(call.Function.Name, call.Function.Arguments)
}
```

ツールの結果は `Role: "tool"` と `ToolCallID` を付けて返します。Gemini の `ThoughtSignature` はそのまま返送しなければならず、そうしないと次のターンが拒否されます。`Arguments` または `Parameters` が不正な JSON の場合、Gemini は送信前に `[Invalid] gemini: tool call ... arguments` / `tool ... parameters` を返します。空の値はそのまま受け付けます。Claude も `Arguments` を同様に扱います。JSON オブジェクトでない場合、`Send` と `SendStream` は `[Invalid] claude: tool call ... arguments` を返すため、そのような呼び出しを含む履歴は修正するまで失敗します。

`xai` と `grok` はどちらも、リクエストがすでに関数ツールを宣言していて、モデルが `grok-*` のチャットモデル（`grok.SupportsXSearch`。`imagine` モデルは除外）である場合に、xAI のサーバー側 `x_search` ツールを追加します。ツールのないリクエストでは何も送りません。`x_search` は xAI 側で実行されます：Grok は同じリクエスト内で X の投稿、ユーザー、スレッドを検索し、その結果から回答します。検索ステップは `Output` から除かれ、xAI は検索ごとに別途課金します（1 つの質問で多数の検索が発生することがあります）。ツールを送らない以外に無効化する方法はありません。

### マルチモーダル入力

```go
messages := []llmrouter.Message{{
	Role: "user",
	Content: []llmrouter.ContentPart{
		{Type: "text", Text: "Describe this image."},
		{Type: "image_url", ImageURL: &llmrouter.ImageURL{
			URL: llmrouter.DataURI("image/png", base64.StdEncoding.EncodeToString(raw)),
		}},
	},
}}
```

### モデルの一覧取得

```go
ids, err := gemini.Models(ctx, llmrouter.Config{APIKey: key}, llmrouter.ModelFilter{TextOnly: true})
if err != nil {
	return err
}

// 画像モデルのみ。動画モデルが紛れ込むことはない
images, err := gemini.Models(ctx, llmrouter.Config{APIKey: key}, llmrouter.ModelFilter{ImageOnly: true})

// gemini / mistral / copilot は thinking、efforts、endpoints を含む ModelInfos も公開している
infos, err := gemini.ModelInfos(ctx, llmrouter.Config{APIKey: key}, llmrouter.ModelFilter{TextOnly: true})
```

### 画像生成

画像モデルは Agent のモデルそのもので、チャットモデルや TTS モデルと同じ方法で選びます。例外は `codex` で、そのバックエンドはチャットモデル自体から生成します。

```go
agent, err := router.New(router.Config{Name: "openai@gpt-image-2", APIKey: key})
if err != nil {
	return err
}

imageAgent, ok := agent.(llmrouter.ImageAgent)
if !ok {
	return fmt.Errorf("%s cannot generate images", agent.Name())
}

result, err := imageAgent.GenerateImage(ctx, "A lighthouse at dawn, watercolor", llmrouter.ImageOptions{
	AspectRatio: "16:9",
	Size:        "1k",
	Quality:     "high",
})
if err != nil {
	return err
}
os.WriteFile("out.png", mustDecode(result.B64), 0644)
```

### 音声認識と音声合成

```go
sttAgent, ok := agent.(llmrouter.STTAgent)
if !ok {
	return fmt.Errorf("%s cannot transcribe", agent.Name())
}
text, err := sttAgent.Transcribe(ctx, raw, llmrouter.STTOptions{MimeType: "audio/mp3", Language: "zh"})
if err != nil {
	return err
}

ttsAgent, ok := agent.(llmrouter.TTSAgent)
if !ok {
	return fmt.Errorf("%s cannot speak", agent.Name())
}
speech, err := ttsAgent.Speak(ctx, text.Text, llmrouter.TTSOptions{Voice: "alloy", Format: "mp3"})
if err != nil {
	return err
}
os.WriteFile("out."+strings.TrimPrefix(speech.MimeType, "audio/"), speech.Audio, 0644)
```

### 判定

`router.NewDecision` は `typesafe@` または `openrouter@` の判定 Agent を構築します。`openrouter` のチャット Agent も `llmrouter.DecisionAgent` を満たします。

```go
decider, err := router.NewDecision(router.Config{Name: "typesafe@jev-latest", APIKey: key})
if err != nil {
	return err
}
result, err := decider.Decide(ctx, ticket, map[string]llmrouter.DecisionQuestion{
	"team": {
		Type:         llmrouter.DecisionChoice,
		Instructions: "Which team should own this ticket?",
		Criteria:     map[string]string{"payments": "Checkout or billing", "frontend": "Rendering or layout"},
	},
	"urgency": {
		Type:         llmrouter.DecisionScore,
		Instructions: "How urgent is this ticket?",
		Criteria:     []string{"Can wait", "This week", "Blocking revenue"},
	},
	"is_bug": {Type: llmrouter.DecisionNoul, Instructions: "Is the customer reporting a defect?"},
})
if err != nil {
	return err
}
fmt.Println(result.Answers["team"].Choice, result.Answers["urgency"].Score, result.Answers["is_bug"].Noul)
```

1 つの `questions` マップを両方のプロバイダーで実行するには、すべての質問に `Instructions` を付け、noul の `Criteria` は `true` と `false` の両方を送るかまったく送らないかにし、スコアは 10 段階以内に収めてください。最初の 2 つは OpenRouter の必須要件で、3 つ目は TypeSafe の上限です。

### 残高とクォータの照会

```go
remaining, err := openrouter.Usage(ctx, llmrouter.Config{APIKey: key})
if err != nil {
	return err
}
if remaining.Balance != nil {
	fmt.Printf("credits left: %.2f\n", *remaining.Balance)
}
```

各プロバイダーは自身が報告するフィールドだけを埋めます。未設定のフィールドは `nil` のままです。

### セッション単位のプロンプトキャッシュ

```go
ctx = llmrouter.WithSessionID(ctx, conversationID)

out, _, err := agent.Send(ctx, messages, nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

ID は `SessionUUID` によって安定した UUID にハッシュ化されるため、生の会話 ID がプロセス外に出ることはありません。空の ID の場合 `ctx` は変更されません。

| プロバイダー | セッション UUID の送り先 |
|---|---|
| `openai` | `prompt_cache_key`（Chat Completions と Responses） |
| `codex` | `session_id` ヘッダー + `prompt_cache_key` |
| `xai` / `grok` | `prompt_cache_key` |
| `cloudflare` | `x-session-affinity` ヘッダー |
| `claude-code` | セッション、モデル、システムプロンプトごとに 1 つの `claude` CLI プロセスを再利用（生のセッション ID） |
| `agy` | セッション、モデル、システムプロンプトごとに 1 つの `agy` CLI プロセスを再利用（生のセッション ID）。`router.Config.StateDir` を設定すると、再起動後に `--conversation` で会話を再開 |

`llmrouter.WithCacheTTL(ctx, "1h")` は `claude-code` を 1 時間のプロンプトキャッシュに切り替え、セッションを `router.Config.StateDir` 配下に永続化するため、再起動後も再開できます。それ以外の値では 5 分のキャッシュのままです。状態ファイルは `<StateDir>/<session ID>/` に置かれます。ID が `/` や `\` を含む場合、または `.` や `..` の場合は、代わりに `SessionUUID` をフォルダー名に使うため、`StateDir` の外で書き込みや削除が行われることはありません。

### セルフホストおよびサードパーティの互換エンドポイント

```go
// 明示的な compat インスタンス
agent, err := router.New(router.Config{
	Name:    "compat[lmstudio]@qwen3-30b",
	BaseURL: "http://127.0.0.1:1234/v1",
	APIKey:  "not-needed",
})

// 未知のプレフィックスは compat にフォールバックし、Name() は "groq@llama-3.3-70b" を返す
agent, err = router.New(router.Config{
	Name:    "groq@llama-3.3-70b",
	BaseURL: "https://api.groq.com/openai/v1",
	APIKey:  os.Getenv("GROQ_API_KEY"),
})
```

`BaseURL` が空の場合は `http://localhost:11434/v1`（Ollama）がデフォルトになります。

## API リファレンス

### インターフェース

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

`Agent` は必須です。その他のインターフェースはすべて型アサーションで取得します。

import パスは `github.com/pardnchiu/go-llm-router/core` で、宣言されているパッケージ名は `llmrouter` のため、シンボルは `llmrouter.Agent` のように参照します。

### router

| シンボル | シグネチャ | 説明 |
|---|---|---|
| `router.Config` | `struct{ Name, APIKey string; Token any; BaseURL, AccountID, GatewayID string; EnableBinary bool; StateDir string }` | `Name` は `provider@model`。`Token` は OAuth プロバイダー用に `*llmrouter.CopilotToken` / `*llmrouter.CodexToken` / `*llmrouter.GrokToken` を保持。`EnableBinary` と `StateDir` は `claude-code` と `agy` にのみ適用 |
| `router.New` | `func(config Config) (llmrouter.Agent, error)` | プレフィックスに対応する Agent を構築。`@` を含む未知のプレフィックスは `compat[<prefix>]@<model>` になる |
| `router.NewDecision` | `func(config Config) (llmrouter.DecisionAgent, error)` | `typesafe@` または `openrouter@` の判定 Agent を構築。それ以外のプレフィックスは `[Invalid] router.NewDecision: ...` を返す |

### プロバイダープレフィックス

| プレフィックス | パッケージ | 認証情報 | ストリーミング | 追加機能 |
|---|---|---|---|---|
| `claude@` | `core/api_key/claude` | `APIKey` | ✓ | — |
| `openai@` | `core/api_key/openai` | `APIKey` | ✓ | 画像、STT、TTS |
| `gemini@` | `core/api_key/gemini` | `APIKey` | ✓ | 画像、STT、TTS、`ModelInfos`、`cachedContents` プレフィックスキャッシュ |
| `xai@` | `core/grok` | `APIKey` | ✓ | 画像 |
| `deepseek@` | `core/api_key/deepseek` | `APIKey` | ✓ | `Usage` |
| `mistral@` | `core/api_key/mistral` | `APIKey` | ✓ | `ModelInfos` |
| `nvidia@` | `core/api_key/nvidia` | `APIKey` | ✓ | — |
| `ollama-cloud@` | `core/api_key/ollamacloud` | `APIKey` | ✓ | — |
| `openrouter@` | `core/api_key/openrouter` | `APIKey` | ✓ | 画像、STT、TTS、判定、`Usage` |
| `cloudflare@` | `core/api_key/cloudflare` | `APIKey` + `AccountID` + `GatewayID` | ✓ | — |
| `compat@` / `compat[name]@` | `core/api_key/compat` | `APIKey` + `BaseURL` | ✓ | — |
| `copilot@` | `core/oauth/copilot` | `*llmrouter.CopilotToken` | ✓ | `Usage`、`ModelInfos` |
| `codex@` | `core/oauth/codex` | `*llmrouter.CodexToken` | ✓ | 画像、`Usage` |
| `grok@` | `core/grok` | `*llmrouter.GrokToken` | ✓ | 画像、`Usage` |
| `claude-code@` | `core/oauth/binary/claudecode` | ローカルの `claude` CLI + `EnableBinary` | — | `Usage` |
| `agy@` | `core/oauth/binary/agy` | ローカルの `agy` CLI + `EnableBinary` | — | `Usage` |
| `typesafe@` | `core/api_key/typesafe` | `APIKey` | — | 判定専用。`router.NewDecision` で構築 |

すべてのプロバイダーパッケージは `New(llmrouter.Config) (*Agent, error)` を公開しています。`grok.New` は `Token` が `*llmrouter.GrokToken` を保持していれば `grok@<model>` を、そうでなければ `APIKey` から `xai@<model>` を構築し、どちらもない場合は `[Invalid] grok: New: APIKey or Token is required` を返します。`compat` 以外はすべて `Models(ctx, llmrouter.Config, llmrouter.ModelFilter) ([]string, error)` を公開しています。`claude-code` はフィルターを受け取らず（`Models(ctx, llmrouter.Config)`）、CLI が解決するモデルを返します。`agy` もフィルターを受け取らず、`agy models` のベースモデル名を返し、推論レベルをそのモデルが公開している最も近い effort（`--effort`）に対応付けます。`typesafe.Models(ctx, llmrouter.Config)` もフィルターを受け取りません。

プレフィックス文字列は `llmrouter.PROVIDER_*` 定数としてエクスポートされており、`llmrouter.Providers()` は組み込みのチャットプレフィックスをすべて、CLI（`claude-code`、`agy`）、OAuth（`codex`、`grok`、`copilot`）、API キー（`claude`、`openai`、`gemini`、`xai`、`openrouter`、`deepseek`、`mistral`、`nvidia`、`ollama-cloud`、`cloudflare`）の順にグループ化して列挙します。`compat` と `typesafe` は含まれません。

### 推論レベル

| 定数 | 文字列 | エイリアス |
|---|---|---|
| `ReasoningNone` | `none` | — |
| `ReasoningLow` | `low` | `minimal` |
| `ReasoningMedium` | `medium`（`ReasoningDefault`） | — |
| `ReasoningHigh` | `high` | — |
| `ReasoningXHigh` | `xhigh` | `extra` |
| `ReasoningMax` | `max` | `ultra` |

| 関数 | シグネチャ | 説明 |
|---|---|---|
| `ParseReasoning` | `func(s string) (Reasoning, bool)` | 解析できない場合は `ReasoningDefault, false` を返す |
| `ClampReasoning` | `func(r, lo, hi Reasoning, provider, model string) Reasoning` | 範囲内に収めるたびにデバッグログを出力 |
| `OpenAIEffortRange` | `func(model string) (low, high Reasoning)` | OpenAI のモデル世代ごとの effort 範囲 |

`claude` はモデル ID によって範囲が決まります：`-4-5` / `-4-1` は `high` までの thinking budget を使い、`none` は thinking なし・`temperature` 0.3（`TEMPERATURE_LOW`） として送ります。`opus-5` は `low` から始まるため、`none` は `low` に収められます。`sonnet-5` は `none` を `thinking: {"type": "between_tools"}` として送ります。`fable` / `mythos` は `thinking` を省略します。その他の ID はすべて `thinking: {"type": "disabled"}` を送ります。

`gemini` はモデル ID によって範囲が決まります：`gemini-3` / `gemini-4` / `-latest` は `low` から `high` までの `thinkingLevel` を使い、`gemini-2.5-*` は `none` から `high` までの thinking budget を使います。`deepseek` は `none` から `max` までをカバーし、レベルを `reasoning_effort` として送ります。

### モード

| シンボル | シグネチャ | 説明 |
|---|---|---|
| `ModeDefault` / `ModeFast` | `Mode` | `fast` は各ベンダーの優先 tier に対応 |
| `ParseMode` | `func(s string) (Mode, bool)` | `default` / `fast` を受け付ける |
| `SupportFast` | `func(providerName, model string) bool` | モデル世代が fast tier を提供するかを判定 |
| `WarnFastDowngrade` | `func(providerName, model, tier string)` | 実際に提供された tier が `fast` でも `priority` でもない場合に警告 |

### モデルフィルター

| シンボル | シグネチャ | 説明 |
|---|---|---|
| `ModelFilter` | `struct{ TextOnly, STTOnly, TTSOnly, ImageOnly, DecisionOnly bool }` | 複数のフラグは積集合になる。`DecisionOnly` に従うのは `openrouter` のみ |
| `IsTextModel` / `IsSTTModel` / `IsTTSModel` / `IsImageModel` | `func(id string) bool` | マーカーによる分類。`IsImageModel` は動画モデルを除外 |
| `MatchModelFilter` | `func(id string, filter ModelFilter) bool` | `openai`、`gemini`、`xai`、`grok` の一覧取得で使用。`DecisionOnly` は無視 |
| `ModelInfo` | `struct{ ID string; Thinking bool; Efforts, Endpoints []string }` | `ModelInfos` が返す要素の型 |

フラグの対応はプロバイダーごとに異なり、非対応のフラグは拒否されずに無視されます：

| プロバイダー | `TextOnly` | `STTOnly` | `TTSOnly` | `ImageOnly` | ソース |
|---|---|---|---|---|---|
| `openai`, `gemini`, `xai`, `grok` | ✓ | ✓ | ✓ | ✓ | モデル ID マーカー |
| `openrouter` | ✓ | ✓ | ✓ | ✓ | `/api/v1/images/models`、`/api/v1/models?output_modalities=speech` / `transcription` / `decisions`（`DecisionOnly`） |
| `cloudflare` | ✓ | ✓ | ✓ | — | Workers AI のタスク名 |
| `claude`, `copilot`, `deepseek`, `mistral`, `nvidia`, `ollama-cloud`, `codex` | ✓ | — | — | — | モデル ID マーカー |

### メッセージと出力

| 型 | 説明 |
|---|---|
| `Message` | `Role` / `Content`（`string` または `[]ContentPart`）/ `ReasoningContent` / `ToolCalls` / `ToolCallID` |
| `ContentPart`, `ImageURL` | `text` と `image_url` のパート。`image_url` は data URI を受け付ける |
| `Tool`, `ToolFunction` | `Parameters` を `json.RawMessage` とする OpenAI 形式のツール定義 |
| `ToolCall` | Gemini の `ThoughtSignature` を保持 |
| `Output`, `OutputChoices` | `Choices` / `Usage` / `ServiceTier` / `Error` |
| `Usage` | `Input` / `Output` / `CacheCreate` / `CacheRead`。各ベンダーのフィールド名を吸収するカスタム `UnmarshalJSON` を持つ |

`Usage.UnmarshalJSON` は `prompt_tokens` を `input_tokens` に、`completion_tokens` を `output_tokens` に加算し、その後 `prompt_tokens_details.cached_tokens` を `Input` から差し引いて `CacheRead` にまとめるため、キャッシュヒットが二重に課金されることはありません。Gemini は `thoughtsTokenCount` を `Output` に含めます。

### ストリーミング

| シンボル | 説明 |
|---|---|
| `StreamEvent` | `Type` は `text` / `reasoning` / `tool_call` / `usage` / `done` / `error` |
| `ToolCallDelta` | `Index` と `ThoughtSignature` を持つ、ストリーミングされるツール呼び出しの増分 |
| `StreamError` | `Provider` / `Code` / `Body` を保持。`errors.As` で上流のステータスを取り出せる |
| `ErrStreamUnsupported` | 上流が非 SSE のコンテンツで応答したときに `StreamError.Err` にラップされる |
| `OpenStream` | `func(ctx, client, url, headers, body, label) (*http.Response, error)` |
| `StreamChat` / `StreamResponses` | Chat Completions と Responses API の SSE を解析してイベントチャネルにする |
| `ScanSSE` | `func(reader *bufio.Reader, handle func(event, data string) bool) error`。1 つのフレームが `StreamBodyLimit` を超えると `[Limit]` を返す |
| `WatchIdle` | `func(body io.ReadCloser, label string) io.ReadCloser`。SSE ボディをアイドルおよび繰り返しのウォッチドッグでラップ（`OpenStream` が適用） |
| `SetIdleWindow` | `func(body io.Reader, probe time.Duration)`。監視対象ボディの初回プローブまでの遅延を置き換える。Gemini は `TimeoutWait` を設定 |
| `TouchIdle` | `func(body io.Reader, deltas ...string)`。パーサーがフレームをコンテンツとしてマークし、そのテキストを繰り返し検出に渡す |
| `DecodeFrame` | `func(body io.Reader, label, data string, v any) (bool, error)`。デコード不能なフレームをスキップし、3 回連続（監視されていないボディでは初回）でエラー |
| `StreamProbeInterval` / `StreamRecheckInterval` / `StreamMaxProbeFailures` | 30 秒 / 10 秒 / 3 |
| `StreamRepeatWindow` / `StreamRepeatMaxPeriod` / `StreamRepeatMaxBytes` / `StreamRepeatCheckBytes` | 16 KiB のウィンドウ、最長 4 KiB の繰り返し区間、4 種類の異なるバイト、512 バイトごとにチェック |
| `StreamBodyLimit` / `ErrorBodyLimit` / `ErrorFrameLimit` / `JSONBodyLimit` | 読み取り上限 64 MiB / 8 KiB / 512 B / 64 KiB。`StreamBodyLimit` は単一の SSE フレーム（ストリーム全体ではない）と OpenAI の音声ダウンロードを制限する |

### 画像

```go
type ImageOptions struct {
	AspectRatio string // "1:1" "16:9" "4:3"
	Size        string // "1k" "2k" "4k"
	Quality     string // "low" "medium" "high"
	RefImageB64 string
	RefMime     string
}

type ImageResult struct {
	B64      string
	MimeType string
	Revised  string
}
```

| プロバイダー | 画像モデル | エンドポイント | 結果 |
|---|---|---|---|
| `openai` | Agent のモデル。例：`openai@gpt-image-2` | `/v1/images/generations`、参照画像ありは `/v1/images/edits` | PNG（`output_format`）、`Revised` あり |
| `codex` | バックエンドのデフォルト | ChatGPT Codex Responses、`image_generation` ツール | PNG、`Revised` あり |
| `gemini` | Agent のモデル。例：`gemini@gemini-3.1-flash-image` | `:generateContent` | JPEG |
| `xai` / `grok` | Agent のモデル。例：`xai@grok-imagine-image-2.0` | `/v1/images/generations` と `/v1/images/edits` | JPEG |
| `openrouter` | Agent のモデル。例：`openrouter@google/gemini-2.5-flash-image` | `/api/v1/images` | レスポンスの `media_type` |

| オプション | `openai` | `codex` | `gemini` | `xai` / `grok` | `openrouter` |
|---|---|---|---|---|---|
| `AspectRatio` + `Size` | `WIDTHxHEIGHT` 形式の `size` | エンドポイントが無視 | `imageConfig.aspectRatio` / `.imageSize` | `aspect_ratio` / `resolution`、`4k` は `2k` に制限 | `aspect_ratio` / `resolution` |
| `Quality` | `quality` | エンドポイントが無視 | 対応するものなし | `quality` | `quality` |
| `RefImageB64` | `/v1/images/edits` の `image` ファイルフィールド | `input_image` パート | `inline_data` パート | `/v1/images/edits` の `image.url` | `input_references` の data URL |

`ImagePixelSize` は `Size` を**短辺**に適用します：`16:9` + `1k` は `1824x1024` になります。代わりに長辺をスケーリングすると、エンドポイントの最小ピクセル数を下回って拒否されます。ChatGPT Codex のバックエンドは常に `quality: low` の `1254x1254` で応答するため、`codex` はどちらのオプションも転送しません。

### 音声

```go
type STTOptions struct{ Prompt, Language, MimeType string }
type TTSOptions struct{ Voice, Format string } // wav（デフォルト）/ mp3 / opus / aac / flac / pcm
```

| プロバイダー | STT | TTS | 備考 |
|---|---|---|---|
| `openai` | `/v1/audio/transcriptions` | `/v1/audio/speech` | モデルは Agent のモデル。デフォルトの音声は `alloy`。音声が 64 MiB を超えると `[Limit]` を返す |
| `openrouter` | multipart の `/api/v1/audio/transcriptions` | `/api/v1/audio/speech` | `Voice` が空の場合は OpenRouter カタログにおけるそのモデルの `supported_voices` の先頭エントリに解決。リスト外の音声は有効なリストを示してローカルで失敗。`mp3` のみそのまま通し、その他の `Format` は `pcm` を要求して `WrapPCM16` で WAV にして返す。音声が 256 MiB を超えると `[Limit]` を返すため、長文は `mp3` を使うか分割する |
| `gemini` | `:generateContent` による逐語トランスクリプト | `:generateContent` の `AUDIO` モダリティ | デフォルトの音声は `Kore`。PCM は `WrapPCM16` で WAV にラップ |

| 関数 | シグネチャ | 説明 |
|---|---|---|
| `PCMRate` | `func(mime string) int` | `audio/L16;rate=24000` からレートを読み取り、なければ `24000` |
| `WrapPCM16` | `func(pcm []byte, rate int) ([]byte, error)` | 44 バイトの WAV ヘッダーを先頭に付加。レートが 0 以下または大きすぎる場合は `[Invalid]`、PCM が WAV のサイズフィールドを超える場合は `[Limit]` を返す |
| `DataURI` | `func(mime, b64 string) string` | mime が空の場合は `image/png` をデフォルトにする |

### 判定

```go
type DecisionAgent interface {
	Decide(ctx context.Context, state any, questions map[string]DecisionQuestion) (*DecisionResult, error)
}

type DecisionQuestion struct {
	Type         DecisionType // DecisionNoul / DecisionChoice / DecisionScore
	Instructions any
	Criteria     any
}

type DecisionAnswer struct {
	Type          DecisionType
	Noul          float64
	Choice        string
	Score         float64
	Confidence    *float64
	Probabilities map[string]float64
	Legend        map[string]any
}

type DecisionResult struct {
	Model   string
	Answers map[string]DecisionAnswer
	Usage   Usage
}
```

| `Type` | `Criteria` | 回答 |
|---|---|---|
| `DecisionNoul` | 任意の `{"true": ..., "false": ...}` | 0–1 の `Noul` |
| `DecisionChoice` | 選択肢 → 説明の必須マップ | `Choice`、`Confidence`、選択肢ごとの `Probabilities` |
| `DecisionScore` | 段階を順に並べた必須スライス | `Score`（確率で重み付けしたインデックス）、`Confidence`、`Legend`、段階ごとの `Probabilities` |

| プロバイダー | パッケージ | エンドポイント | `Models` |
|---|---|---|---|
| `typesafe@` | `core/api_key/typesafe` | `POST https://api.typesafe.ai/v1/systemone` | `typesafe.Models(ctx, llmrouter.Config)`、フィルターなし |
| `openrouter@` | `core/api_key/openrouter` | `POST https://openrouter.ai/api/alpha/decisions` | `ModelFilter{DecisionOnly: true}` を指定した `openrouter.Models` |

| シンボル | シグネチャ | 説明 |
|---|---|---|
| `DecisionBody` | `func(model string, state any, questions map[string]DecisionQuestion) (map[string]any, error)` | 共有のリクエストビルダー。モデルが空、`state` が nil、`questions` が空、または未知の `Type` の場合、ネットワーク呼び出しの前に `[Invalid] decision...` を返す |
| `DecisionResponse` / `(DecisionResponse).Result` | `struct` / `func(label string) (*DecisionResult, error)` | 共有のワイヤーデコーダー。`answers` が空の場合は `[Upstream] <label>: response has no answers` を返す |
| `typesafe.New` | `func(config llmrouter.Config) (*Agent, error)` | `Name` と `Decide` を持つ判定専用 Agent。`APIKey` が空の場合は `[Denied]` を返す |

`Usage.CacheRead` は OpenRouter の `input_tokens_details.cached_tokens` から埋められます。TypeSafe はキャッシュトークンを報告しません。

### OAuth

`core/oauth/login/copilot`、`core/oauth/login/codex`、`core/oauth/login/grok`（パッケージ `copilot` / `codex` / `grok`。プロバイダーパッケージとの衝突を避けるため `oauthlogincopilot` / `oauthlogincodex` / `oauthlogingrok` として import）は同じ形を公開しています：

| 関数 | シグネチャ | 説明 |
|---|---|---|
| `Load` | `func() (*llmrouter.XxxToken, error)` | keychain からトークンを読み取ってデコード |
| `HasToken` | `func() bool` | ログイン済みかどうかを返す |
| `ClearToken` | `func() error` | 旧来のキーも含めてトークンを削除 |
| `LoginWithCallback` | `func(ctx, onCode/onURL) (*llmrouter.XxxToken, error)` | Copilot は device flow（`*DeviceCode` を渡す）、Codex と Grok は PKCE 認可 URL。Codex と Grok のコールバックは `state` が一致しないリクエストを無視する |
| `Login` | `func(ctx, onURL, onCode) (*llmrouter.CodexToken, error)` | Codex のみ：ブラウザーコールバックと device code のログインを同時に実行し、最初に得られたトークンを返す |
| `LoginWithDeviceCode` | `func(ctx, onCode func(*DeviceCode)) (*llmrouter.CodexToken, error)` | Codex のみ：ローカルブラウザーなしの device code ログイン。最大 `TimeoutWait` までポーリング |
| `Submit` | `func(input string) error` | Grok のみ：貼り付けた認可コードまたはコールバック URL 全体で、保留中の `LoginWithCallback` を完了する |
| `EnsureFresh` / `EnsureFreshSession` | `func(ctx, token[, refresh]) (...)` | 期限切れの `ExpirySafety`（60 秒）前にリフレッシュ。Copilot はさらに短期間有効なセッショントークンへ交換。Codex と Grok は、ログイン時もリフレッシュ時も、HTTP 200 以外またはアクセストークンのないトークン応答を拒否してエラーを返す |

### 使用量の照会

```go
type UsageRemaining struct {
	FiveHour *float64 // 5 時間ウィンドウの残り割合
	Week     *float64 // 週間ウィンドウの残り割合
	Balance  *float64 // アカウント残高または残りクレジット
	Total    *float64 // 全体クォータの残り割合
}
```

すべてのパッケージが `Usage(ctx context.Context, config llmrouter.Config) (llmrouter.UsageRemaining, error)` を公開しています：

| パッケージ | 認証情報 | 設定されるフィールド |
|---|---|---|
| `core/api_key/openrouter` | `APIKey` | `Balance`（`total_credits - total_usage`） |
| `core/api_key/deepseek` | `APIKey` | `Balance` |
| `core/oauth/copilot` | `Token` | `Total`（chat または premium interactions） |
| `core/oauth/codex` | `APIKey`、任意で `AccountID` | `FiveHour`、`Week` |
| `core/grok` | `APIKey`（OAuth アクセストークンのみ） | `Total`（クレジット） |
| `core/oauth/binary/claudecode` | なし（`claude -p /usage` を実行） | `FiveHour`、`Week` |
| `core/oauth/binary/agy` | `Model`（`agy -p /usage` を実行。`gemini*` モデルは `Gemini Models` クォータグループ、それ以外は `Claude and GPT models` を読む） | `FiveHour`、`Week` |

### その他

| シンボル | シグネチャ | 説明 |
|---|---|---|
| `NewHTTPClient` | `func() *http.Client` | `TimeoutHTTPLong`（15 分）のタイムアウト |
| `NewStreamHTTPClient` | `func() *http.Client` | `TimeoutHTTPShort`（15 秒）のレスポンスヘッダータイムアウトを追加。`codex`、`xai` / `grok`、Codex / Grok の OAuth リクエストで使用 |
| `App` / `SetApp` / `CurrentApp` | `struct{Name, URL}` / `func(name, url string)` / `func() App` | `User-Agent` と OpenRouter の `HTTP-Referer` / `X-Title` ヘッダーに使うプロセス全体の原子的アプリ識別子。デフォルトは `DEFAULT_APP_NAME`（`pardnchiu/go-llm-router`）と `DEFAULT_APP_URL` |
| `WithUserAgent` | `func(client *http.Client) *http.Client` | `User-Agent` が未設定のとき `CurrentApp().Name` を設定する transport でクライアントを複製。API キー方式のプロバイダーと Grok API キークライアントで使用 |
| `TimeoutHTTPShort` / `TimeoutHTTPLong` / `TimeoutWait` | `time.Duration` | 15 秒：一覧取得・使用量・ヘッダーのタイムアウト / 15 分：リクエストのタイムアウト / 10 分：device code の待機と Gemini のアイドルウィンドウ |
| `IntervalBackoff` / `ExpiryToken` / `ExpirySafety` | `time.Duration` | 5 秒：device code のポーリング間隔 / 1 時間：トークンのデフォルト有効期間と Gemini のキャッシュ TTL / 60 秒：リフレッシュの余裕 |
| `SupportTemperature` | `func(providerName, model string) bool` | Claude、`gpt-5` 系、`deepseek-reasoner`、Gemini のプレビュー版は `temperature` を拒否 |
| `ResponsesAPI` | `func(providerName, model string) bool` | OpenAI と Copilot で Chat Completions ではなく Responses を選ぶかを判定 |
| `Temperature` / `WithTemperature` / `ApplyTemperature` | `int` / `func(ctx, t Temperature) context.Context` / `func(ctx, body map[string]any)` | `TemperatureNone` / `Low` / `Medium` / `High`。プロバイダーはすでに `temperature` を含むリクエストボディに `ApplyTemperature` を適用 |
| `TEMPERATURE_LOW` / `TEMPERATURE_MEDIUM` / `TEMPERATURE_HIGH` | `const` | 0.3（デフォルト）/ 0.7 / 0.9 |
| `WithPreloadTools` / `PreloadTools` | `func(ctx, names []string) context.Context` / `func(ctx) []string` | `claude-code` と `agy` が最初からスキーマを埋め込むツール名。空のリストでは `ctx` は変わらない |
| `StripReasoning` | `func(messages []Message) []Message` | `ReasoningContent` を空にしたコピーを返す。OpenAI 互換プロバイダーと `copilot` が送信前に適用 |
| `WithSessionID` | `func(ctx context.Context, id string) context.Context` | プロンプトキャッシュ用のセッション ID を付与。空の ID は無視 |
| `SessionID` / `SessionUUID` | `func(ctx context.Context) string` | 生の ID、またはその SHA-256 から導出した UUID。未設定なら空 |
| `WithCacheTTL` / `CacheTTL` | `func(ctx, ttl string) context.Context` / `func(ctx) string` | プロンプトキャッシュの TTL を要求。読み取るのは `claude-code` のみ（`"1h"`、それ以外は 5 分） |
| `PROVIDER_*` / `Providers` | `const string` / `func() []string` | 組み込みのプロバイダープレフィックス |
| `claudecode.CheckBinary` / `claudecode.Is` | `func() error` / `func(name string) bool` | `claude` CLI が `PATH` 上にあるか確認。名前が `claude-code` プレフィックスを使っているかを返す |
| `agy.CheckBinary` / `agy.Is` | `func() error` / `func(name string) bool` | `agy` CLI が `PATH` 上にあるか確認。名前が `agy` プレフィックスを使っているかを返す |
| `texttool.ErrEmptyReply` | `error` | `[Upstream] reply: neither an answer nor tool calls`。CLI の応答にテキストもツール呼び出しも含まれない場合に（`claude: ...` / `agy: ...` としてラップして）返される |
| `texttool.SessionDir` | `func(ctx context.Context) string` | CLI プロバイダーのセッション状態を置くフォルダー名。生のセッション ID、または ID が単一の安全なパス要素でない場合は `SessionUUID` |
| `HTTPErrorLabel` | `func(code int, err error) string` | HTTP 失敗のエラーラベル：context のエラーなら `Canceled` / `Timeout`、レスポンスがなければ `Unavailable`、次にステータスで判定（`Invalid`、`Denied`、`Limit`、`Not found`、`Conflict`、`Timeout`、`Unavailable`）、それ以外は `Upstream` |
| `TruncateFrame` | `func(data string) string` | エラーメッセージ内の SSE フレームを 512 バイトに制限 |
| `summary.VoiceReply` | `func(ctx, text string) (string, error)` | keychain の `GEMINI_API_KEY` を使い、Gemini で 320 文字を超えるテキストを読み上げ可能な応答に圧縮 |

***

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
