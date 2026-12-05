# 타임아웃과 제한

라이브러리가 적용하는 요청 타임아웃(timeout)과 응답 읽기 상한을 정리합니다.

## 값

| 항목 | 값 | 출처 |
|---|---|---|
| 요청 타임아웃 | 15분 | `llmrouter.TimeoutHTTPLong`, `NewHTTPClient` / `NewStreamHTTPClient` 경유 |
| 응답 헤더 타임아웃 | 15초 | `llmrouter.TimeoutHTTPShort`, `NewStreamHTTPClient` 경유(`codex`, `grok` / `xai`, Codex / Grok OAuth 요청) |
| 모델 목록 / 사용량 조회 타임아웃 | 15초 | HTTP 기반 각 `Models` / `Usage` 내부의 `llmrouter.TimeoutHTTPShort`; `claudecode`와 `agy`는 자체 타임아웃 없이 CLI를 실행 |
| 스트림 유휴 / 반복 워치독 | 프로브 3회 실패, 첫 프로브 30초 후 이후 10초마다(총 50초); Gemini는 10분 후 첫 프로브 | `llmrouter.WatchIdle` / `SetIdleWindow`, [스트리밍](/ko/core-concepts-streaming#스트림-워치독) 참조 |
| Device code 로그인 대기 | 최대 10분, 서버가 간격을 지정하지 않으면 5초마다 폴링 | `llmrouter.TimeoutWait` / `IntervalBackoff`, [OAuth 토큰](/ko/configuration-oauth#로컬-브라우저-없이-로그인) 참조 |
| Gemini 음성 요약 | 5분 | `summary.VoiceReply` |
| 비스트리밍 오디오 본문 상한 | 64 MiB; SSE 스트림은 상한 없음 | `llmrouter.StreamBodyLimit` |
| 오류 본문 상한 | 8 KiB | `llmrouter.ErrorBodyLimit` |

## 관련 문서

- [스트림 심볼](/ko/api-reference-streaming): 모든 읽기 상한 상수
