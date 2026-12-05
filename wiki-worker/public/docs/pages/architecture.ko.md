# 아키텍처

`go-llm-router`는 계약 계층(`core`), 조립 계층(`core/router`), 공급자 어댑터(adapter)의 세 계층으로 이루어져 있습니다. 이 페이지는 계층 간 관계만 보여 주며, 모듈별 다이어그램, 시퀀스 다이어그램, 상태 머신은 [전체 아키텍처 문서](https://github.com/pardnchiu/go-llm-router/blob/master/doc/architecture.md)에 있습니다.

## 개요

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

## 계층

| 계층 | 패키지 | 책임 | 의존 방향 |
|---|---|---|---|
| 계약 | `core` | Agent 인터페이스, 메시지·사용량 타입, 추론 수준, 모드, 모델 분류, SSE 정규화, 선택적 멀티모달 인터페이스 | 어떤 공급자에도 의존하지 않음 |
| 조립 | `core/router` | `provider@model`로 Agent를 생성; 알 수 없는 접두사를 compat으로 재작성 | `core`와 모든 공급자에 의존 |
| 어댑터 | API 키: `core/api_key/{claude,openai,gemini,deepseek,mistral,nvidia,ollamacloud,openrouter,cloudflare,compat,typesafe}`; 두 인증 방식 모두: `core/grok`; OAuth: `core/oauth/codex`, `core/oauth/copilot`; 로컬 CLI: `core/oauth/binary/claudecode`, `core/oauth/binary/agy` | 메시지 변환, 와이어 포맷 차이 처리, 모델 목록, 선택적 기능 | `core`와 공유 헬퍼에 의존 |
| 공유 헬퍼 | `core/oauth/copilot/response`, `core/oauth/binary/texttool` | Responses API 입력/도구/출력 변환; CLI 공급자용 텍스트 도구 호출 프로토콜(프롬프트, 응답 파싱, 대화 기록 렌더링) | `core`에 의존 |
| 자격 증명 | `core/oauth/login/copilot`, `core/oauth/login/codex`, `core/oauth/login/grok` | 로그인 흐름, 토큰 저장과 갱신 | `core`와 go-pkg keychain에 의존 |
| 유틸리티 | `core/api_key/gemini/summary` | `VoiceReply`: 320자를 넘는 텍스트를 Gemini로 음성용 요약으로 재작성하며, 키는 keychain의 `GEMINI_API_KEY`에서 읽음 | go-pkg에만 의존 |

여러 LLM API를 호출하는 다른 도구 가운데 LiteLLM, Bifrost, GoModel은 별도 서비스로 배포하는 AI 게이트웨이로 자리 잡고 있지만, `go-llm-router`는 Go 프로그램에 import하는 라이브러리이며 중간에 프록시가 없습니다. OpenRouter는 호스팅형 통합 인터페이스인 반면, 여기서는 각 공급자를 자체 API 키나 OAuth 토큰으로 직접 호출하며 `openrouter` 자체도 16개 공급자 접두사 중 하나입니다. LangChainGo, Eino, Genkit은 체인, 에이전트, RAG를 위한 애플리케이션 프레임워크이고, 이 프로젝트는 공급자 호출 계층만 다루며 단독으로 사용합니다. go-openai와 openai-go는 OpenAI API에 집중하지만, 여기서는 하나의 `Agent` 인터페이스로 16개 공급자 접두사를 전환합니다. 마찬가지로 여러 공급자를 감싸는 gollm, GoAI, Jetify AI, Python 라이브러리 any-llm과 비교하면, `go-llm-router`는 `provider@model` 문자열 라우팅, 로컬 Claude Code 및 Antigravity CLI 드라이버, keychain 저장을 갖춘 Copilot / Codex / Grok OAuth, 할당량과 잔액 조회, 캐시 토큰을 유지하는 사용량 정규화를 제공합니다.

## 어댑터 그룹

| 그룹 | 패키지 | 와이어 포맷 |
|---|---|---|
| OpenAI 호환 | `openai`, `deepseek`, `mistral`, `nvidia`, `openrouter`, `ollamacloud`, `compat` | Chat Completions; 최신 OpenAI 세대는 Responses로 전환 |
| Cloudflare | `cloudflare` | AI Gateway(`cf-aig-gateway-id`)를 거쳐 `{model, input}` 본문으로 전송하는 Workers AI `/ai/run`; 스트리밍 없음 |
| Anthropic | `claude` | Messages API; 4.5 / 4.1 모델은 `budget_tokens` thinking, 그보다 새로운 모델은 adaptive thinking과 `output_config.effort` |
| Google | `gemini` | 원시 JSON Schema 도구(`parametersJsonSchema`)와 `cachedContents` 접두사 캐싱을 사용하는 `:generateContent` |
| xAI | `grok` | Responses API와 이미지 엔드포인트; 하나의 패키지가 `xai`(API 키)와 `grok`(OAuth)을 담당하며 둘은 `Authorization` 헤더만 다름 |
| OAuth 프록시 | `copilot`, `codex` | 세션 토큰이 필요한 벤더 내부 엔드포인트: `copilot`은 모델의 `supported_endpoints`에 `/responses`가 있으면 Responses, `/chat/completions`만 있으면 Chat Completions, 둘 다 없으면 `ResponsesAPI`를 사용하고, `codex`는 항상 ChatGPT 백엔드의 Responses 엔드포인트를 사용 |
| 로컬 CLI | `claudecode`, `agy` | stdin/stdout 위의 stream-JSON(`claude -p`, `agy --input-format stream-json`), 세션당 프로세스 하나, `texttool`을 통한 텍스트 프로토콜 도구 호출 |

`agy`는 `claudecode`와 같은 패키징을 유지하기 위해 ACP(`agy acp`) 대신 CLI의 헤드리스 stream-json 모드를 사용합니다. CLI 어댑터는 `Send`만 구현하므로 ACP가 스트리밍하는 사고(thought) 텍스트를 소비할 곳이 없습니다. [Antigravity CLI](/ko/core-concepts-agy)를 참고하십시오.

## 공통 원칙

| 원칙 | 의미 |
|---|---|
| 단방향 의존 | 어댑터는 `core`와 공유 헬퍼(`openai`, `codex`, `copilot`, `grok`은 `core/oauth/copilot/response`, `claudecode`와 `agy`는 `core/oauth/binary/texttool`)에 의존하며, `codex`, `copilot`, `grok`은 토큰 갱신을 위해 각자의 `core/oauth/login` 패키지도 호출합니다. 어댑터 간 의존의 유일한 예외: `codex`가 `openai`의 이미지 헬퍼를 재사용 |
| 기능은 인터페이스 | 스트리밍, 추론 한도, 이미지, STT, TTS는 플래그나 설정 필드가 아닌 선택적 인터페이스 |
| 오류는 상태를 포함 | `Send`는 업스트림 HTTP 상태를 반환하며, 스트림 실패는 `Provider` / `Code` / `Body`를 보존한 `*llmrouter.StreamError`로 감싸짐 |
| 읽기 상한은 계약 계층에 | 비스트리밍 오디오 본문 64 MiB, 오류 본문 8 KiB, 오류 프레임 512바이트, JSON 본문 64 KiB를 모두 `core`에서 한 번만 정의 |
| 공유 HTTP 클라이언트와 타이밍 | `llmrouter.NewHTTPClient`는 15분 타임아웃을 제공하고, `NewStreamHTTPClient`는 `codex`, `xai`, `grok`, OAuth 로그인 요청에 15초 응답 헤더 타임아웃을 추가합니다. 타임아웃, 폴링 백오프, 만료 여유 시간은 모든 어댑터가 공유하는 `core` 상수 |

## 더 읽을거리

- [전체 아키텍처 문서](https://github.com/pardnchiu/go-llm-router/blob/master/doc/architecture.md): 모듈별 다이어그램, 요청 시퀀스, OAuth와 스트림 상태 머신
- [Agent 계약](/ko/core-concepts): Agent 인터페이스와 선택적 기능
- [모델 라우팅](/ko/core-concepts-routing): `provider@model`이 해석되는 방식
- [인터페이스와 라우터](/ko/api-reference): 내보낸 인터페이스와 공급자 패키지
