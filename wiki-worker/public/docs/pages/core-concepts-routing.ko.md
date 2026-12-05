# 모델 라우팅

`router.New`가 `provider@model` 이름을 Agent로 바꾸는 방식과 공급자를 전환하는 방법을 설명합니다.

## provider@model 해석

`router.New`는 이름을 `@`로 나누고 접두사를 테이블에서 찾습니다.

| 입력 | 결과 |
|---|---|
| `claude@claude-opus-5` | `core/api_key/claude`의 agent |
| `claude-code@sonnet` | `core/oauth/binary/claudecode`의 agent. `EnableBinary: true` 필요 |
| `agy@gemini-4-hydrogen` | `core/oauth/binary/agy`의 agent. `EnableBinary: true` 필요 |
| `xai@grok-4.3` | `APIKey`(console.x.ai 키)로 인증하는 `core/grok`의 agent |
| `grok@grok-4.3` | OAuth `Token`(Grok 구독)으로 인증하는 `core/grok`의 agent |
| `compat[lmstudio]@qwen3-30b` | `core/api_key/compat`. `Name()`은 `lmstudio@qwen3-30b`를 보고 |
| `groq@llama-3.3-70b`(알 수 없는 접두사) | `compat[groq]@llama-3.3-70b`로 재작성. `Name()`은 `groq@llama-3.3-70b`를 보고 |
| `groq`(`@` 없음) | `unknown provider` 오류 |

알려진 접두사는 `core`의 `PROVIDER_*` 상수입니다. `llmrouter.Providers()`는 `compat`과 판정 전용 `typesafe`를 제외한 모든 접두사를 CLI(`claude-code`, `agy`), OAuth(`codex`, `grok`, `copilot`), API 키(`claude`, `openai`, `gemini`, `xai`, `openrouter`, `deepseek`, `mistral`, `nvidia`, `ollama-cloud`, `cloudflare`) 순서로 그룹화해 나열합니다. 대괄호 안의 인스턴스 이름 덕분에 compat 어댑터 하나가 여러 엔드포인트를 동시에 대신할 수 있으며, `Name()`이 그 인스턴스 이름을 유지하므로 로그와 사용량 집계에서도 서로 구분됩니다. v1 이전의 `grok-oauth@` 접두사는 더 이상 알려진 접두사가 아니므로, 오류를 반환하지 않고 다른 알 수 없는 접두사와 마찬가지로 compat으로 넘어갑니다.

## 공급자 전환

바뀌는 것은 `Name`뿐입니다.

```go
agent, err := router.New(router.Config{Name: "openai@gpt-5.1", APIKey: os.Getenv("OPENAI_API_KEY")})
agent, err = router.New(router.Config{Name: "gemini@gemini-3-pro", APIKey: os.Getenv("GEMINI_API_KEY")})
agent, err = router.New(router.Config{Name: "deepseek@deepseek-chat", APIKey: os.Getenv("DEEPSEEK_API_KEY")})
```

## 알 수 없는 접두사

알 수 없는 접두사는 OpenAI 호환 어댑터로 넘어갑니다. `BaseURL`에 공급사의 엔드포인트를 설정하십시오. 설정하지 않으면 어댑터는 `http://localhost:11434/v1`을 대상으로 합니다.

```go
agent, err := router.New(router.Config{
	Name:    "groq@llama-3.3-70b",
	BaseURL: "https://api.groq.com/openai/v1",
	APIKey:  os.Getenv("GROQ_API_KEY"),
})
```

## 관련 문서

- [공급자 자격 증명](/ko/configuration): 접두사별 필수 필드
- [사용자 지정 엔드포인트](/ko/configuration-endpoints): compat과 Cloudflare 설정
