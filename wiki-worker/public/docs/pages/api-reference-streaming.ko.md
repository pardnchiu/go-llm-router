# 스트림 심볼

스트림 이벤트 타입, 스트림 오류, SSE 헬퍼, 읽기 상한 상수를 정리합니다.

## 심볼

| 심볼 | 시그니처 / 내용 |
|---|---|
| `StreamEvent` | `Type`, `TextDelta`, `ReasoningDelta`, `ToolCall`, `Usage`, `FinishReason`, `Err` |
| `StreamEventType` | `text` / `reasoning` / `tool_call` / `usage` / `done` / `error` |
| `ToolCallDelta` | `Index`, `ID`, `Name`, `Arguments`, `ThoughtSignature` |
| `StreamError` | `Provider`, `Code`, `Body`, `Err`. `Error()`와 `Unwrap()`을 구현 |
| `ErrStreamUnsupported` | `error` |
| `OpenStream` | `func(ctx, client *http.Client, url string, headers map[string]string, body map[string]any, label string) (*http.Response, error)` |
| `StreamChat` / `StreamResponses` | `func(resp *http.Response, label string) <-chan StreamEvent` |
| `ResponsesStreamError` | `func(label, data string) error` |
| `ScanSSE` | `func(reader *bufio.Reader, handle func(event, data string) bool) error` |
| `TruncateFrame` | `func(data string) string` |
| `WatchIdle` | `func(body io.ReadCloser, label string) io.ReadCloser`. SSE 본문을 idle 및 반복 감시 watchdog으로 감쌈. `OpenStream`, `grok` / `xai`, `codex`가 적용 |
| `SetIdleWindow` | `func(body io.Reader, probe time.Duration)`. 감시 중인 본문의 첫 probe 지연을 교체하고 타이머를 재설정. 감시되지 않는 본문, 닫힌 본문, `probe <= 0`이면 아무 동작도 하지 않음. Gemini는 `TimeoutWait`을 설정 |
| `TouchIdle` | `func(body io.Reader, deltas ...string)`. 파서가 내용을 담은 프레임마다 호출하며, 텍스트, 추론, 도구 인자 delta를 반복 감지에 전달. 감시되지 않는 본문에서는 아무 동작도 하지 않음 |
| `DecodeFrame` | `func(body io.Reader, label, data string, v any) (bool, error)`. 프레임 하나를 unmarshal하며, 디코딩할 수 없는 프레임은 `false, nil`을 반환해 건너뛰고 세 번 연속이면 `[Upstream]` 오류를 반환. 감시되지 않는 본문에서는 첫 실패가 곧 오류 |
| Watchdog 타이밍 | `StreamProbeInterval` 30 s, `StreamRecheckInterval` 10 s, `StreamMaxProbeFailures` 3 |
| 반복 감지 | `StreamRepeatWindow` 16 KiB, `StreamRepeatMaxPeriod` 4 KiB, `StreamRepeatMaxBytes` 4, `StreamRepeatCheckBytes` 512 |
| 읽기 상한 | `StreamBodyLimit` 64 MiB, `ErrorBodyLimit` 8 KiB, `ErrorFrameLimit` 512 B, `JSONBodyLimit` 64 KiB. SSE 스트림에는 상한이 없으며, `StreamBodyLimit`은 스트리밍되지 않는 오디오 다운로드를 제한 |

## 관련 문서

- [스트리밍](/ko/core-concepts-streaming): 이벤트 소비와 스트림 오류 처리
