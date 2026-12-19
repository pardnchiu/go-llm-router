최종 업데이트: 2026-12-16

> [!NOTE]
> 이 README는 [SKILL](https://github.com/agenvoy/skill-readme-generate)로 생성되었습니다.

***

<p align="center">
<strong>ONE AGENT INTERFACE FOR EVERY LLM PROVIDER</strong>
</p>

<p align="center">
<a href="https://pkg.go.dev/github.com/pardnchiu/go-llm-router"><img src="https://img.shields.io/badge/GO-REFERENCE-blue?include_prereleases&style=for-the-badge" alt="Go Reference"></a>
<a href="https://github.com/pardnchiu/go-llm-router/releases"><img src="https://img.shields.io/github/v/tag/pardnchiu/go-llm-router?include_prereleases&style=for-the-badge" alt="Release"></a>
<a href="../LICENSE"><img src="https://img.shields.io/github/license/pardnchiu/go-llm-router?include_prereleases&style=for-the-badge" alt="License"></a>
</p>

<p align="center">
<a href="../README.md">English</a> · <a href="./README.zh.md">繁體中文</a> · <a href="./README.ja.md">日本語</a> · <strong>한국어</strong> · <a href="https://go-llm-router.pardn.io/ko/">문서</a>
</p>

***

> Claude Code, OpenRouter, Gemini 등 16개 공급자와 모든 OpenAI 호환 엔드포인트를 하나의 LLM API로 다루는 Go LLM 라이브러리

> `Agenvoy` [2741d4a](https://github.com/agenvoy/Agenvoy/commit/2741d4a3be70c5bfac1bba9e1d5d54a65db15acd)에서 독립 패키지로 분리되었습니다
>
> **v0.28.17부터** Agenvoy의 LLM 공급자는 모두 이 패키지 `go-llm-router`로 통합되어 대체되었습니다.

## 목차

- [기능](#기능)
- [아키텍처](#아키텍처)
- [라이선스](#라이선스)
- [Author](#author)

## 기능

> `go get github.com/pardnchiu/go-llm-router` · [문서](./doc.ko.md)

- **통합 Agent 인터페이스** — 16개 공급자가 하나의 `Send` / `SendStream` 계약을 공유하므로, 호출 측에서 벤더별 어댑터를 작성할 필요가 없습니다.
- **문자열 라우팅 팩토리** — `provider@model` 이름으로 Agent를 생성합니다. 알 수 없는 접두사는 이름이 붙은 인스턴스로서 OpenAI 호환 엔드포인트로 넘어갑니다.
- **추론 수준 정규화** — `none`부터 `max`까지 6단계가 Claude thinking, Gemini budget, OpenAI effort에 매핑되며, 모델별 범위에 맞게 조정됩니다.
- **사용량 필드 흡수** — `prompt_tokens` / `input_tokens`와 모든 캐시 변형 필드가 하나의 Input / Output / Cache 형태로 합쳐집니다.
- **요청 단위 재정의** — temperature 프리셋과 CLI 공급자용 도구 스키마 미리 불러오기가 `context`로 전달되므로, 하나의 Agent로 모든 형태의 요청을 처리합니다.
- **멀티모달과 OAuth 확장** — Copilot / Codex / Grok OAuth 흐름, 로컬에 로그인된 바이너리로 구동되는 Claude Code 및 Antigravity CLI 공급자, 그리고 이미지 생성·음성 인식(STT)·음성 합성(TTS) 에이전트를 내장합니다.
- **Grok의 실시간 X 검색** — 함수 도구를 포함한 Grok 요청에는 xAI 서버 측 `x_search`도 함께 붙으므로, 모델이 답변 전에 최신 X 게시물, 사용자, 스레드를 읽을 수 있습니다.
- **타입이 지정된 판정** — 텍스트에 대해 예/아니요, 선택, 점수 질문을 던지고, 하나의 `DecisionAgent`를 통해 TypeSafe 또는 OpenRouter에서 확률 가중 답변을 받습니다.

## 아키텍처

> [전체 아키텍처](./architecture.ko.md)

```mermaid
graph TB
    App[호출자] --> Router[router.New]
    Router --> Agent[llmrouter.Agent]
    Agent --> KeyBased[API 키 기반 공급자]
    Agent --> OAuthBased[OAuth 공급자]
    Agent --> CLIBased[로컬 CLI 공급자<br/>claude-code / agy]
    Agent --> Compat[OpenAI 호환 엔드포인트]
    OAuthBased --> OAuth[core/oauth/login 토큰 저장소]
    Agent --> Stream[스트림 이벤트 정규화]
    Agent --> Usage[사용량 정규화]
    Agent --> Media[이미지 / 오디오 에이전트]
    App --> DecisionRouter[router.NewDecision]
    DecisionRouter --> Decision[llmrouter.DecisionAgent]
    Decision --> DecisionProviders[TypeSafe / OpenRouter]
```

## 라이선스

이 프로젝트는 [MIT LICENSE](../LICENSE)에 따라 배포됩니다.

## Author

Just [open an issue](https://github.com/pardnchiu/go-llm-router/issues/new) to share an idea.

<a href="https://github.com/pardnchiu/go-llm-router/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=pardnchiu/go-llm-router&cache_bust=2026-12-16" alt="go-llm-router contributors" />
</a>

***

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
