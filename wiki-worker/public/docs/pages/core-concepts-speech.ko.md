# 음성 출력

각 TTS 공급자가 기본 음성을 고르는 방식과 반환할 수 있는 오디오 포맷을 설명합니다.

## 음성과 포맷

음성 모델은 채팅 모델과 같은 방식으로 선택하며, 출력은 각 업스트림이 인코딩할 수 있는 형식에 따라 달라집니다.

| 공급자 | 기본 음성 | `TTSOptions.Format` |
|---|---|---|
| `openai` | `alloy` | 그대로 전달; 비어 있으면 `wav` |
| `gemini` | `Kore` | 무시됨; 항상 PCM으로 만든 WAV |
| `openrouter` | OpenRouter 카탈로그에서 해당 모델의 첫 번째 `supported_voices` 항목 | `mp3`는 그대로 전달; 그 밖의 값은 모두 PCM을 요청해 WAV로 반환 |

## OpenRouter 음성 검증

OpenRouter의 음성은 모델마다 다르고 공통 기본값이 없으므로, 지원되지 않는 음성은 업스트림의 불명확한 `Provider returned 400` 대신 해당 모델의 유효한 음성 목록과 함께 로컬에서 실패합니다.

## 관련 문서

- [오디오 타입](/ko/api-reference-audio): STT·TTS 옵션, 엔드포인트, PCM 헬퍼
- [모델 필터](/ko/core-concepts-model-filters): `TTSOnly` / `STTOnly`로 음성 모델 나열
