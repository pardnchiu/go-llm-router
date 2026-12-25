# go-llm-router - 架構

最後更新：2026-12-25

> 返回 [README](./README.zh.md)

## 目錄

- [概覽](#概覽)
- [模組：core](#模組core)
- [模組：router](#模組router)
- [模組：供應商轉接層](#模組供應商轉接層)
- [模組：串流](#模組串流)
- [模組：oauth](#模組oauth)
- [模組：多模態](#模組多模態)
- [模組：決策問答](#模組決策問答)
- [模組：模型清單與篩選](#模組模型清單與篩選)
- [資料流](#資料流)
- [狀態機](#狀態機)

## 概覽

```mermaid
graph TB
    App[呼叫端] --> Router[router.New]
    App --> DecisionRouter[router.NewDecision]
    DecisionRouter --> DecisionAgents[typesafe / openrouter 決策 agent]
    DecisionAgents --> Core
    Router --> Registry[newFn 前綴表]
    Registry --> KeyAgents[金鑰型 Agent]
    Registry --> OAuthAgents[OAuth 型 Agent]
    Registry --> CompatAgent[compat Agent]
    Registry --> CLIAgent[claude-code / agy Agent]

    KeyAgents --> Core[core 契約層]
    OAuthAgents --> Core
    CompatAgent --> Core
    CLIAgent --> Core
    CLIAgent --> TextTool[core/oauth/binary/texttool]
    CLIAgent --> LocalCLI[本機 claude / agy CLI]

    OAuthAgents --> OAuth[core/oauth/login]
    OAuth --> Keychain[go-pkg keychain]

    Core --> Stream[串流事件正規化]
    Core --> Usage[用量正規化]
    Core --> Media[圖片 / 語音介面]
    Core --> Decision[決策介面]
    Core --> HTTP[go-pkg http]
```

`core` 只定義契約與共用行為，不認識任何具體供應商；供應商套件單向相依 `core`。供應商套件依驗證方式分組：`core/api_key/*`（API key）、`core/oauth/{codex,copilot}`（OAuth 權杖，登入與刷新流程在 `core/oauth/login/*`）、`core/oauth/binary/*`（本機 CLI 執行檔）。`core/grok` 以同一組 xAI API 同時服務 API key（`xai`）與 OAuth 權杖（`grok`），因此獨立存放。共用的線路邏輯放在兩個輔助套件：`core/oauth/copilot/response`（Responses 輸入與工具轉換，供 `copilot`、`openai`、`codex` 與 `grok` 使用）與 `core/oauth/binary/texttool`（文字 `<tool_call>` 協定、其 prompt 與對話紀錄轉寫，供 `claudecode` 與 `agy` 使用）。供應商之間的直接引用只有一處：`codex` 共用 `openai` 的圖片 helper。

## 模組：core

定義 Agent 契約、訊息與用量型別，以及所有供應商共用的推理／模式／串流／模型分類邏輯。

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

| 檔案 | 職責 |
|---|---|
| `type.go` | `Agent` / `StreamAgent` 介面、訊息與工具型別、`Usage.UnmarshalJSON` 的跨供應商欄位吸收 |
| `reasoning.go` | 六級推理等級、別名解析、`ClampReasoning`、模型標記分類與 `ModelFilter` |
| `mode.go` | `default` / `fast` 模式與各家 fast 層級的支援判斷 |
| `provider.go` | `temperature` 支援、Responses API 選路、共用 HTTP client |
| `stream.go` / `sse.go` | SSE 掃描、兩種串流格式的事件正規化、錯誤包裝 |
| `idle.go` | 串流監控：閒置與無內容探測、重複輸出偵測、容忍零星無法解析的 frame |
| `prefix.go` | `PROVIDER_*` 前綴常數與 `Providers()` |
| `image.go` / `audio.go` | 多模態選用介面與尺寸／取樣率／WAV 封裝等純函式 |
| `decision.go` | `DecisionAgent`、題目與答案型別、共用的請求組裝與回應解析，以及 HTTP 錯誤標示 |
| `session.go` | 以 context 傳遞 session ID，雜湊為 UUID 後由供應商作為前綴快取鍵或 affinity header 送出，並傳遞指定的快取 TTL；CLI 供應商以原始 ID 作為狀態資料夾名稱，ID 不是單一安全路徑元件時改用 UUID |
| `temperature.go` | 以 context 傳遞的 temperature 覆寫與 `TEMPERATURE_*` 預設值 |
| `preload_tools.go` | 以 context 傳遞、由 CLI 供應商預先內嵌 schema 的工具名稱清單 |
| `app.go` | 全行程原子的應用識別（`SetApp`／`CurrentApp`）與 `WithUserAgent` HTTP transport 包裝器，供 API key 與 Grok client 使用 |

## 模組：router

唯一的組裝點：把 `provider@model` 字串轉成具體 Agent。

```mermaid
graph TB
    Name["Name: provider@model"] --> Cut[切出前綴與模型]
    Cut --> Lookup{前綴在 newFn？}
    Lookup -- 是 --> Build[呼叫對應建構式]
    Lookup -- 否且含 @ --> Rewrite["改寫為 compat[prefix]@model"]
    Lookup -- 否且無 @ --> Err[unknown provider 錯誤]
    Rewrite --> Build
    Build --> Agent[llmrouter.Agent]
```

前綴另支援方括號實例名（`compat[lmstudio]@model`），`compatPrefix` 取出實例名後成為 Agent `Name()` 的前綴，讓同一個 compat 轉接層可同時代表多個端點。

`router.NewDecision` 是第二個、範圍更小的工廠，專供決策 agent：只接受 `typesafe@` 與 `openrouter@`，回傳 `llmrouter.DecisionAgent`。

## 模組：供應商轉接層

每個供應商套件的檔案佈局一致，差異只在轉換邏輯。

```mermaid
graph TB
    subgraph provider
        New[new.go<br/>Agent 結構 / Name]
        Send[send.go<br/>訊息轉換 / 非串流請求]
        StreamFile[stream.go<br/>串流請求]
        Models[models.go<br/>模型清單 + 篩選]
        ReasoningFile[reasoning.go<br/>ReasoningLimits]
        Extra[usage.go / image.go / audio.go<br/>選用能力]
    end
    New --> Send
    New --> StreamFile
    Send --> CoreHTTP[core / go-pkg http]
    StreamFile --> CoreStream[llmrouter.OpenStream]
    Models --> Filter[ModelFilter]
```

| 群組 | 套件 | 線路格式 |
|---|---|---|
| OpenAI 相容 | `openai`、`deepseek`、`mistral`、`nvidia`、`openrouter`、`ollamacloud`、`cloudflare`、`compat` | Chat Completions；OpenAI 新世代模型改走 Responses，system prompt 以開頭的 `developer` input 項目送出 |
| Anthropic | `claude` | Messages API，thinking 預算換算 |
| Google | `gemini` | `:generateContent`，工具以 `parametersJsonSchema` 傳送原始 JSON Schema，並使用 `cachedContents` |
| xAI | `grok`（API key 走 `xai@`、OAuth 權杖走 `grok@`） | Responses API（兩個前綴共用同一套 body 組裝與 SSE 解析；帶 function 工具時附加伺服器端 `x_search` 工具）+ 圖片端點；兩個前綴只差 `Authorization` header |
| TypeSafe | `typesafe` | 僅決策的 `/v1/systemone`，沒有對話路徑 |
| OAuth 代理 | `copilot`、`codex` | 廠商內部 Responses 端點，需 session 權杖 |
| Claude Code CLI | `claudecode` | 不走 HTTP：以 stream-json 驅動本機 `claude -p` 行程，工具改用共用的 `texttool` 文字 `<tool_call>` 協定，每個 session 保留一個行程（閒置 15 分鐘回收） |
| Antigravity CLI | `agy` | 不走 HTTP：透過只開放原生 `search_web` 的專用自訂 agent 驅動本機 `agy` stream-json 行程，工具改用共用的 `texttool` 協定，只送文字（圖片以佔位文字取代），每個 session 保留一個行程（閒置 15 分鐘回收）；設定 `StateDir` 時以 `--conversation` 接續，否則行程關閉時刪除對話與其 `brain/` 對話紀錄 |

`agy` 刻意採用 CLI 的 headless stream-json 模式，而非 Agent Client Protocol（`agy acp`）。兩個 CLI provider 維持與 `claudecode` 相同的打包方式（每個 session 一個 stream-json 行程、共用 `texttool` 協定、只實作 `Send`），以同一套模式開發與維護；Claude Code 本身不支援 ACP。ACP 主要多出的是串流思考內容（`agent_thought_chunk`），在 CLI provider 沒有 `SendStream` 的情況下用不到；等這點改變時再評估是否改用 ACP。

## 模組：串流

兩種上游格式共用同一組事件型別，呼叫端不需要分辨來源。

```mermaid
graph LR
    Req[OpenStream] --> Check{Content-Type}
    Check -- text/event-stream --> Scan[ScanSSE]
    Check -- 其他 --> Unsupported[StreamError + ErrStreamUnsupported]
    Scan --> Chat[StreamChat<br/>Chat Completions]
    Scan --> Responses[StreamResponses<br/>Responses API]
    Chat --> Events[StreamEvent channel]
    Responses --> Events
    Events --> Text[text]
    Events --> Reason[reasoning]
    Events --> Tool[tool_call]
    Events --> UsageEvt[usage]
    Events --> Done[done / error]
```

`OpenStream` 為每個 SSE body 套上 `WatchIdle`；自行解析 SSE 的 `Send` 路徑（`codex`、`xai`、`grok`）也一併套用。連續三次探測沒有資料或沒有內容，或最新輸出陷入重複循環時，串流以包裝 `context.DeadlineExceeded` 的 `[Timeout]` 錯誤結束，呼叫端可比照逾時重試。零星無法解析的 frame 會被略過，連續三個才讓串流失敗。串流不設長度上限，但單一 frame 超過 64 MiB 時以 `[Limit]` 錯誤結束；錯誤訊息中的 frame 截至 512 bytes，錯誤 body 截至 8 KiB。

## 模組：oauth

三個 OAuth 登入流程（`core/oauth/login/{copilot,codex,grok}`）共用同一組骨架，權杖統一存放 keychain。

```mermaid
graph TB
    subgraph oauth
        Login[LoginWithCallback / Login<br/>device flow / PKCE / device code]
        Submit[Submit<br/>pasted code, Grok]
        Store[Load / HasToken / ClearToken]
        Fresh[EnsureFresh / EnsureFreshSession]
    end
    Submit --> Login
    Login --> Keychain[(keychain)]
    Store --> Keychain
    Fresh --> Keychain
    Fresh --> Agent[Agent.authHeader]
    Agent --> Upstream[供應商端點]
```

`Load` 先讀新鍵，失敗時回退舊的 `agenvoy.*` 鍵；Copilot 多一層短期 session token 交換。Codex 與 Grok 的 callback server 會先檢查 `state`，忽略不符的請求，無關的請求因此無法中斷登入；重複的 callback 也不會卡住登入。非 HTTP 200 或缺少 access token 的回應會被拒絕並回錯。

## 模組：多模態

```mermaid
graph TB
    ImageAgent[llmrouter.ImageAgent] --> OpenAIImg[openai<br/>/v1/images/*]
    ImageAgent --> CodexImg[codex<br/>Responses image_generation]
    ImageAgent --> GeminiImg[gemini<br/>:generateContent]
    ImageAgent --> GrokImg[xai / grok<br/>/v1/images/*]
    ImageAgent --> OpenRouterImg[openrouter<br/>/api/v1/images]
    STT[llmrouter.STTAgent] --> OpenAISTT[openai<br/>/v1/audio/transcriptions]
    STT --> GeminiSTT[gemini<br/>逐字轉寫]
    STT --> OpenRouterSTT[openrouter<br/>/api/v1/audio/transcriptions]
    TTS[llmrouter.TTSAgent] --> OpenAITTS[openai<br/>/v1/audio/speech]
    TTS --> GeminiTTS[gemini<br/>AUDIO 模態 + WrapPCM16]
    TTS --> OpenRouterTTS[openrouter<br/>/api/v1/audio/speech + WrapPCM16]
```

圖片與語音模型都由 agent 模型決定，唯 `codex` 由後端以對話模型生成。語音下載上限為 `openai` 64 MiB、`openrouter` 256 MiB（其模型可接受更長的文字）；超過時回傳 `[Limit]` 錯誤，不會截斷。

## 模組：決策問答

```mermaid
graph TB
    NewDecision[router.NewDecision] --> TypeSafeAgent[typesafe.Agent<br/>僅決策]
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

兩個上游使用相同的請求與回應格式，因此 adapter 共用 `core/decision.go` 的組裝與解析函式，只有端點與 header 不同。`core/api_key/typesafe` 實作 `DecisionAgent` 但沒有 `Send`，所以另設工廠，不放進 `router.New` 的前綴表。上游錯誤由 `HTTPErrorLabel` 標示類別，請求驗證在 `DecisionBody` 中於送出前完成。

## 模組：模型清單與篩選

```mermaid
graph LR
    Models[provider.Models] --> Markers[模型 ID 標記<br/>llmrouter.MatchModelFilter]
    Models --> Catalog[供應商目錄]
    Models --> TextOnlyOnly[僅 TextOnly<br/>llmrouter.IsTextModel]
    Markers --> MarkerProviders[openai / gemini / xai / grok<br/>四旗標皆支援，ImageOnly 排除 video]
    Catalog --> OpenRouterCat[openrouter<br/>/images/models、?output_modalities=speech / transcription / decisions]
    Catalog --> CloudflareCat[cloudflare<br/>Workers AI task 名稱]
    TextOnlyOnly --> TextProviders[claude / copilot / deepseek / mistral / nvidia / ollama-cloud / codex]
    Models --> Infos[ModelInfos<br/>thinking / efforts / endpoints]
```

三種策略並存。`openai`、`gemini`、`xai`、`grok` 以 `MatchModelFilter` 判斷模型 ID，四個旗標皆支援。`openrouter` 讀自家目錄：`ImageOnly` 取 `/api/v1/images/models`（即 `/api/v1/images` 實際接受的目錄），`TTSOnly` / `STTOnly` / `DecisionOnly` 取 `/api/v1/models?output_modalities=speech` / `transcription` / `decisions`。`cloudflare` 以 Workers AI 的 task 名稱（`Text Generation` / `Automatic Speech Recognition` / `Text-to-Speech`）篩選，不支援 `ImageOnly`。其餘供應商只支援 `TextOnly`；`typesafe.Models` 不接受篩選，只列出決策模型。

## 資料流

```mermaid
sequenceDiagram
    participant Caller as 呼叫端
    participant Router as router.New
    participant Agent as provider.Agent
    participant Core as core
    participant API as 供應商端點

    Caller->>Router: Config{Name, APIKey/Token}
    Router-->>Caller: llmrouter.Agent
    Caller->>Agent: Send / SendStream
    Agent->>Core: ClampReasoning / SupportFast / SupportTemperature / ApplyTemperature
    Agent->>Agent: 訊息與工具轉換
    Agent->>API: HTTP 請求
    alt 串流
        API-->>Agent: SSE frames
        Agent->>Core: StreamChat / StreamResponses
        Core-->>Caller: StreamEvent channel
    else 非串流
        API-->>Agent: JSON
        Agent->>Core: Usage.UnmarshalJSON
        Agent-->>Caller: Output + status code
    end
```

## 狀態機

OAuth 權杖生命週期：

```mermaid
stateDiagram-v2
    [*] --> 未登入
    未登入 --> 已登入: LoginWithCallback
    已登入 --> 有效: EnsureFresh（未過期）
    已登入 --> 換新中: 距過期 < 60 秒
    換新中 --> 有效: refresh 成功
    換新中 --> 未登入: refresh 失敗
    有效 --> 已登入: 下次請求
    已登入 --> 未登入: ClearToken
```

串流事件生命週期：

```mermaid
stateDiagram-v2
    [*] --> 連線中
    連線中 --> 串流中: Content-Type 為 text/event-stream
    連線中 --> 失敗: 非 SSE 或上游錯誤
    串流中 --> 串流中: text / reasoning / tool_call / usage
    串流中 --> 完成: done
    串流中 --> 失敗: error frame
    串流中 --> 失敗: 閒置／重複逾時或連續 3 個壞 frame
    完成 --> [*]
    失敗 --> [*]
```

***

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
