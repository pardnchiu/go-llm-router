# 사용량 정규화

공급사별 토큰 카운터가 하나의 `Usage` 형식으로 합쳐지는 방식을 설명합니다.

## Usage 형식

공급사마다 토큰 필드 이름이 다릅니다. OpenAI 계열은 `prompt_tokens` / `completion_tokens`, Anthropic은 `input_tokens` / `output_tokens`를 쓰며, 캐시 필드는 더 제각각입니다. `Usage.UnmarshalJSON`이 이를 하나의 형식으로 합칩니다.

```go
type Usage struct {
	Input       int
	Output      int
	CacheCreate int
	CacheRead   int
}
```

## 캐시 집계

`prompt_tokens_details.cached_tokens`는 `Input`에서 빼서 `CacheRead`에 합치므로, 캐시 적중이 두 번 계산되지 않습니다. Responses API 어댑터(`input_tokens_details.cached_tokens`)와 Gemini(`cachedContentTokenCount`)도 같은 방식으로 뺍니다.

## CLI 공급자

CLI 기반 공급자는 HTTP 본문 대신 CLI의 stream-JSON 출력에서 사용량을 읽습니다. `claude-code`는 `result` 줄의 `input_tokens`, `output_tokens`, `cache_read_input_tokens`, `cache_creation_input_tokens`를 네 필드 모두에 매핑합니다. `agy`는 `result`의 사용량이 대화 전체의 누적값이므로, 해당 턴에서 상태가 `DONE`인 모든 `step_update` 이벤트의 단계별 사용량을 합산합니다. `Input`, `Output`(thinking 포함), `CacheRead`를 채우며 `CacheCreate`는 `0`으로 남습니다.

## 추론 토큰

Gemini는 thinking 토큰을 `thoughtsTokenCount`로 따로 보고하며, `Send`와 `SendStream` 모두에서 `candidatesTokenCount`와 함께 `Output`에 더해집니다.

## 관련 문서

- [잔액과 할당량](/ko/configuration-quota): 계정 수준의 남은 크레딧
- [메시지 타입](/ko/api-reference-messages): `Output` 안에서 `Usage`의 위치
