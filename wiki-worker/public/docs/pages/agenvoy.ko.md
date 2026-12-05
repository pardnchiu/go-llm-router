# Agenvoy에서 go-llm-router를 사용하는 방식

[Agenvoy](https://agenvoy.com/ko/)는 사용자 자신의 머신에서 24시간 실행되는 Go 기반 로컬 AI 에이전트 하네스입니다. 모델 공급자에 대한 모든 호출은 go-llm-router를 거치며, 저장소에는 벤더별 코드가 남아 있지 않습니다. 이 페이지는 Agenvoy 소스를 바탕으로 Agenvoy의 각 하위 시스템이 호출하는 go-llm-router API를 대응시켜 정리합니다.

## 기원

go-llm-router는 Agenvoy 커밋 [2741d4a](https://github.com/agenvoy/Agenvoy/commit/2741d4a3be70c5bfac1bba9e1d5d54a65db15acd)에서 독립 패키지로 분리되었으며, Agenvoy v0.28.17부터 Agenvoy의 모든 LLM 공급자가 이 패키지에서 제공됩니다. 현재 Agenvoy는 `github.com/pardnchiu/go-llm-router v1.0.0`에 의존하며, 소스의 76개 파일이 이를 import합니다.

## 하위 시스템 대응표

| Agenvoy 하위 시스템 | 소스 | 사용하는 go-llm-router API | Agenvoy 문서 |
| --- | --- | --- | --- |
| 모델 레지스트리와 채팅 | `internal/app/agentRegistry.go` | `router.New`, `router.Config`, `Agent.Send`, `StreamAgent.SendStream`, `ErrStreamUnsupported` | [Providers](https://agenvoy.com/ko/providers) |
| Claude Code 및 Antigravity 구독 | `internal/app/agentRegistry.go`, `internal/agents/keychain` | `EnableBinary`, `StateDir`, `claudecode.Is`, `claudecode.CheckBinary`, `agy.Is`, `agy.CheckBinary`, `WithSessionID`, `WithCacheTTL` | [Claude Code](https://agenvoy.com/ko/providers-claude-code) |
| 구독 로그인과 토큰 갱신 | `internal/runtime/tui/commandModelAdd.go`, `internal/runtime/routes/handler/providers.go`, `internal/agents/keychain` | `oauth/login/copilot.LoginWithCallback`, `oauth/login/codex.Login`, `oauth/login/grok.LoginWithCallback`, `EnsureFresh`, `EnsureFreshSession` | [Providers API](https://agenvoy.com/ko/rest-api-providers) |
| 모델 목록 | `internal/agents/probe` | 각 공급자 패키지의 `Models`(`ModelFilter{TextOnly: true}` 사용), `claudecode.Models`, `agy.Models` | [모델 라우팅](https://agenvoy.com/ko/providers-routing-tiers) |
| 판정 모델 | `internal/agents/decision` | `router.NewDecision`, `DecisionAgent.Decide`, `DecisionQuestion`, `typesafe.Models`, `ModelFilter{DecisionOnly: true}` | [TypeSafe](https://agenvoy.com/ko/providers-typesafe-overview) |
| 이미지 생성 | `internal/agents/image` | `router.New`, `ImageAgent.GenerateImage`, `ImageOptions` | [Providers](https://agenvoy.com/ko/providers) |
| 음성 인식 / 음성 합성 | `internal/agents/audio` | `router.New`, `Transcribe` + `STTOptions`, `Speak` | [Providers](https://agenvoy.com/ko/providers) |
| 할당량 표시 | `internal/utils/event.go`, `internal/runtime/tui/commandProviderUsage.go` | `Usage`와 `UsageRemaining`(`codex`, `grok`, `copilot`, `openrouter`, `deepseek`, `claude-code`, `agy`) | [Providers API](https://agenvoy.com/ko/rest-api-providers) |
| OpenAI 호환 API | `internal/runtime/routes/handler/chatCompletions` | `Message`, `ContentPart`, `ImageURL`, `Tool`, `ToolCall`, `Usage`, `ParseReasoning` | [REST API](https://agenvoy.com/ko/rest-api-overview) |

## 모델 레지스트리와 채팅

Agenvoy의 모든 모델은 `resolvedAgent`입니다. 호출할 때마다 해당 `provider@model`의 API 키, OAuth 토큰, Cloudflare `AccountID`/`GatewayID` 또는 `BaseURL`을 keychain에서 읽어 `router.Config`를 만들고 `router.New`에 전달합니다. 따라서 Agenvoy에서 모델을 추가하거나 바꾸는 일은 이름만 바꾸는 것이며, [모델 라우팅](/ko/core-concepts-routing)과 같은 규칙으로 해석됩니다.

- 일반 응답은 `Agent.Send`를 사용합니다. 스트리밍 출력은 먼저 `StreamAgent`를 단언하고, 실패하면 `ErrStreamUnsupported`를 반환하므로 Agenvoy는 비스트리밍 경로로 대체합니다
- `router.Config`는 항상 `EnableBinary: true`를 설정하고 Agenvoy의 세션 디렉터리를 `StateDir`로 지정합니다
- 시작 시 각 모델은 `router.New`로 한 번 생성되며, 초기화에 실패한 모델은 레지스트리에서 제외됩니다

## Claude Code 구독

`claude-code@<model>`을 사용하면 Agenvoy가 API 키 없이 Claude 구독으로 실행됩니다([Claude Code CLI](/ko/core-concepts-claude-code) 참고). Agenvoy는 여기에 두 가지를 더합니다.

- `claudecode.CheckBinary`로 로컬 `claude` CLI가 있는지 확인하며, 없으면 해당 모델을 숨깁니다
- `WithSessionID`로 Agenvoy 세션 ID를 전달해 하나의 대화가 하나의 Claude Code 프로세스를 유지하도록 합니다. 세션에 모델과 추론 수준이 고정되어 있으면 `WithCacheTTL(ctx, "1h")`도 설정합니다([세션 캐시 키](/ko/core-concepts-sessions) 참고)

`agy@<model>`은 Antigravity 구독에서 같은 경로를 따릅니다([Antigravity CLI](/ko/core-concepts-agy) 참고). `agy` CLI가 없으면 `agy.CheckBinary`가 해당 모델을 숨기고, 같은 세션 컨텍스트로 하나의 대화가 하나의 Antigravity CLI 프로세스를 유지합니다. `agy`는 캐시 TTL을 읽지 않습니다.

## 구독 로그인과 토큰 갱신

TUI의 `/model add` 선택 화면과 REST `providers` 핸들러는 같은 로그인 함수를 공유합니다. Copilot은 디바이스 코드 방식(`LoginWithCallback`이 `DeviceCode`를 화면에 전달)을 사용하고, Codex와 Grok은 브라우저 인증 창을 엽니다. 각 `router.Config`를 만들기 전에 keychain이 `EnsureFresh`(Codex, Grok) 또는 `EnsureFreshSession`(Copilot)으로 토큰을 갱신합니다. 흐름은 [OAuth 토큰](/ko/configuration-oauth)을 참고하십시오.

## 판정 모델

Agenvoy는 "이 검색 결과가 목표와 관련이 있는가", "이 백그라운드 명령 출력을 보고할 가치가 있는가" 같은 예/아니요 질문을 메인 채팅 모델 대신 판정 모델에 맡깁니다.

- 사용 가능한 모델은 `typesafe.Models`와 `openrouter.Models(..., ModelFilter{DecisionOnly: true})`에서 가져옵니다
- `router.NewDecision`이 `DecisionAgent`를 만들고, `Decide`는 여러 질문을 한 번에 보내며, `Confidence`가 임계값에 도달한 답만 사용합니다
- `search_web`과 `fetch_page` 콘텐츠를 걸러 내고, 파일과 기록의 관련성을 판단하며, 백그라운드 명령 출력을 감시합니다

타입과 결과는 [판정 질의](/ko/core-concepts-decisions)를 참고하십시오.

## 이미지와 음성

- 이미지: `openai`, `codex`, `xai`, `grok`, `gemini`, `openrouter`의 이미지 모델을 `router.New`로 생성하고 `GenerateImage`로 호출합니다([이미지 생성](/ko/core-concepts-images) 참고)
- 음성: `openai`, `gemini`, `openrouter`의 STT/TTS 모델을 `Transcribe`와 `Speak`로 호출합니다([음성 출력](/ko/core-concepts-speech) 참고)

## 할당량 표시

TUI와 `GET /v1/model/quota`, `GET /v1/providers/quota`에 표시되는 남은 할당량은 각 공급자 패키지의 `Usage`에서 가져옵니다. 잔액은 금액으로, 그 외에는 5시간/주간/전체 비율로 표시합니다. 각 값의 의미는 [잔액과 할당량](/ko/configuration-quota)을 참고하십시오.

## OpenAI 호환 API

Agenvoy는 `POST /v1/chat/completions`를 제공합니다. 요청 본문은 go-llm-router의 `Message`와 `Tool` 타입으로 바로 디코딩되고, `reasoning_effort`는 `ParseReasoning`으로 검증되며, 스트리밍되는 `Usage`와 `ToolCall`도 같은 타입을 재사용합니다. 따라서 OpenAI 호환 클라이언트라면 Agenvoy를 통해 go-llm-router가 지원하는 모든 공급자에 접근할 수 있습니다. 타입은 [메시지 타입](/ko/api-reference-messages)을 참고하십시오.
