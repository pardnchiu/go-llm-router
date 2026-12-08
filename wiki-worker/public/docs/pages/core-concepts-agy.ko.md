# Antigravity CLI

`agy@` 공급자(provider)가 로컬에 설치된 Antigravity CLI를 모델 백엔드로 구동하는 방식과, 대화마다 CLI 프로세스 하나를 유지하는 방식을 설명합니다.

## 요구 사항

`agy` 바이너리가 `PATH`에 있어야 하며 이미 로그인되어 있어야 합니다(`agy`를 한 번 실행하십시오). 이 공급자는 옵트인 방식입니다. `EnableBinary`가 `true`가 아니면 `router.New`가 실패하며, 이는 `claude-code`가 사용하는 것과 같은 스위치입니다.

```go
agent, err := router.New(router.Config{
	Name:         "agy@gemini-4-hydrogen",
	EnableBinary: true,
	StateDir:     filepath.Join(home, ".myapp", "sessions"),
})
```

| 필드 | 효과 |
|---|---|
| `Name` | `agy@<model>`; 모델은 그대로 `agy --model`에 전달됩니다. `agy.Models`의 기본 ID를 사용하고 effort는 추론 수준이 고르도록 하십시오(아래 참조) |
| `EnableBinary` | 필수; `false`이면 `[Denied] agy: New: EnableBinary is required`를 반환합니다 |
| `StateDir` | 선택; 프로세스가 재시작된 뒤에도 대화를 재개할 수 있게 합니다(아래 참조) |

`agy.CheckBinary()`는 실행 전에 CLI가 없음을 알려 주고(`[Not found] agy: CLI not in PATH ...`), `agy.Is(name)`은 `provider@model` 이름이 이 공급자에 속하는지 판별합니다. 이 agent는 `Send`만 구현합니다. `SendStream`, `ReasoningLimits`, 이미지, 오디오는 지원하지 않으며, `Mode` 인수는 무시되고, 반환되는 상태 코드는 항상 `0`입니다.

## 대화별 프로세스

모든 프로세스는 OS 임시 디렉터리 아래에 생성된 작업 공간(`go-llm-router-agy/<hash>/`)에서 `agy --agent <name> --input-format stream-json --output-format stream-json --disable-slash-commands --model <model>`을 실행합니다. 작업 공간에는 두 개의 사용자 지정 agent인 `.agents/agents/go-llm-router-plain.md`와 `.agents/agents/go-llm-router-tool.md`가 있으며, `toolDefs`가 비어 있지 않으면 `go-llm-router-tool`이 사용됩니다. 두 agent 모두 `excludeDefaultComponents: true`를 설정하고, 사용자 정의나 MCP 서버를 상속하지 않으며, CLI의 네이티브 도구인 `search_web`만 노출합니다. `--disable-slash-commands` 덕분에 `/`로 시작하는 사용자 텍스트는 CLI 명령으로 실행되지 않고 텍스트로 모델에 전달됩니다. 앞쪽의 `system` 메시지는 합쳐져 첫 번째 사용자 턴에 `<system_prompt>` 블록으로 전송됩니다.

| 컨텍스트 | 동작 |
|---|---|
| 세션 ID 없음 | `Send`마다 새 프로세스를 띄웁니다. 전체 기록을 보낸 뒤 프로세스가 종료되고 대화는 삭제됩니다 |
| `WithSessionID` 설정 | 세션, 모델, 시스템 프롬프트, `toolDefs`가 비어 있지 않은지의 조합마다 장기 실행 프로세스 하나를 둡니다. 이후 호출은 이전 턴 이후 추가된 메시지만 보냅니다 |

재사용 규칙은 `claude-code`와 같습니다. 호출자가 보내는 기록이 이미 보낸 내용으로 시작하는 동안 프로세스를 재사용하며, 앞쪽 기록이 다시 쓰인 경우에도 최신 답변이 남아 있으면 재사용하고 그 답변 이후의 메시지만 보냅니다. 추론 수준이 바뀌거나 기록이 갈라지면 전체 기록으로 새 대화를 시작합니다. 유휴 프로세스는 15분 후 중지됩니다.

## 재개와 정리

세션 ID와 비어 있지 않은 `StateDir`이 있으면 대화가 영속화됩니다. CLI의 대화 ID와 전송한 기록의 지문이 `<StateDir>/<sessionID>/.agy/<slot>.json`에 기록됩니다. 프로그램이 재시작된 후 다음 호출은 기록을 다시 보내는 대신 `--conversation <id>`로 `agy`를 시작합니다. 재개한 턴이 실패하면 전체 기록으로 한 번 새로 시작합니다. 살아 있는 다른 프로세스가 소유한 상태 파일은 무시됩니다. `WithCacheTTL`은 읽지 않으며, 영속화 여부는 `StateDir`에만 달려 있습니다.

대화를 닫을 때는 `agy conversations clean --yes <id>`를 실행한 뒤 `~/.gemini/antigravity-cli/brain/<id>`를 삭제합니다. `clean`이 이 디렉터리(사고 텍스트를 포함한 대화 기록이 들어 있음)를 남겨 두기 때문입니다. 대화 닫기는 세션 없는 `Send` 이후, 새 대화가 이전 대화를 대체할 때, 턴이 실패했을 때(상태 파일도 삭제), 그리고 `StateDir` 없이 유휴 프로세스를 회수할 때 일어납니다. `StateDir`이 있으면 회수 시 프로세스만 중지하므로 대화를 계속 재개할 수 있습니다.

## 추론과 출력 매핑

추론 수준이 목표 effort를 고르고, 그다음 모델이 `agy models`에 게시한 effort 중 가장 가까운 값이 `--effort`로 전송됩니다(`-low` ... `-max`로 끝나는 ID는 기본 ID 아래로 묶입니다). 목표 이하에서 게시된 가장 높은 effort를 쓰며, 그런 값이 없으면 가장 낮은 effort를 씁니다. effort 변형이 없는 모델에는 `--effort` 플래그를 붙이지 않습니다.

| `Reasoning` | 목표 effort |
|---|---|
| `ReasoningMedium` | `medium` |
| `ReasoningHigh` | `high` |
| `ReasoningXHigh` | `xhigh` |
| `ReasoningMax` | `max` |
| 그 밖의 수준 | `low` |

CLI의 `result` 이벤트는 하나의 `Output` choice가 됩니다. 상태가 `SUCCESS`가 아니면 `[Upstream] agy: status <status>: <error>`를 반환합니다. 사용량(usage)은 이번 턴에서 상태가 `DONE`인 모든 `step_update` 이벤트의 합계입니다. `input_tokens`, `output_tokens`, `cache_read_tokens`가 각각 `Usage.Input`, `Output`, `CacheRead`를 채우고 `CacheCreate`는 `0`으로 남습니다. `result` 이벤트 자체의 사용량은 대화 전체의 누적값이므로 사용하지 않습니다. `output_tokens`에는 이미 사고 토큰이 포함되어 있으며, CLI가 사고 텍스트를 내보내지 않으므로 추론 콘텐츠는 없습니다. 컨텍스트가 취소되면 프로세스를 종료하고 `[Canceled] agy: turn: ...`을 반환합니다. CLI는 텍스트만 받으므로 모든 이미지 파트는 `[image omitted: agy accepts text input only]`라는 텍스트로 바뀝니다.

## 모델과 할당량

`agy.Models(ctx, config)`는 프로그램당 한 번 `agy models`를 실행하고 effort 접미사를 제거한 기본 모델 ID를 반환합니다. `agy.Usage(ctx, config)`는 `agy -p /usage`를 실행하고 `config.Model`의 할당량 그룹에 대한 5시간 및 주간 잔여 비율을 반환합니다. `gemini`로 시작하는 ID는 `Gemini Models`를, 그 밖의 ID는 `Claude and GPT models`를 읽습니다. `Model`이 비어 있으면 `[Invalid]` 오류를 반환합니다.

## ACP가 아니라 stream-json을 쓰는 이유

`agy`는 Agent Client Protocol 서버(`agy acp`)도 제공하지만, 이 공급자는 의도적으로 헤드리스 stream-json 모드를 구동합니다.

- **일관성**: `claude-code`와 같은 구성(세션당 stream-json 프로세스 하나, 공유 `texttool` 프로토콜, `Send`만 구현)을 유지하므로 두 CLI 공급자를 하나의 패턴으로 개발하고 유지보수할 수 있습니다. Claude Code에는 네이티브 ACP가 없습니다.
- **ACP 추가 기능을 쓸 곳이 없음**: ACP의 주된 추가 기능은 사고 텍스트 스트리밍(`agent_thought_chunk`)인데, CLI 공급자가 `SendStream`을 노출하지 않는 한 이를 보낼 곳이 없습니다. ACP로의 전환은 그 상황이 바뀔 때에만 다시 검토할 가치가 있습니다.

## 관련 문서

- [Claude Code 도구 호출](/ko/core-concepts-claude-code-tools): 공유 텍스트 도구 프로토콜과 네이티브 `search_web` 규칙
- [Claude Code CLI](/ko/core-concepts-claude-code): CLI 기반의 다른 공급자
- [세션 캐시 키](/ko/core-concepts-sessions): `WithSessionID`
- [잔액과 할당량](/ko/configuration-quota): `agy.Usage` 구독 한도
