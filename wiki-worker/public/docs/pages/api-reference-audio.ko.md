# 오디오 타입

STT와 TTS의 옵션, 결과, 공급자별 엔드포인트, PCM 헬퍼입니다.

## 옵션과 결과

```go
type STTOptions struct{ Prompt, Language, MimeType string }
type STTResult struct{ Text string }
type TTSOptions struct{ Voice, Format string } // wav (기본값) / mp3 / opus / aac / flac / pcm
type TTSResult struct{ Audio []byte; MimeType string }
```

## 공급자별 엔드포인트

| 공급자 | STT 엔드포인트 | TTS 엔드포인트 | TTS 결과 |
|---|---|---|---|
| `openai` | `/v1/audio/transcriptions` | `/v1/audio/speech` | 요청한 `Format`, 기본값 `wav` |
| `gemini` | `:generateContent` 원문 그대로의 전사 | `:generateContent` `AUDIO` 모달리티 | WAV |
| `openrouter` | `/api/v1/audio/transcriptions` (multipart) | `/api/v1/audio/speech` | `Format`이 `mp3`이면 MP3, 그 외에는 WAV |

## PCM 헬퍼

| 함수 | 시그니처 |
|---|---|
| `PCMRate` | `func(mime string) int`; 기본값 `24000`으로 대체 |
| `WrapPCM16` | `func(pcm []byte, rate int) ([]byte, error)`. 44바이트 WAV 헤더를 앞에 붙이며, 레이트가 양수가 아니거나 헤더 범위를 넘으면 `[Invalid]`, PCM이 WAV 크기 필드를 넘으면 `[Limit]` 반환 |

## 관련 문서

- [음성 출력](/ko/core-concepts-speech): 기본 음성과 포맷 처리
