# 모델 필터

공급자의 모델 목록을 가져오고 텍스트, 음성 출력, 음성 인식, 이미지, 판정 모델로 좁히는 방법을 설명합니다.

## 모델 목록 조회

```go
ids, err := openai.Models(ctx, llmrouter.Config{APIKey: key}, llmrouter.ModelFilter{TextOnly: true})
```

## 플래그 규칙

`ModelFilter`의 네 가지 마커 플래그는 교집합으로 적용됩니다. 마커 기반 공급자는 모델 ID에 다음 규칙을 적용합니다.

| 플래그 | 규칙 |
|---|---|
| `TextOnly` | 이미지, 오디오, 동영상, 임베딩 및 기타 비채팅 모델을 제외 |
| `STTOnly` | `transcribe`, `whisper-` 마커를 유지 |
| `TTSOnly` | `-tts`, `tts-` 마커를 유지 |
| `ImageOnly` | `-image`, `image-`, `imagen-`, `imagine-`, `nano-banana` 마커를 유지하고 `-video`, `video-`, `veo-`, `sora-`는 **제외** |

`STTOnly`, `TTSOnly`, `ImageOnly`는 `-live`가 포함된 ID도 제외합니다. 해당 모델은 일반 HTTP로 제공되지 않기 때문입니다.

`DecisionOnly`에는 ID 마커가 없습니다. 판정 모델은 공급사 카탈로그로만 식별되므로 `openrouter`에서만 효과가 있습니다.

`ImageOnly`가 동영상을 제외하는 것은 의도된 동작입니다. `grok-imagine-video`도 `imagine-` 마커에 일치하므로, 제외하지 않으면 `GenerateImage`가 사용할 수 없는 모델이 이미지 모델 선택 목록에 나타납니다.

## 공급자별 지원

플래그 지원은 공급자마다 다르며, 지원하지 않는 플래그는 거부되지 않고 무시됩니다.

| 공급자 | `TextOnly` | `STTOnly` | `TTSOnly` | `ImageOnly` | `DecisionOnly` | 출처 |
|---|---|---|---|---|---|---|
| `openai`, `gemini`, `xai`, `grok` | ✓ | ✓ | ✓ | ✓ | — | 위의 모델 ID 마커 |
| `openrouter` | ✓ | ✓ | ✓ | ✓ | ✓ | 호출당 하나의 공급사 카탈로그(`ImageOnly` > `TTSOnly` > `STTOnly` > `DecisionOnly`): `/api/v1/images/models`, `/api/v1/models?output_modalities=speech` / `transcription` / `decisions`. `TextOnly`는 위의 마커를 추가로 적용 |
| `cloudflare` | ✓ | ✓ | ✓ | — | — | Workers AI 작업 이름(`STTOnly` > `TTSOnly`, 기본값 `Text Generation`) |
| `claude`, `copilot`, `deepseek`, `mistral`, `nvidia`, `ollama-cloud`, `codex` | ✓ | — | — | — | — | 위의 모델 ID 마커 |
| `claude-code` | — | — | — | — | — | `claudecode.Models(ctx, config)`는 필터를 받지 않으며, CLI의 `initialize` 응답에서 확인된 모델 ID를 반환 |
| `agy` | — | — | — | — | — | `agy.Models(ctx, config)`는 필터를 받지 않으며, `agy models`의 기본 모델 ID를 effort 접미사를 제거해 반환 |
| `typesafe` | — | — | — | — | — | `typesafe.Models(ctx, config)`는 필터를 받지 않으며, 나열되는 모든 모델이 판정 모델 |

## 관련 문서

- [모델 필터 심볼](/ko/api-reference-model-filters): `ModelFilter`, `ModelInfo`, 분류 함수
- [판정 질의](/ko/core-concepts-decisions): `DecisionOnly`로 판정 모델 나열
