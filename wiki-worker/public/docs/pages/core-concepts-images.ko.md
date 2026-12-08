# 이미지 생성

이미지 모델을 고르고 공용 `ImageOptions`로 `GenerateImage`를 호출하는 방법을 설명합니다.

## 이미지 모델 선택

이미지 및 오디오 모델은 agent의 모델 자체이며, 채팅 모델과 똑같이 선택합니다 — `openai@gpt-image-2`, `gemini@gemini-3.1-flash-image`, `xai@grok-imagine-image-2.0`, `openrouter@google/gemini-2.5-flash-image`. 유일한 예외는 `codex`입니다. ChatGPT 백엔드가 채팅 모델 자체로 이미지를 생성하므로, 따로 고를 이미지 모델이 없습니다.

## 생성

```go
imageAgent, ok := agent.(llmrouter.ImageAgent)
if !ok {
	return fmt.Errorf("%s cannot generate images", agent.Name())
}
result, err := imageAgent.GenerateImage(ctx, prompt, llmrouter.ImageOptions{AspectRatio: "16:9", Size: "1k"})
```

## 옵션 매핑

`ImageOptions`는 하나의 공용 형식이며, 각 어댑터가 자신의 전송 파라미터로 매핑합니다. 지원하지 않는 옵션은 거부되지 않고 버려집니다. `Size`는 공급자별로 매핑됩니다: `openai`는 `Size`를 **짧은** 변으로 삼아 픽셀로 변환하므로 `16:9` + `1k`는 `1824x1024`가 됩니다. `gemini`와 `openrouter`는 대문자로 바꿔(`1K`) 보내며, `xai`와 `grok`은 `1k` 또는 `2k`를 보내고 `4k`는 `2k`로 클램핑합니다. `gemini`는 `Quality`를 버리고, `codex`는 `AspectRatio`, `Size`, `Quality`를 무시합니다.

## 관련 문서

- [이미지 타입](/ko/api-reference-images): 공급자별 엔드포인트와 결과 형식
- [모델 필터](/ko/core-concepts-model-filters): `ImageOnly`로 이미지 모델 나열
