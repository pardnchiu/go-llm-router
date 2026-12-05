# 사용자 지정 엔드포인트

라우터가 자체 호스팅 또는 서드파티 OpenAI 호환 엔드포인트(endpoint)나 Cloudflare Workers AI를 가리키도록 하는 방법을 설명합니다.

## 자체 호스팅 및 서드파티 호환 엔드포인트

```go
// 명시적인 인스턴스 이름; Name()은 lmstudio@qwen3-30b를 보고합니다
agent, err := router.New(router.Config{
	Name:    "compat[lmstudio]@qwen3-30b",
	BaseURL: "http://127.0.0.1:1234/v1",
	APIKey:  "not-needed",
})

// 알 수 없는 접두사는 compat으로 넘어가며 Name()에 그 접두사를 유지합니다
agent, err = router.New(router.Config{
	Name:    "groq@llama-3.3-70b",
	BaseURL: "https://api.groq.com/openai/v1",
	APIKey:  os.Getenv("GROQ_API_KEY"),
})
```

## Cloudflare Workers AI

```go
agent, err := router.New(router.Config{
	Name:      "cloudflare@@cf/meta/llama-3.3-70b-instruct-fp8-fast",
	APIKey:    os.Getenv("CLOUDFLARE_API_KEY"),
	AccountID: os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
	GatewayID: os.Getenv("CLOUDFLARE_GATEWAY_ID"),
})
```

모델 목록은 모델 ID의 표식이 아니라 Workers AI 작업(task) 이름으로 필터링하므로, `ModelFilter{STTOnly: true}`는 `Automatic Speech Recognition` 작업을 선택합니다.

## 관련 문서

- [모델 라우팅](/ko/core-concepts-routing): 알 수 없는 접두사가 다시 쓰이는 방식
