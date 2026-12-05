# Claude Code CLI

`claude-code@` 공급자(provider)가 로컬에 설치된 Claude Code CLI를 모델 백엔드로 구동하는 방식과, 대화마다 CLI 프로세스 하나를 유지하는 방식을 설명합니다.

## 요구 사항

`claude` 바이너리가 `PATH`에 있어야 하며 이미 로그인되어 있어야 합니다(`claude`를 한 번 실행하십시오). 이 공급자는 옵트인 방식입니다. `EnableBinary`가 `true`가 아니면 `router.New`가 실패하며, 이는 [`agy`](/ko/core-concepts-agy)가 사용하는 것과 같은 스위치입니다.

```go
agent, err := router.New(router.Config{
	Name:         "claude-code@sonnet",
	EnableBinary: true,
	StateDir:     filepath.Join(home, ".myapp", "sessions"),
})
```

| 필드 | 효과 |
|---|---|
| `Name` | `claude-code@<model>`; 모델은 그대로 `claude --model`에 전달됩니다 |
| `EnableBinary` | 필수; `false`이면 `[Denied] claudecode: New: EnableBinary is required`를 반환합니다 |
| `StateDir` | 선택; 프로세스가 재시작된 뒤에도 대화를 재개할 수 있게 합니다(아래 참조) |

`claudecode.CheckBinary()`는 실행 전에 CLI가 없음을 알려 주고, `claudecode.Is(name)`은 `provider@model` 이름이 이 공급자에 속하는지 판별합니다. 이 agent는 `Send`만 구현합니다. `SendStream`, `ReasoningLimits`, 이미지, 오디오는 지원하지 않으며 `Mode` 인수는 무시됩니다.

## 대화별 프로세스

모든 요청은 OS 임시 디렉터리에서 stream-JSON 모드로 `claude -p`를 실행하며, 내장 도구, MCP 서버, 프로젝트 설정은 비활성화됩니다(`--tools ""`, `--strict-mcp-config`, `--safe-mode`). 앞쪽의 `system` 메시지는 합쳐져 첫 번째 사용자 턴에 `<system_prompt>` 블록으로 전송됩니다. CLI 자체의 `--system-prompt`는 공유 `texttool` 기본 프롬프트로, `<system_prompt>` 블록을 따르고 일반 텍스트로 답하라는 내용과 "You have no native tools."를 담고 있습니다. `toolDefs`가 있으면 도구 프로토콜이 덧붙습니다([Claude Code 도구 호출](/ko/core-concepts-claude-code-tools) 참조).

| 컨텍스트 | 동작 |
|---|---|
| 세션 ID 없음 | `Send`마다 `--no-session-persistence`로 새 프로세스를 띄웁니다. 전체 기록을 보내고 이후 프로세스가 종료됩니다 |
| `WithSessionID` 설정 | 세션, 모델, 시스템 프롬프트, `toolDefs`가 비어 있지 않은지의 조합마다 장기 실행 프로세스 하나를 둡니다. 이후 호출은 이전 턴 이후 추가된 메시지만 보냅니다 |

호출자가 보내는 기록이 이미 보낸 내용으로 시작하는 동안 프로세스를 재사용합니다. 호출자가 앞쪽 기록을 다시 썼더라도 최신 답변을 유지했다면 그 답변 이후의 메시지만 보냅니다. 추론 수준이 바뀌거나 기록이 갈라지면 전체 기록으로 프로세스를 재시작합니다. 시스템 프롬프트가 바뀌거나 도구 있음/없음이 전환되면 별도의 프로세스가 선택되며, 그 프로세스는 전체 기록으로 시작합니다. 유휴 프로세스는 15분 후 중지됩니다.

## 프롬프트 캐시와 재개

`llmrouter.WithCacheTTL(ctx, "1h")`는 프로세스에 `CLAUDE_CODE_PROMPT_CACHE_TTL=1h`를 설정하며, 그 밖의 값이나 미지정 시에는 `5m`를 사용합니다. TTL을 바꾸면 프로세스가 재시작됩니다.

세션 ID, `1h` TTL, 비어 있지 않은 `StateDir`이 모두 있으면 대화가 영속화됩니다. 프로세스는 Claude Code 세션 ID를 받고, 그 상태가 `<StateDir>/<sessionID>/.claude_code/<slot>.json`에 기록됩니다. 프로그램이 재시작된 후 다음 호출은 기록을 다시 보내는 대신 `--resume`으로 그 세션을 재개합니다. 재개한 턴이 실패하면 전체 기록으로 한 번 새로 시작합니다. 살아 있는 다른 프로세스가 소유한 상태 파일은 무시되며, 실패한 턴은 파일을 삭제합니다.

## 추론과 출력 매핑

| `Reasoning` | `--effort` |
|---|---|
| `ReasoningMedium` | `medium` |
| `ReasoningHigh` | `high` |
| `ReasoningXHigh` | `xhigh` |
| `ReasoningMax` | `max` |
| 그 밖의 수준 | `low` |

CLI의 `result` 줄은 하나의 `Output` choice가 됩니다. `input_tokens`, `output_tokens`, `cache_read_input_tokens`, `cache_creation_input_tokens`가 각각 `Usage.Input`, `Output`, `CacheRead`, `CacheCreate`를 채웁니다. `is_error` 결과는 `api_error_status`를 상태 코드로 반환하고, 성공한 턴은 상태 코드 `0`을 반환합니다. 컨텍스트가 취소되면 프로세스를 종료하고 `ctx.Err()`를 반환합니다. base64 `data:image/...` URL이나 `http(s)` URL을 가진 이미지 파트는 이미지 블록으로 전달되며, 그 밖의 이미지 URL은 `[image omitted: unsupported image URL]`이라는 텍스트로 바뀝니다.

## 관련 문서

- [Claude Code 도구 호출](/ko/core-concepts-claude-code-tools): 네이티브 도구 지원 없이 도구가 동작하는 방식
- [세션 캐시 키](/ko/core-concepts-sessions): `WithSessionID`와 `WithCacheTTL`
- [Antigravity CLI](/ko/core-concepts-agy): CLI 기반의 다른 공급자
- [잔액과 할당량](/ko/configuration-quota): `claudecode.Usage` 구독 한도
