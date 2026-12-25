# go-llm-router - 技術文件

最後更新：2026-12-25

> 返回 [README](./README.zh.md)

## 目錄

- [前置需求](#前置需求)
- [安裝](#安裝)
- [設定](#設定)
- [使用方式](#使用方式)
- [API 參考](#api-參考)

## 前置需求

- Go 1.25 或以上
- `github.com/pardnchiu/go-pkg` v0.13.14（唯一直接相依，`go get` 時自動取得）
- 至少一組供應商憑證：
  - 金鑰型：Anthropic、OpenAI、Gemini、xAI、DeepSeek、Mistral、NVIDIA、Ollama Cloud、OpenRouter、Cloudflare Workers AI
  - OAuth 型：GitHub Copilot 訂閱、ChatGPT（Codex）帳號、Grok 帳號
  - 自架或第三方 OpenAI 相容端點（`compat`）
  - Claude Code 訂閱，並已安裝且登入 `claude` CLI（`claude-code`）
  - Antigravity 訂閱，並已安裝且登入 `agy` CLI（`agy`）
- macOS Keychain 或 Linux `secret-tool`（僅 OAuth 供應商需要，權杖由 `go-pkg/filesystem/keychain` 保存）

## 安裝

### 以模組相依安裝

```bash
go get github.com/pardnchiu/go-llm-router
```

### 從原始碼取得

```bash
git clone https://github.com/pardnchiu/go-llm-router.git
cd go-llm-router
go build ./...
```

### 從 v0.10.x 升級

v1.0.0 依驗證方式搬移套件並更名部分識別字；請更新 import 與已儲存的 provider 名稱：

- API key 供應商：`core/<name>` → `core/api_key/<name>`（`ollamaCloud`／`openRouter` 目錄改為 `ollamacloud`／`openrouter`）
- `core/claudeCode` → `core/oauth/binary/claudecode`；`core/copilot` → `core/oauth/copilot`（`copilot/response` 改為 package `response`）；`core/openaiCodex` → `core/oauth/codex`（package `codex`）
- OAuth 登入流程：`core/oauth/{codex,copilot,grok}` → `core/oauth/login/{codex,copilot,grok}`，package 改名為 `codex`／`copilot`／`grok`
- `core/grokOauth` 與 `core/xai` 併入 `core/grok`；provider 名稱 `grok`（API key）→ `xai`、`grok-oauth` → `grok`，移除 `PROVIDER_GROK_OAUTH`；舊的 `grok-oauth@` 名稱會落入 `compat`
- `Config.EnableClaude` → `Config.EnableBinary`

## 設定

### 函式庫本身

函式庫不讀取任何環境變數，憑證一律由呼叫端透過 `router.Config` 傳入。OAuth 供應商的權杖則存於系統 keychain：

| 供應商 | Keychain 鍵 | 取得方式 |
|---|---|---|
| Copilot | `COPILOT_OAUTH_TOKEN` | `core/oauth/login/copilot.LoginWithCallback`（device flow） |
| Codex | `CODEX_OAUTH_TOKEN` | `core/oauth/login/codex.LoginWithCallback`（PKCE 瀏覽器授權） |
| Grok | `GROK_OAUTH_TOKEN` | `core/oauth/login/grok.LoginWithCallback`（PKCE 瀏覽器授權） |

三者皆相容舊鍵 `agenvoy.<provider>.token`，讀取時自動回退。

`claude-code` 與 `agy` 不保存自己的憑證，而是驅動本機已登入的 `claude`／`agy` CLI；`router.Config.EnableBinary` 不為 `true` 時拒絕建立（`New` 回傳 `[Denied] claudecode: New: EnableBinary is required`／`[Denied] agy: New: EnableBinary is required`）。

`agy` 透過 CLI 的 headless stream-json 模式驅動，而非 ACP（`agy acp`），與 `claude-code` 採用相同打包方式，讓兩個 CLI provider 共用同一套實作模式；ACP 可串流的思考內容，在這兩個 provider 只實作 `Send` 的情況下沒有用處。

### 應用識別與 User-Agent

啟動時呼叫一次 `llmrouter.SetApp(name, url)`，即可在對外 HTTP 請求標示應用程式身分：

```go
llmrouter.SetApp("my-app", "https://example.com")
```

所有 API key 供應商（`core/api_key/*`）與 Grok API key client 皆會以 `llmrouter.WithUserAgent` 包裝 HTTP client，在未設定 `User-Agent` 時自動帶入 `CurrentApp().Name`（預設為 `pardnchiu/go-llm-router`）。OpenRouter 的 `Send`、`Models` 與 `Usage` 也會改讀 `CurrentApp().URL` 與 `CurrentApp().Name` 填入 `HTTP-Referer` 與 `X-Title`。空白名稱會被忽略。

## 使用方式

### 基礎：取得 Agent 並送出請求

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

### 串流

`SendStream` 是選用介面，以型別斷言取得；不支援串流的 Agent 會斷言失敗。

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

每個 SSE 回應在串流期間都受監控。連續三次探測（第一次在 30 秒，之後每 10 秒）都沒有資料，或有資料卻沒有任何文字、推理或工具呼叫內容，或最新 16 KiB 的輸出陷入重複循環時，串流以包裝 `context.DeadlineExceeded` 的 `[Timeout]` 錯誤結束。等待慢速 consumer 的時間不計入，SSE keep-alive comment 會維持串流存活。零星無法解析的 frame 會被略過，連續三個才以 `[Upstream]` 錯誤結束串流。Gemini 推理時可能數分鐘無輸出，因此首次探測延後為 `TimeoutWait`（10 分鐘），改以 HTTP/2 ping 偵測斷線（30 秒無 frame 即送出，20 秒無回應即中斷）。單一 frame 超過 64 MiB 時，串流以 `[Limit]` 錯誤結束；串流總長度不受限。

### 推理等級與 fast 模式

```go
reasoning, ok := llmrouter.ParseReasoning("xhigh") // none / low / medium / high / xhigh / max
if !ok {
	reasoning = llmrouter.ReasoningDefault          // medium
}

// 查詢模型實際支援的區間，超出範圍的請求會被自動收斂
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

### 覆寫 temperature

```go
ctx = llmrouter.WithTemperature(ctx, llmrouter.TemperatureHigh) // None / Low / Medium / High

out, _, err := agent.Send(ctx, messages, nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

供應商送出 `temperature` 時預設為 `TEMPERATURE_LOW`（0.3）；`claude` 只在 `-4-5`／`-4-1` 且等級為 `none` 時送出，`gemini` 只在 thinking budget 或不推理的模型送出。`WithTemperature` 以 `TEMPERATURE_LOW`／`TEMPERATURE_MEDIUM`／`TEMPERATURE_HIGH`（0.3／0.7／0.9）覆寫該值，`TemperatureNone` 則移除該欄位。覆寫只作用於本來就帶 `temperature` 的請求，因此不接受此參數的模型（`SupportTemperature`）與沒有 temperature 欄位的供應商（`codex`、`xai`／`grok`、`claude-code`、`agy`）不受影響。適用於 `claude`、`compat`、`deepseek`、`gemini`（寫入 `generationConfig`）、`mistral`、`nvidia`、`ollama-cloud`、`openai`、`openrouter`、`copilot` 的 `Send` 與 `SendStream`。

### CLI 供應商預載工具 schema

```go
ctx = llmrouter.WithPreloadTools(ctx, []string{"read_file", "run_command"})

out, _, err := agent.Send(ctx, messages, tools, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

`claude-code` 與 `agy` 以文字呈現工具：prompt 列出所有工具名稱，只內嵌 `find_tools` 的 schema，其餘由模型按需查詢。`WithPreloadTools` 會一併內嵌指定工具的 schema，使工具一開始就可用，與 API 及 OAuth 供應商一致。不在本次請求工具清單中的名稱會被忽略，空清單則不改動 `ctx`。

### 工具呼叫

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

工具結果以 `Role: "tool"` + `ToolCallID` 回傳；Gemini 的 `ThoughtSignature` 需原樣帶回，否則後續回合會被拒絕。`Arguments` 或 `Parameters` 不是合法 JSON 時，Gemini 會在送出前回傳 `[Invalid] gemini: tool call ... arguments`／`tool ... parameters`；空值照常接受。Claude 對 `Arguments` 採相同處理：不是 JSON 物件時，`Send` 與 `SendStream` 回傳 `[Invalid] claude: tool call ... arguments`，對話紀錄若含有這類呼叫，修正前會持續回錯。

`xai` 與 `grok` 只要請求已宣告 function 工具，且模型為 `grok-*` 對話模型（`grok.SupportsXSearch`，排除 `imagine` 模型），就會另外附上 xAI 伺服器端的 `x_search` 工具；沒帶工具的請求不會附加。`x_search` 在 xAI 端執行：Grok 於同一次請求內搜尋 X 的貼文、使用者與討論串，並依結果回答；搜尋步驟不會出現在 `Output`，且 xAI 對每次搜尋另外計費（一個問題可能觸發多次）。除了不帶工具外，目前沒有關閉選項。

### 多模態輸入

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

### 列出模型

```go
ids, err := gemini.Models(ctx, llmrouter.Config{APIKey: key}, llmrouter.ModelFilter{TextOnly: true})
if err != nil {
	return err
}

// 只要圖片模型；video 模型不會混入
images, err := gemini.Models(ctx, llmrouter.Config{APIKey: key}, llmrouter.ModelFilter{ImageOnly: true})

// gemini / mistral / copilot 另有 ModelInfos，回傳 thinking、efforts、endpoints
infos, err := gemini.ModelInfos(ctx, llmrouter.Config{APIKey: key}, llmrouter.ModelFilter{TextOnly: true})
```

### 圖片生成

圖片模型即 agent 模型，與對話、TTS 的選法一致；`codex` 例外，後端以對話模型直接生成。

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

### 語音轉文字與文字轉語音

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

### 決策問答

`router.NewDecision` 為 `typesafe@` 或 `openrouter@` 建立決策 agent；`openrouter` 的對話 agent 同樣實作 `llmrouter.DecisionAgent`。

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

要讓同一份 `questions` 在兩個供應商上都能用：每題都給 `Instructions`、noul 的 `Criteria` 的 `true` 與 `false` 都給或都不給、score 不超過 10 級。前兩項是 OpenRouter 的必填規則，第三項是 TypeSafe 的上限。

### 查詢餘額與配額

```go
remaining, err := openrouter.Usage(ctx, llmrouter.Config{APIKey: key})
if err != nil {
	return err
}
if remaining.Balance != nil {
	fmt.Printf("credits left: %.2f\n", *remaining.Balance)
}
```

各供應商只填入自家回報的欄位，未提供的欄位維持 `nil`。

### Session 前綴快取

```go
ctx = llmrouter.WithSessionID(ctx, conversationID)

out, _, err := agent.Send(ctx, messages, nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

ID 經 `SessionUUID` 雜湊為固定 UUID，原始對話 ID 不會送出程序；空白 ID 時 `ctx` 原樣回傳。

| 供應商 | Session UUID 送往 |
|---|---|
| `openai` | `prompt_cache_key`（Chat Completions 與 Responses） |
| `codex` | `session_id` header + `prompt_cache_key` |
| `xai` / `grok` | `prompt_cache_key` |
| `cloudflare` | `x-session-affinity` header |
| `claude-code` | 依 session、模型與 system prompt 重用同一個 `claude` CLI 行程（使用原始 session ID） |
| `agy` | 依 session、模型與 system prompt 重用同一個 `agy` CLI 行程（使用原始 session ID）；設定 `router.Config.StateDir` 時，重啟後以 `--conversation` 接續對話 |

`llmrouter.WithCacheTTL(ctx, "1h")` 讓 `claude-code` 改用一小時的前綴快取，並把 session 存到 `router.Config.StateDir`，重啟後可接續；其他值維持 5 分鐘快取。狀態檔位於 `<StateDir>/<session ID>/`；ID 含 `/`、`\`，或為 `.`、`..` 時，改以 `SessionUUID` 作為資料夾名稱，因此不會寫入或刪除 `StateDir` 以外的檔案。

### 自架或第三方相容端點

```go
// 明確指定 compat
agent, err := router.New(router.Config{
	Name:    "compat[lmstudio]@qwen3-30b",
	BaseURL: "http://127.0.0.1:1234/v1",
	APIKey:  "not-needed",
})

// 未知前綴自動落到 compat，Name() 會回 "groq@llama-3.3-70b"
agent, err = router.New(router.Config{
	Name:    "groq@llama-3.3-70b",
	BaseURL: "https://api.groq.com/openai/v1",
	APIKey:  os.Getenv("GROQ_API_KEY"),
})
```

`BaseURL` 留空時預設為 `http://localhost:11434/v1`（Ollama）。

## API 參考

### 介面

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

`Agent` 為必要實作，其餘皆以型別斷言取得。

import 路徑為 `github.com/pardnchiu/go-llm-router/core`，該目錄宣告的 package 名為 `llmrouter`，因此符號寫作 `llmrouter.Agent`。

### router

| 符號 | 簽名 | 說明 |
|---|---|---|
| `router.Config` | `struct{ Name, APIKey string; Token any; BaseURL, AccountID, GatewayID string; EnableBinary bool; StateDir string }` | `Name` 為 `provider@model`；`Token` 供 OAuth 供應商傳入 `*llmrouter.CopilotToken` / `*llmrouter.CodexToken` / `*llmrouter.GrokToken`；`EnableBinary` 與 `StateDir` 僅 `claude-code` 與 `agy` 使用 |
| `router.New` | `func(config Config) (llmrouter.Agent, error)` | 依前綴建立 Agent；未知前綴且含 `@` 時改建 `compat[<prefix>]@<model>` |
| `router.NewDecision` | `func(config Config) (llmrouter.DecisionAgent, error)` | 為 `typesafe@` 或 `openrouter@` 建立決策 agent；其他前綴回傳 `[Invalid] router.NewDecision: ...` |

### 供應商前綴

| 前綴 | 套件 | 憑證 | 串流 | 額外能力 |
|---|---|---|---|---|
| `claude@` | `core/api_key/claude` | `APIKey` | ✓ | — |
| `openai@` | `core/api_key/openai` | `APIKey` | ✓ | 圖片、STT、TTS |
| `gemini@` | `core/api_key/gemini` | `APIKey` | ✓ | 圖片、STT、TTS、`ModelInfos`、`cachedContents` 前綴快取 |
| `xai@` | `core/grok` | `APIKey` | ✓ | 圖片 |
| `deepseek@` | `core/api_key/deepseek` | `APIKey` | ✓ | `Usage` |
| `mistral@` | `core/api_key/mistral` | `APIKey` | ✓ | `ModelInfos` |
| `nvidia@` | `core/api_key/nvidia` | `APIKey` | ✓ | — |
| `ollama-cloud@` | `core/api_key/ollamacloud` | `APIKey` | ✓ | — |
| `openrouter@` | `core/api_key/openrouter` | `APIKey` | ✓ | 圖片、STT、TTS、決策、`Usage` |
| `cloudflare@` | `core/api_key/cloudflare` | `APIKey` + `AccountID` + `GatewayID` | ✓ | — |
| `compat@` / `compat[name]@` | `core/api_key/compat` | `APIKey` + `BaseURL` | ✓ | — |
| `copilot@` | `core/oauth/copilot` | `*llmrouter.CopilotToken` | ✓ | `Usage`、`ModelInfos` |
| `codex@` | `core/oauth/codex` | `*llmrouter.CodexToken` | ✓ | 圖片、`Usage` |
| `grok@` | `core/grok` | `*llmrouter.GrokToken` | ✓ | 圖片、`Usage` |
| `claude-code@` | `core/oauth/binary/claudecode` | 本機 `claude` CLI + `EnableBinary` | — | `Usage` |
| `agy@` | `core/oauth/binary/agy` | 本機 `agy` CLI + `EnableBinary` | — | `Usage` |
| `typesafe@` | `core/api_key/typesafe` | `APIKey` | — | 僅決策，以 `router.NewDecision` 建立 |

每個供應商套件都提供 `New(llmrouter.Config) (*Agent, error)`。`grok.New` 在 `Token` 為 `*llmrouter.GrokToken` 時建立 `grok@<model>`，否則以 `APIKey` 建立 `xai@<model>`；兩者皆無時回傳 `[Invalid] grok: New: APIKey or Token is required`。除 `compat` 外皆提供 `Models(ctx, llmrouter.Config, llmrouter.ModelFilter) ([]string, error)`；`claude-code` 不接受篩選（`Models(ctx, llmrouter.Config)`），回傳 CLI 解析出的模型；`agy` 同樣不接受篩選，回傳 `agy models` 的基礎模型名稱，並把推理等級對應到該模型提供的最接近 effort（`--effort`）；`typesafe.Models(ctx, llmrouter.Config)` 同樣不接受篩選。

前綴字串匯出為 `llmrouter.PROVIDER_*` 常數，`llmrouter.Providers()` 依 CLI（`claude-code`、`agy`）、OAuth（`codex`、`grok`、`copilot`）、API key（`claude`、`openai`、`gemini`、`xai`、`openrouter`、`deepseek`、`mistral`、`nvidia`、`ollama-cloud`、`cloudflare`）分組列出所有內建對話前綴；不含 `compat` 與 `typesafe`。

### 推理等級

| 常數 | 字串 | 別名 |
|---|---|---|
| `ReasoningNone` | `none` | — |
| `ReasoningLow` | `low` | `minimal` |
| `ReasoningMedium` | `medium`（`ReasoningDefault`） | — |
| `ReasoningHigh` | `high` | — |
| `ReasoningXHigh` | `xhigh` | `extra` |
| `ReasoningMax` | `max` | `ultra` |

| 函式 | 簽名 | 說明 |
|---|---|---|
| `ParseReasoning` | `func(s string) (Reasoning, bool)` | 無法解析時回 `ReasoningDefault, false` |
| `ClampReasoning` | `func(r, lo, hi Reasoning, provider, model string) Reasoning` | 收斂時輸出 debug log |
| `OpenAIEffortRange` | `func(model string) (low, high Reasoning)` | 依 OpenAI 模型世代決定 effort 區間 |

`claude` 依模型 ID 決定範圍：`-4-5`／`-4-1` 使用 thinking budget，上限 `high`，`none` 以不開 thinking 加 `temperature` 0.3（`TEMPERATURE_LOW`） 送出；`opus-5` 下限為 `low`，`none` 收斂為 `low`；`sonnet-5` 的 `none` 送出 `thinking: {"type": "between_tools"}`；`fable`／`mythos` 不帶 `thinking`；其他 ID 送出 `thinking: {"type": "disabled"}`。

`gemini` 依模型 ID 決定範圍：`gemini-3`／`gemini-4`／`-latest` 以 `thinkingLevel` 送出，範圍 `low` 到 `high`；`gemini-2.5-*` 使用 thinking budget，範圍 `none` 到 `high`。`deepseek` 範圍為 `none` 到 `max`，以 `reasoning_effort` 送出等級。

### 模式

| 符號 | 簽名 | 說明 |
|---|---|---|
| `ModeDefault` / `ModeFast` | `Mode` | `fast` 對映各家的優先處理層級 |
| `ParseMode` | `func(s string) (Mode, bool)` | 接受 `default` / `fast` |
| `SupportFast` | `func(providerName, model string) bool` | 依模型世代判斷是否具備 fast 層級 |
| `WarnFastDowngrade` | `func(providerName, model, tier string)` | 回應層級非 `fast` / `priority` 時發出警告 |

### 模型篩選

| 符號 | 簽名 | 說明 |
|---|---|---|
| `ModelFilter` | `struct{ TextOnly, STTOnly, TTSOnly, ImageOnly, DecisionOnly bool }` | 多個條件同時成立時取交集；`DecisionOnly` 僅 `openrouter` 生效 |
| `IsTextModel` / `IsSTTModel` / `IsTTSModel` / `IsImageModel` | `func(id string) bool` | 依模型 ID 標記判斷；`IsImageModel` 排除 video 模型 |
| `MatchModelFilter` | `func(id string, filter ModelFilter) bool` | `openai`、`gemini`、`xai`、`grok` 的清單使用；忽略 `DecisionOnly` |
| `ModelInfo` | `struct{ ID string; Thinking bool; Efforts, Endpoints []string }` | `ModelInfos` 的回傳元素 |

各供應商支援的旗標不同，不支援的旗標會被忽略而非報錯：

| 供應商 | `TextOnly` | `STTOnly` | `TTSOnly` | `ImageOnly` | 來源 |
|---|---|---|---|---|---|
| `openai`、`gemini`、`xai`、`grok` | ✓ | ✓ | ✓ | ✓ | 模型 ID 標記 |
| `openrouter` | ✓ | ✓ | ✓ | ✓ | `/api/v1/images/models`、`/api/v1/models?output_modalities=speech` / `transcription` / `decisions`（`DecisionOnly`） |
| `cloudflare` | ✓ | ✓ | ✓ | — | Workers AI task 名稱 |
| `claude`、`copilot`、`deepseek`、`mistral`、`nvidia`、`ollama-cloud`、`codex` | ✓ | — | — | — | 模型 ID 標記 |

### 訊息與輸出

| 型別 | 說明 |
|---|---|
| `Message` | `Role` / `Content`（`string` 或 `[]ContentPart`）/ `ReasoningContent` / `ToolCalls` / `ToolCallID` |
| `ContentPart`、`ImageURL` | `text` 與 `image_url` 內容部分，`image_url` 接受 data URI |
| `Tool`、`ToolFunction` | OpenAI 形狀的工具定義，`Parameters` 為 `json.RawMessage` |
| `ToolCall` | 含 Gemini 專用的 `ThoughtSignature` |
| `Output`、`OutputChoices` | `Choices` / `Usage` / `ServiceTier` / `Error` |
| `Usage` | `Input` / `Output` / `CacheCreate` / `CacheRead`，自訂 `UnmarshalJSON` 吸收各家欄位命名 |

`Usage.UnmarshalJSON` 會把 `prompt_tokens` 與 `input_tokens`、`completion_tokens` 與 `output_tokens` 相加，並把 `prompt_tokens_details.cached_tokens` 自 `Input` 扣除後計入 `CacheRead`，避免快取命中被重複計價。Gemini 會把 `thoughtsTokenCount` 計入 `Output`。

### 串流

| 符號 | 說明 |
|---|---|
| `StreamEvent` | `Type` 為 `text` / `reasoning` / `tool_call` / `usage` / `done` / `error` |
| `ToolCallDelta` | 串流中的工具呼叫增量，含 `Index` 與 `ThoughtSignature` |
| `StreamError` | 帶 `Provider` / `Code` / `Body`，可 `errors.As` 取出上游狀態碼 |
| `ErrStreamUnsupported` | 上游回傳非 SSE 內容時包在 `StreamError.Err` 內 |
| `OpenStream` | `func(ctx, client, url, headers, body, label) (*http.Response, error)` |
| `StreamChat` / `StreamResponses` | 分別解析 Chat Completions 與 Responses API 的 SSE，回傳事件 channel |
| `ScanSSE` | `func(reader *bufio.Reader, handle func(event, data string) bool) error`；單一 frame 超過 `StreamBodyLimit` 時回傳 `[Limit]` |
| `WatchIdle` | `func(body io.ReadCloser, label string) io.ReadCloser`；為 SSE body 掛上閒置與重複輸出監控（`OpenStream` 已套用） |
| `SetIdleWindow` | `func(body io.Reader, probe time.Duration)`；替換受監控 body 的首次探測延遲；Gemini 設為 `TimeoutWait` |
| `TouchIdle` | `func(body io.Reader, deltas ...string)`；parser 標記該 frame 有內容，並把文字送進重複偵測 |
| `DecodeFrame` | `func(body io.Reader, label, data string, v any) (bool, error)`；略過無法解析的 frame，連續第三個才回錯（未受監控的 body 第一個就回錯） |
| `StreamProbeInterval` / `StreamRecheckInterval` / `StreamMaxProbeFailures` | 30 秒 / 10 秒 / 3 次 |
| `StreamRepeatWindow` / `StreamRepeatMaxPeriod` / `StreamRepeatMaxBytes` / `StreamRepeatCheckBytes` | 16 KiB 視窗、最長 4 KiB 的重複片段、4 種 byte、每 512 bytes 檢查一次 |
| `StreamBodyLimit` / `ErrorBodyLimit` / `ErrorFrameLimit` / `JSONBodyLimit` | 64 MiB / 8 KiB / 512 B / 64 KiB 的讀取上限；`StreamBodyLimit` 限制單一 SSE frame（不限制整個串流）與 OpenAI 語音下載 |

### 圖片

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

| 供應商 | 圖片模型 | 端點 | 結果 |
|---|---|---|---|
| `openai` | agent 模型，如 `openai@gpt-image-2` | `/v1/images/generations`，帶參考圖時 `/v1/images/edits` | PNG（`output_format`），含 `Revised` |
| `codex` | 後端預設 | ChatGPT Codex Responses 的 `image_generation` 工具 | PNG，含 `Revised` |
| `gemini` | agent 模型，如 `gemini@gemini-3.1-flash-image` | `:generateContent` | JPEG |
| `xai` / `grok` | agent 模型，如 `xai@grok-imagine-image-2.0` | `/v1/images/generations` 與 `/v1/images/edits` | JPEG |
| `openrouter` | agent 模型，如 `openrouter@google/gemini-2.5-flash-image` | `/api/v1/images` | 依回應的 `media_type` |

| 選項 | `openai` | `codex` | `gemini` | `xai` / `grok` | `openrouter` |
|---|---|---|---|---|---|
| `AspectRatio` + `Size` | `size` 的 `WIDTHxHEIGHT` | 端點忽略 | `imageConfig.aspectRatio` / `.imageSize` | `aspect_ratio` / `resolution`，`4k` 收斂為 `2k` | `aspect_ratio` / `resolution` |
| `Quality` | `quality` | 端點忽略 | 無對應 | `quality` | `quality` |
| `RefImageB64` | `/v1/images/edits` 的 `image` 檔案欄位 | `input_image` 內容部分 | `inline_data` 部分 | `/v1/images/edits` 的 `image.url` | `input_references` 的 data URL |

`ImagePixelSize` 以 `Size` 設定**短邊**：`16:9` + `1k` 得到 `1824x1024`；改放長邊會低於端點的最小像素預算而被拒絕。ChatGPT Codex 後端固定回 `1254x1254` 且 `quality: low`，因此 `codex` 兩項都不送。

### 語音

```go
type STTOptions struct{ Prompt, Language, MimeType string }
type TTSOptions struct{ Voice, Format string } // wav（預設）/ mp3 / opus / aac / flac / pcm
```

| 供應商 | STT | TTS | 備註 |
|---|---|---|---|
| `openai` | `/v1/audio/transcriptions` | `/v1/audio/speech` | 模型即 agent 模型，預設聲音 `alloy`；音訊超過 64 MiB 時回傳 `[Limit]` |
| `openrouter` | multipart `/api/v1/audio/transcriptions` | `/api/v1/audio/speech` | `Voice` 留空時取 OpenRouter 目錄中該模型 `supported_voices` 的第一個；不在清單內的 voice 直接在本地回錯並列出合法清單；只有 `mp3` 直接回傳，其餘 `Format` 一律請求 `pcm` 並經 `WrapPCM16` 輸出 WAV；音訊超過 256 MiB 時回傳 `[Limit]`，長文請改用 `mp3` 或分段 |
| `gemini` | `:generateContent` 逐字轉寫 | `:generateContent` 的 `AUDIO` 模態 | 預設聲音 `Kore`，PCM 由 `WrapPCM16` 封成 WAV |

| 函式 | 簽名 | 說明 |
|---|---|---|
| `PCMRate` | `func(mime string) int` | 自 `audio/L16;rate=24000` 取樣率，取不到時回 `24000` |
| `WrapPCM16` | `func(pcm []byte, rate int) ([]byte, error)` | 補上 44 bytes 的 WAV header；取樣率非正數或過大回傳 `[Invalid]`，PCM 超出 WAV 長度欄位回傳 `[Limit]` |
| `DataURI` | `func(mime, b64 string) string` | mime 為空時預設 `image/png` |

### 決策問答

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

| `Type` | `Criteria` | 答案 |
|---|---|---|
| `DecisionNoul` | 選填 `{"true": ..., "false": ...}` | `Noul`，介於 0–1 |
| `DecisionChoice` | 必填，選項 → 說明的 map | `Choice`、`Confidence`、各選項的 `Probabilities` |
| `DecisionScore` | 必填，依序排列的等級 slice | `Score`（機率加權後的索引）、`Confidence`、`Legend`、各等級的 `Probabilities` |

| 供應商 | 套件 | 端點 | `Models` |
|---|---|---|---|
| `typesafe@` | `core/api_key/typesafe` | `POST https://api.typesafe.ai/v1/systemone` | `typesafe.Models(ctx, llmrouter.Config)`，不接受篩選 |
| `openrouter@` | `core/api_key/openrouter` | `POST https://openrouter.ai/api/alpha/decisions` | `openrouter.Models` 搭配 `ModelFilter{DecisionOnly: true}` |

| 符號 | 簽名 | 說明 |
|---|---|---|
| `DecisionBody` | `func(model string, state any, questions map[string]DecisionQuestion) (map[string]any, error)` | 共用的請求組裝；model 為空、`state` 為 nil、`questions` 為空或 `Type` 不合法時，送出前即回傳 `[Invalid] decision...` |
| `DecisionResponse`／`(DecisionResponse).Result` | `struct`／`func(label string) (*DecisionResult, error)` | 共用的回應解析；`answers` 為空時回傳 `[Upstream] <label>: response has no answers` |
| `typesafe.New` | `func(config llmrouter.Config) (*Agent, error)` | 只做決策的 agent，提供 `Name` 與 `Decide`；`APIKey` 為空時回傳 `[Denied]` |

`Usage.CacheRead` 取自 OpenRouter 的 `input_tokens_details.cached_tokens`；TypeSafe 不回報快取 token。

### OAuth

`core/oauth/login/copilot`、`core/oauth/login/codex`、`core/oauth/login/grok` 三個套件（package `copilot`／`codex`／`grok`，import 時以 `oauthlogincopilot`／`oauthlogincodex`／`oauthlogingrok` 命名，避免與供應商套件同名衝突）提供相同形狀的 API：

| 函式 | 簽名 | 說明 |
|---|---|---|
| `Load` | `func() (*llmrouter.XxxToken, error)` | 自 keychain 讀取並解碼權杖 |
| `HasToken` | `func() bool` | 判斷是否已登入 |
| `ClearToken` | `func() error` | 移除權杖，含舊鍵 |
| `LoginWithCallback` | `func(ctx, onCode/onURL) (*llmrouter.XxxToken, error)` | Copilot 為 device flow（回傳 `*DeviceCode`），Codex 與 Grok 為 PKCE 授權 URL；Codex 與 Grok 的 callback 會忽略 `state` 不符的請求 |
| `Login` | `func(ctx, onURL, onCode) (*llmrouter.CodexToken, error)` | 僅 Codex：同時跑瀏覽器 callback 與 device code 登入，回傳先取得的權杖 |
| `LoginWithDeviceCode` | `func(ctx, onCode func(*DeviceCode)) (*llmrouter.CodexToken, error)` | 僅 Codex：不需本機瀏覽器的 device code 登入，輪詢上限 `TimeoutWait` |
| `Submit` | `func(input string) error` | 僅 Grok：以貼上的授權碼或完整 callback URL 完成進行中的 `LoginWithCallback` |
| `EnsureFresh` / `EnsureFreshSession` | `func(ctx, token[, refresh]) (...)` | 過期前 `ExpirySafety`（60 秒）換新；Copilot 另外換取短期 session token；登入與換新時，Codex 與 Grok 會拒絕非 HTTP 200 或缺少 access token 的回應並回錯 |

### 用量查詢

```go
type UsageRemaining struct {
	FiveHour *float64 // 5 小時視窗剩餘百分比
	Week     *float64 // 週視窗剩餘百分比
	Balance  *float64 // 帳戶餘額或剩餘點數
	Total    *float64 // 整體配額剩餘百分比
}
```

各套件皆提供 `Usage(ctx context.Context, config llmrouter.Config) (llmrouter.UsageRemaining, error)`：

| 套件 | 憑證 | 填入欄位 |
|---|---|---|
| `core/api_key/openrouter` | `APIKey` | `Balance`（`total_credits - total_usage`） |
| `core/api_key/deepseek` | `APIKey` | `Balance` |
| `core/oauth/copilot` | `Token` | `Total`（Chat 或 premium interactions） |
| `core/oauth/codex` | `APIKey`，`AccountID` 選填 | `FiveHour`、`Week` |
| `core/grok` | `APIKey`（僅限 OAuth access token） | `Total`（點數） |
| `core/oauth/binary/claudecode` | 無（執行 `claude -p /usage`） | `FiveHour`、`Week` |
| `core/oauth/binary/agy` | `Model`（執行 `agy -p /usage`；`gemini*` 模型讀取 `Gemini Models` 額度群組，其餘讀取 `Claude and GPT models`） | `FiveHour`、`Week` |

### 其他

| 符號 | 簽名 | 說明 |
|---|---|---|
| `NewHTTPClient` | `func() *http.Client` | `TimeoutHTTPLong`（15 分鐘）timeout |
| `NewStreamHTTPClient` | `func() *http.Client` | 另加 `TimeoutHTTPShort`（15 秒）response header timeout；`codex`、`xai`／`grok` 與 Codex／Grok OAuth 請求使用 |
| `App` / `SetApp` / `CurrentApp` | `struct{Name, URL}` / `func(name, url string)` / `func() App` | 全行程原子的應用識別，供 `User-Agent` 與 OpenRouter `HTTP-Referer`／`X-Title` 標頭使用；預設為 `DEFAULT_APP_NAME`（`pardnchiu/go-llm-router`）與 `DEFAULT_APP_URL` |
| `WithUserAgent` | `func(client *http.Client) *http.Client` | 複製 client 並包裝 transport，在 `User-Agent` 未設時自動寫入 `CurrentApp().Name`；供 API key 供應商與 Grok API key client 使用 |
| `TimeoutHTTPShort` / `TimeoutHTTPLong` / `TimeoutWait` | `time.Duration` | 15 秒清單、用量與 header timeout／15 分鐘請求 timeout／10 分鐘 device code 等待與 Gemini 閒置窗口 |
| `IntervalBackoff` / `ExpiryToken` / `ExpirySafety` | `time.Duration` | 5 秒 device code 輪詢步進／1 小時預設權杖效期與 Gemini 快取 TTL／60 秒換新緩衝 |
| `SupportTemperature` | `func(providerName, model string) bool` | Claude、`gpt-5` 系列、`deepseek-reasoner`、Gemini preview 皆不接受 `temperature` |
| `ResponsesAPI` | `func(providerName, model string) bool` | 決定 OpenAI / Copilot 走 Responses 還是 Chat Completions |
| `Temperature` / `WithTemperature` / `ApplyTemperature` | `int` / `func(ctx, t Temperature) context.Context` / `func(ctx, body map[string]any)` | `TemperatureNone`／`Low`／`Medium`／`High`；供應商對已帶 `temperature` 的請求 body 呼叫 `ApplyTemperature` |
| `TEMPERATURE_LOW` / `TEMPERATURE_MEDIUM` / `TEMPERATURE_HIGH` | `const` | 0.3（預設）／0.7／0.9 |
| `WithPreloadTools` / `PreloadTools` | `func(ctx, names []string) context.Context` / `func(ctx) []string` | `claude-code` 與 `agy` 預先內嵌 schema 的工具名稱；空清單不改動 `ctx` |
| `StripReasoning` | `func(messages []Message) []Message` | 複製訊息並清空 `ReasoningContent`；OpenAI 相容供應商與 `copilot` 送出前套用 |
| `WithSessionID` | `func(ctx context.Context, id string) context.Context` | 掛上 session ID 供前綴快取使用；空白 ID 忽略 |
| `SessionID` / `SessionUUID` | `func(ctx context.Context) string` | 取原始 ID，或其 SHA-256 衍生的 UUID；未設定時回空字串 |
| `WithCacheTTL` / `CacheTTL` | `func(ctx, ttl string) context.Context` / `func(ctx) string` | 指定前綴快取 TTL；僅 `claude-code` 讀取（`"1h"`，其餘為 5 分鐘） |
| `PROVIDER_*` / `Providers` | `const string` / `func() []string` | 內建供應商前綴 |
| `claudecode.CheckBinary` / `claudecode.Is` | `func() error` / `func(name string) bool` | 檢查 `PATH` 上有 `claude` CLI；判斷名稱是否使用 `claude-code` 前綴 |
| `agy.CheckBinary` / `agy.Is` | `func() error` / `func(name string) bool` | 檢查 `PATH` 上有 `agy` CLI；判斷名稱是否使用 `agy` 前綴 |
| `texttool.ErrEmptyReply` | `error` | `[Upstream] reply: neither an answer nor tool calls`；CLI 回覆既無文字也無工具呼叫時回傳（包裝為 `claude: ...`／`agy: ...`） |
| `texttool.SessionDir` | `func(ctx context.Context) string` | CLI 供應商存放 session 狀態的資料夾名稱：原始 session ID；ID 不是單一安全路徑元件時改用 `SessionUUID` |
| `HTTPErrorLabel` | `func(code int, err error) string` | HTTP 失敗的錯誤標示：context 錯誤對應 `Canceled`／`Timeout`，沒有回應為 `Unavailable`，其餘依狀態碼（`Invalid`、`Denied`、`Limit`、`Not found`、`Conflict`、`Timeout`、`Unavailable`），都不符則為 `Upstream` |
| `TruncateFrame` | `func(data string) string` | 錯誤訊息中的 SSE frame 截至 512 bytes |
| `summary.VoiceReply` | `func(ctx, text string) (string, error)` | 超過 320 字元時以 Gemini 壓縮為可朗讀版本，金鑰取自 keychain 的 `GEMINI_API_KEY` |

***

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
