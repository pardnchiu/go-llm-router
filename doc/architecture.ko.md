# go-llm-router - 아키텍처

최종 업데이트: 2026-12-25

> [README](./README.ko.md)로 돌아가기

## 목차

- [개요](#개요)
- [모듈: core](#모듈-core)
- [모듈: router](#모듈-router)
- [모듈: 공급자 어댑터](#모듈-공급자-어댑터)
- [모듈: 스트리밍](#모듈-스트리밍)
- [모듈: oauth](#모듈-oauth)
- [모듈: 멀티모달](#모듈-멀티모달)
- [모듈: 판정](#모듈-판정)
- [모듈: 모델 목록과 필터](#모듈-모델-목록과-필터)
- [데이터 흐름](#데이터-흐름)
- [상태 머신](#상태-머신)

## 개요

```mermaid
graph TB
    App[호출자] --> Router[router.New]
    App --> DecisionRouter[router.NewDecision]
    DecisionRouter --> DecisionAgents[typesafe / openrouter 판정 에이전트]
    DecisionAgents --> Core
    Router --> Registry[newFn 접두사 테이블]
    Registry --> KeyAgents[API 키 기반 에이전트]
    Registry --> OAuthAgents[OAuth 에이전트]
    Registry --> CompatAgent[compat 에이전트]
    Registry --> CLIAgent[claude-code / agy 에이전트]

    KeyAgents --> Core[core 계약]
    OAuthAgents --> Core
    CompatAgent --> Core
    CLIAgent --> Core
    CLIAgent --> TextTool[core/oauth/binary/texttool]
    CLIAgent --> LocalCLI[로컬 claude / agy CLI]

    OAuthAgents --> OAuth[core/oauth/login]
    OAuth --> Keychain[go-pkg keychain]

    Core --> Stream[스트림 이벤트 정규화]
    Core --> Usage[사용량 정규화]
    Core --> Media[이미지 / 오디오 인터페이스]
    Core --> Decision[판정 인터페이스]
    Core --> HTTP[go-pkg http]
```

`core`는 계약과 공통 동작을 정의하며 구체적인 공급자를 전혀 알지 못합니다. 공급자 패키지는 `core`에 단방향으로 의존합니다. 공급자 패키지는 인증 방식별로 묶여 있습니다: `core/api_key/*`(API 키), `core/oauth/{codex,copilot}`(OAuth 토큰, 로그인과 갱신 흐름은 `core/oauth/login/*`), `core/oauth/binary/*`(로컬 CLI 바이너리). `core/grok`은 같은 xAI API에 대해 API 키(`xai`)와 OAuth 토큰(`grok`)을 모두 처리하므로 별도로 위치합니다. 공통 와이어 로직은 두 헬퍼 패키지에 있습니다: `core/oauth/copilot/response`(Responses 입력 / 도구 변환, `copilot`, `openai`, `codex`, `grok`이 사용)와 `core/oauth/binary/texttool`(텍스트 `<tool_call>` 프로토콜, 그 프롬프트, 트랜스크립트 렌더링, `claudecode`와 `agy`가 사용). 공급자 간 직접 import는 단 하나로, `codex`가 `openai`의 이미지 헬퍼를 재사용합니다.

## 모듈: core

Agent 계약, 메시지와 사용량 타입, 그리고 모든 공급자가 공유하는 추론 / 모드 / 스트리밍 / 모델 분류 로직을 담고 있습니다.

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

| 파일 | 역할 |
|---|---|
| `type.go` | `Agent` / `StreamAgent` 인터페이스, 메시지와 도구 타입, `Usage.UnmarshalJSON`의 공급자 간 필드 흡수 |
| `reasoning.go` | 6단계 추론 수준, 별칭 파싱, `ClampReasoning`, 마커 기반 모델 분류와 `ModelFilter` |
| `mode.go` | `default` / `fast` 모드와 벤더별 fast tier 지원 |
| `provider.go` | `temperature` 지원, Responses API 라우팅, 공유 HTTP 클라이언트 |
| `stream.go` / `sse.go` | SSE 스캔, 두 스트림 형식의 이벤트 정규화, 오류 래핑 |
| `idle.go` | 스트림 감시기: 유휴 및 콘텐츠 없음 프로브, 퇴화된 반복 감지, 단발성 디코딩 불가 프레임 허용 |
| `prefix.go` | `PROVIDER_*` 접두사 상수와 `Providers()` |
| `image.go` / `audio.go` | 선택적 멀티모달 인터페이스와 크기, 샘플 레이트, WAV 프레이밍용 순수 헬퍼 |
| `decision.go` | `DecisionAgent`, 질문과 답변 타입, 공유 요청 빌더와 응답 디코더, HTTP 오류 레이블러 |
| `session.go` | context 범위의 세션 ID. UUID로 해시되어 공급자가 프롬프트 캐시 키 또는 어피니티 헤더로 전송하며, 요청된 캐시 TTL도 담습니다. CLI 공급자는 ID가 안전한 단일 경로 요소이면 원시 ID를, 아니면 UUID를 상태 폴더 이름으로 사용 |
| `temperature.go` | context 범위의 temperature 재정의와 `TEMPERATURE_*` 프리셋 |
| `preload_tools.go` | CLI 공급자가 스키마를 넣을 도구 이름의 context 범위 목록 |
| `app.go` | 프로세스 전역 원자적 앱 식별자(`SetApp` / `CurrentApp`)와 API 키 및 Grok 클라이언트가 사용하는 `WithUserAgent` HTTP transport 래퍼 |

## 모듈: router

유일한 조립 지점으로, `provider@model` 문자열을 구체적인 Agent로 바꿉니다.

```mermaid
graph TB
    Name["이름: provider@model"] --> Cut[접두사와 모델 분리]
    Cut --> Lookup{접두사가 newFn에 있는가?}
    Lookup -- 예 --> Build[해당 생성자 호출]
    Lookup -- "아니요, @ 있음" --> Rewrite["compat[prefix]@model로 재작성"]
    Lookup -- "아니요, @ 없음" --> Err[unknown provider 오류]
    Rewrite --> Build
    Build --> Agent[llmrouter.Agent]
```

접두사에는 대괄호로 감싼 인스턴스 이름(`compat[lmstudio]@model`)도 붙일 수 있습니다. `compatPrefix`가 이를 추출해 Agent의 `Name()` 접두사로 삼으므로, 하나의 compat 어댑터로 여러 엔드포인트를 동시에 나타낼 수 있습니다.

`router.NewDecision`은 판정 에이전트용 두 번째의 더 작은 팩토리로, `typesafe@`와 `openrouter@`만 받아 `llmrouter.DecisionAgent`를 반환합니다.

## 모듈: 공급자 어댑터

모든 공급자 패키지는 같은 파일 구성을 사용하며 변환 로직만 다릅니다.

```mermaid
graph TB
    subgraph provider
        New[new.go<br/>Agent 구조체 / Name]
        Send[send.go<br/>메시지 변환 / 비스트림 요청]
        StreamFile[stream.go<br/>스트리밍 요청]
        Models[models.go<br/>모델 목록 + 필터]
        ReasoningFile[reasoning.go<br/>ReasoningLimits]
        Extra[usage.go / image.go / audio.go<br/>선택 기능]
    end
    New --> Send
    New --> StreamFile
    Send --> CoreHTTP[core / go-pkg http]
    StreamFile --> CoreStream[llmrouter.OpenStream]
    Models --> Filter[ModelFilter]
```

| 그룹 | 패키지 | 와이어 형식 |
|---|---|---|
| OpenAI 호환 | `openai`, `deepseek`, `mistral`, `nvidia`, `openrouter`, `ollamacloud`, `cloudflare`, `compat` | Chat Completions. 최신 세대 OpenAI 모델은 Responses로 전환하며, 시스템 프롬프트를 맨 앞의 `developer` input 항목으로 전송 |
| Anthropic | `claude` | thinking budget 변환을 포함한 Messages API |
| Google | `gemini` | 원시 JSON Schema 도구(`parametersJsonSchema`)와 `cachedContents`를 사용하는 `:generateContent` |
| xAI | `grok`(API 키는 `xai@`, OAuth 토큰은 `grok@`) | 두 접두사가 공유하는 본문 빌더와 SSE 파서를 갖춘 Responses API(함수 도구가 있으면 서버 측 `x_search` 도구 추가)와 이미지 엔드포인트. 접두사 간 차이는 `Authorization` 헤더뿐 |
| TypeSafe | `typesafe` | 판정 전용 `/v1/systemone`. 채팅 경로 없음 |
| OAuth 프록시 | `copilot`, `codex` | 세션 토큰이 필요한 벤더 내부 Responses 엔드포인트 |
| Claude Code CLI | `claudecode` | HTTP 없음: 로컬 `claude -p` 프로세스를 stream-json으로 구동하고, 공유 `texttool` `<tool_call>` 프로토콜로 도구를 렌더링하며, 세션당 프로세스 하나를 유지(유휴 프로세스는 15분 후 회수) |
| Antigravity CLI | `agy` | HTTP 없음: 네이티브 `search_web`만 노출하는 전용 커스텀 에이전트를 통해 로컬 `agy` stream-json 프로세스를 구동하고, 공유 `texttool` 프로토콜로 도구를 렌더링하며, 텍스트만 전송(이미지는 플레이스홀더로 대체)하고, 세션당 프로세스 하나를 유지(유휴 프로세스는 15분 후 회수). `StateDir`가 있으면 `--conversation`으로 재개하고, 없으면 프로세스 종료 시 대화와 그 `brain/` 트랜스크립트를 삭제 |

`agy`는 Agent Client Protocol(`agy acp`) 대신 의도적으로 CLI의 헤드리스 stream-json 모드를 사용합니다. 두 CLI 공급자는 `claudecode`와 같은 구성(세션당 stream-json 프로세스 하나, 공유 `texttool` 프로토콜, `Send`만 제공)을 유지하므로 하나의 패턴으로 개발·유지보수할 수 있습니다. Claude Code에는 네이티브 ACP가 없습니다. ACP의 주된 추가 기능은 사고 텍스트 스트리밍(`agent_thought_chunk`)인데, CLI 공급자가 `SendStream`을 노출하지 않는 동안에는 아무런 이점이 없습니다. `agy`를 ACP로 전환할지는 그 상황이 바뀔 때에만 다시 검토할 가치가 있습니다.

## 모듈: 스트리밍

두 업스트림 형식이 하나의 이벤트 타입으로 합쳐지므로, 호출자는 둘을 구분할 필요가 없습니다.

```mermaid
graph LR
    Req[OpenStream] --> Check{Content-Type}
    Check -- text/event-stream --> Scan[ScanSSE]
    Check -- 그 외 전부 --> Unsupported[StreamError + ErrStreamUnsupported]
    Scan --> Chat[StreamChat<br/>Chat Completions]
    Scan --> Responses[StreamResponses<br/>Responses API]
    Chat --> Events[StreamEvent 채널]
    Responses --> Events
    Events --> Text[text]
    Events --> Reason[reasoning]
    Events --> Tool[tool_call]
    Events --> UsageEvt[usage]
    Events --> Done[done / error]
```

`OpenStream`은 모든 SSE 본문을 `WatchIdle`로 감쌉니다. SSE를 직접 파싱하는 `Send` 경로(`codex`, `xai`, `grok`)도 마찬가지로 감쌉니다. 데이터가 없거나 콘텐츠가 없는 프로브가 3회 연속되거나 최근 출력에 퇴화된 반복이 나타나면, `context.DeadlineExceeded`를 감싼 `[Timeout]` 오류로 스트림을 종료하므로 호출자는 일반 타임아웃처럼 재시도할 수 있습니다. 단발성 디코딩 불가 프레임은 건너뛰며, 3회 연속일 때만 스트림이 실패합니다. 스트림에는 길이 제한이 없지만, 단일 프레임이 64 MiB를 넘으면 `[Limit]` 오류로 종료됩니다. 오류에 인용되는 프레임은 512바이트, 오류 본문은 8 KiB에서 잘립니다.

## 모듈: oauth

세 OAuth 로그인 흐름(`core/oauth/login/{copilot,codex,grok}`)은 모두 같은 골격을 공유하며 토큰을 keychain에 저장합니다.

```mermaid
graph TB
    subgraph oauth
        Login[LoginWithCallback / Login<br/>device flow / PKCE / device code]
        Submit[Submit<br/>붙여넣은 코드, Grok]
        Store[Load / HasToken / ClearToken]
        Fresh[EnsureFresh / EnsureFreshSession]
    end
    Submit --> Login
    Login --> Keychain[(keychain)]
    Store --> Keychain
    Fresh --> Keychain
    Fresh --> Agent[Agent.authHeader]
    Agent --> Upstream[공급자 엔드포인트]
```

`Load`는 먼저 현재 키를 읽고, 없으면 레거시 `agenvoy.*` 키로 폴백합니다. Copilot은 단기 세션 토큰으로의 교환을 한 번 더 수행합니다. Codex와 Grok의 콜백 서버는 가장 먼저 `state`를 확인하고 일치하지 않는 요청을 무시하므로, 무관한 요청이 로그인을 끝낼 수 없습니다. 콜백이 반복되어도 로그인은 멈추지 않습니다. HTTP 200이 아니거나 액세스 토큰이 없는 토큰 응답은 거부되고 오류가 됩니다.

## 모듈: 멀티모달

```mermaid
graph TB
    ImageAgent[llmrouter.ImageAgent] --> OpenAIImg[openai<br/>/v1/images/*]
    ImageAgent --> CodexImg[codex<br/>Responses image_generation]
    ImageAgent --> GeminiImg[gemini<br/>:generateContent]
    ImageAgent --> GrokImg[xai / grok<br/>/v1/images/*]
    ImageAgent --> OpenRouterImg[openrouter<br/>/api/v1/images]
    STT[llmrouter.STTAgent] --> OpenAISTT[openai<br/>/v1/audio/transcriptions]
    STT --> GeminiSTT[gemini<br/>축어 트랜스크립트]
    STT --> OpenRouterSTT[openrouter<br/>/api/v1/audio/transcriptions]
    TTS[llmrouter.TTSAgent] --> OpenAITTS[openai<br/>/v1/audio/speech]
    TTS --> GeminiTTS[gemini<br/>AUDIO 모달리티 + WrapPCM16]
    TTS --> OpenRouterTTS[openrouter<br/>/api/v1/audio/speech + WrapPCM16]
```

이미지와 오디오 모델은 에이전트의 모델 그 자체입니다. `codex`만 백엔드에서 채팅 모델로 생성합니다. 음성 다운로드 상한은 `openai`가 64 MiB, 훨씬 긴 텍스트를 받는 모델이 있는 `openrouter`가 256 MiB입니다. 더 큰 오디오는 잘리지 않고 `[Limit]` 오류를 반환합니다.

## 모듈: 판정

```mermaid
graph TB
    NewDecision[router.NewDecision] --> TypeSafeAgent[typesafe.Agent<br/>판정 전용]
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

두 업스트림은 같은 요청 / 응답 형태를 사용하므로, 어댑터는 `core/decision.go`의 빌더 하나와 디코더 하나를 공유하고 엔드포인트와 헤더만 다릅니다. `core/api_key/typesafe`는 `Send` 없이 `DecisionAgent`를 구현하기 때문에 `router.New` 접두사 대신 전용 팩토리를 가집니다. 업스트림 실패는 `HTTPErrorLabel`로 레이블이 붙으며, 요청 검증은 네트워크 호출 전에 `DecisionBody`에서 수행됩니다.

## 모듈: 모델 목록과 필터

```mermaid
graph LR
    Models[provider.Models] --> Markers[모델 ID 마커<br/>llmrouter.MatchModelFilter]
    Models --> Catalog[벤더 카탈로그]
    Models --> TextOnlyOnly[TextOnly만<br/>llmrouter.IsTextModel]
    Markers --> MarkerProviders[openai / gemini / xai / grok<br/>네 플래그 모두. ImageOnly는 동영상 제외]
    Catalog --> OpenRouterCat[openrouter<br/>/images/models, ?output_modalities=speech / transcription / decisions]
    Catalog --> CloudflareCat[cloudflare<br/>Workers AI 작업 이름]
    TextOnlyOnly --> TextProviders[claude / copilot / deepseek / mistral / nvidia / ollama-cloud / codex]
    Models --> Infos[ModelInfos<br/>thinking / efforts / endpoints]
```

세 가지 전략이 공존합니다. `openai`, `gemini`, `xai`, `grok`은 `MatchModelFilter`로 모델 ID를 분류하며 네 플래그를 모두 따릅니다. `openrouter`는 자체 카탈로그를 읽습니다: `ImageOnly`는 `/api/v1/images/models`(`/api/v1/images`가 받는 바로 그 카탈로그)에서, `TTSOnly` / `STTOnly` / `DecisionOnly`는 `/api/v1/models?output_modalities=speech` / `transcription` / `decisions`에서 가져옵니다. `cloudflare`는 Workers AI 작업 이름(`Text Generation` / `Automatic Speech Recognition` / `Text-to-Speech`)으로 거르며 `ImageOnly`는 무시합니다. 그 밖의 모든 공급자는 `TextOnly`만 따릅니다. `typesafe.Models`는 필터를 받지 않고 판정 모델만 나열합니다.

## 데이터 흐름

```mermaid
sequenceDiagram
    participant Caller as 호출자
    participant Router as router.New
    participant Agent as provider.Agent
    participant Core as core
    participant API as 공급자 엔드포인트

    Caller->>Router: Config{Name, APIKey/Token}
    Router-->>Caller: llmrouter.Agent
    Caller->>Agent: Send / SendStream
    Agent->>Core: ClampReasoning / SupportFast / SupportTemperature / ApplyTemperature
    Agent->>Agent: 메시지와 도구 변환
    Agent->>API: HTTP 요청
    alt 스트리밍
        API-->>Agent: SSE 프레임
        Agent->>Core: StreamChat / StreamResponses
        Core-->>Caller: StreamEvent 채널
    else 비스트리밍
        API-->>Agent: JSON
        Agent->>Core: Usage.UnmarshalJSON
        Agent-->>Caller: Output + 상태 코드
    end
```

## 상태 머신

OAuth 토큰 수명 주기:

```mermaid
stateDiagram-v2
    [*] --> LoggedOut
    LoggedOut --> LoggedIn: LoginWithCallback
    LoggedIn --> Valid: EnsureFresh (만료되지 않음)
    LoggedIn --> Refreshing: 만료까지 60초 미만
    Refreshing --> Valid: 갱신 성공
    Refreshing --> LoggedOut: 갱신 실패
    Valid --> LoggedIn: 다음 요청
    LoggedIn --> LoggedOut: ClearToken
```

스트림 이벤트 수명 주기:

```mermaid
stateDiagram-v2
    [*] --> Connecting
    Connecting --> Streaming: Content-Type이 text/event-stream
    Connecting --> Failed: 비 SSE 또는 업스트림 오류
    Streaming --> Streaming: text / reasoning / tool_call / usage
    Streaming --> Completed: done
    Streaming --> Failed: error 프레임
    Streaming --> Failed: 유휴 / 반복 타임아웃 또는 잘못된 프레임 3회
    Completed --> [*]
    Failed --> [*]
```

***

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
