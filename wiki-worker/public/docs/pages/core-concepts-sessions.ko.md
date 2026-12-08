# 세션 캐시 키

context에 첨부한 세션 ID가 공급자별 프롬프트 캐시 키(cache key) 또는 session-affinity 헤더로 바뀌는 방식을 설명합니다.

## 세션 첨부

```go
ctx = llmrouter.WithSessionID(ctx, conversationID)
out, code, err := agent.Send(ctx, messages, nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

`WithSessionID`는 ID의 공백을 제거하고, 비어 있으면 context를 그대로 반환하므로 설정되지 않은 ID를 전달해도 안전합니다. `SessionID(ctx)`는 그 값을 다시 읽으며, nil context에서는 `""`를 반환합니다.

## 파생 키

어댑터는 원본 ID를 보내지 않습니다. `SessionUUID(ctx)`는 ID를 SHA-256으로 해시하고, 앞쪽 128비트를 UUID 형태의 문자열(version nibble `8`, variant nibble `a`)로 만듭니다. 따라서 같은 대화는 매 요청에서 같은 키에 매핑되며, 호출자 고유의 식별자는 프로세스 밖으로 나가지 않습니다.

## 공급자별 매핑

| 공급자 | 키가 들어가는 위치 | 적용 대상 |
|---|---|---|
| `openai` | body `prompt_cache_key` | Chat Completions와 Responses, `Send`와 `SendStream` |
| `codex` | 헤더 `session_id`와 body `prompt_cache_key` | `Send`와 `SendStream` |
| `xai`, `grok` | body `prompt_cache_key`(`core/grok`이 생성) | `Send`와 `SendStream` |
| `cloudflare` | 헤더 `x-session-affinity` | `Send`(스트리밍 미지원) |
| `claude-code` | 전송하지 않음. 해당 대화의 장기 실행 CLI 프로세스를 선택 | `Send`([Claude Code CLI](/ko/core-concepts-claude-code) 참고) |
| `agy` | 전송하지 않음. 해당 대화의 장기 실행 CLI 프로세스를 선택 | `Send`([Antigravity CLI](/ko/core-concepts-agy) 참고) |
| 그 외 모든 공급자 | 무시 | — |

## 캐시 TTL

```go
ctx = llmrouter.WithCacheTTL(ctx, "1h")
```

`WithCacheTTL`도 같은 방식으로 프롬프트 캐시 TTL을 첨부합니다. 값의 공백을 제거하고, 비어 있으면 context를 그대로 반환하며, `CacheTTL(ctx)`로 다시 읽습니다. 이 값을 읽는 것은 `claude-code`뿐입니다: `1h`는 CLI의 1시간 프롬프트 캐시를 설정하고, `StateDir`가 있으면 세션을 영속화합니다. 그 외 값은 기본 5분을 사용합니다. `agy`는 이 값을 무시하고 `StateDir`가 설정되어 있으면 항상 영속화합니다.

## 관련 문서

- [사용량 정규화](/ko/core-concepts-usage): 캐시 적중은 `CacheRead`로 나타남
- [헬퍼 함수](/ko/api-reference-helpers#세션): 함수 시그니처
