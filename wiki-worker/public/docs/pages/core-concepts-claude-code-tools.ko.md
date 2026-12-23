# Claude Code 도구 호출

두 CLI 모두 사용자의 도구를 네이티브로 노출하지 않으므로, `claude-code@`와 `agy@`가 `toolDefs`를 텍스트 프로토콜로 바꾸고 CLI 응답에서 도구 호출(tool call)을 다시 파싱하는 방식을 설명합니다. 둘 다 공유 패키지 `core/oauth/binary/texttool`을 사용합니다.

## 모델이 보는 내용

각 공급자는 `texttool`로 프롬프트를 구성합니다. `prompts/base.md`(`<system_prompt>` 블록을 따르고 일반 텍스트로 답할 것)에는 공급자가 자신의 네이티브 도구 문구로 채우는 `{.DEFAULT_TOOL}` 자리 표시자가 있으며, 도구가 있으면 `prompts/protocol.md`가 추가됩니다. `claude-code`는 "You have no native tools."로 채운 뒤 프롬프트를 `--system-prompt`로 전달하고, `agy`는 `search_web` 규칙으로 채운 뒤 프롬프트를 생성한 agent 파일에 기록합니다.

`toolDefs`가 비어 있지 않으면 프로세스는 도구 프롬프트로 시작하고, 첫 번째 턴에 `<tools>` 블록이 실립니다.

```text
<tools>
names: read_file, search_web, find_tools
find_tools: {"name":"find_tools","description":"...","parameters":{...}}
</tools>
```

도구 이름만 나열됩니다. 유일한 예외는 `find_tools`라는 이름의 도구로, 그 전체 정의가 포함되며, 프롬프트는 다른 도구를 호출하기 전에 `{"query": "select:NAME[,NAME]"}`(또는 키워드)로 `find_tools`를 호출해 스키마를 가져오라고 모델에 지시합니다. 도구를 몇 개 이상 전달한다면 요청된 스키마를 반환하는 `find_tools` 도구를 선언하십시오. 턴 사이에 도구 목록이 바뀌면 새 `<tools>` 블록이 전송되어 이전 블록을 대체합니다.

특정 도구를 `find_tools`를 거치지 않고 쓰게 하려면 `llmrouter.WithPreloadTools`로 이름을 지정합니다. 그 전체 정의가 `find_tools`와 나란히 들어갑니다:

```go
ctx = llmrouter.WithPreloadTools(ctx, []string{"read_file", "run_command"})
```

`toolDefs`에 없는 이름은 무시되며, 빈 목록이면 `ctx`는 바뀌지 않습니다.

이후 턴은 `<user>`, `<assistant>`, `<system>`, `<tool_result name="...">` 블록으로 도착하며, 이전 assistant의 도구 호출은 `<tool_call>` 줄로 재현됩니다. `texttool.WriteInitial`과 `texttool.WriteMessages`는 `Writer` 인터페이스(`WriteText`, `WriteImage`)를 통해 이 블록들을 렌더링하므로, 이미지를 보내는 방식은 각 공급자가 정합니다. `claude-code`는 이미지 블록으로 전달하고, `agy`는 텍스트로 바꿉니다.

프로토콜 프롬프트는 응답 안의 모든 블록이 쓰인 그대로 실행된다는 점도 모델에 알립니다. 같은 응답의 뒤쪽 텍스트로 호출을 철회하거나 정정할 수 없으므로, 실수는 해당 `<tool_result>`가 도착한 뒤에 고칩니다. 코드 펜스나 백틱 안의 블록은 텍스트로 표시될 뿐 실행되지 않습니다.

## agy의 네이티브 search_web

`agy`는 네이티브 도구 하나, `search_web`을 유지합니다. 프롬프트는 모델에게 `search_web`을 `<tool_call>` 블록 안이 아니라 네이티브로 호출하고, 모든 웹 검색에 사용하라고 지시합니다. `search_web`은 `<tools>`에 나열되거나 시스템 프롬프트에 언급된 모든 웹 검색 도구를 대체하며, 그런 도구는 `<tool_call>`로 호출되지 않습니다. 응답에 `<tool_call>` 블록도 필요하면 검색이 먼저 실행됩니다. `search_web` 호출은 사용자에게 보이지 않으며, 최종 텍스트와 사용자 자신의 도구 호출만 돌아옵니다.

## 허용되는 호출 형식

모델은 다음 형식으로 답하도록 지시받습니다.

```text
<tool_call name="read_file">{"path": "README.md"}</tool_call>
```

파서는 모델이 스스로 만들어 내는 형태도 받아들입니다.

| 형태 | 인수 |
|---|---|
| `<tool_call name="X">{json}</tool_call>` | JSON 본문을 그대로 사용(JSON 문자열 값 안의 이스케이프되지 않은 제어 문자 `< 0x20`은 직전에 `\`가 없으면 자동으로 `\uXXXX`로 이스케이프됨); 닫는 태그가 들어 있는 본문도 통째로 읽음; JSON 본문이 완결되고 바로 뒤가 응답의 끝이거나 다음 여는 태그이면 `</tool_call>`을 생략해도 됨 |
| `<parameter name="k">v</parameter>` 자식을 가진 `<invoke name="X">` | JSON 객체로 재구성; 각 값은 가능하면 JSON으로 디코딩하고, 아니면 문자열로 유지 |
| 매개변수를 가진 `<invoke_tool name="X">` | `invoke`와 동일 |
| `name`과 `arguments` 매개변수를 가진 `<invoke_tool>` | 이름과 인수를 해당 매개변수에서 읽음 |

네임스페이스 접두사가 붙은 태그(`<ns:invoke>`)와 `</parameter_name>` 닫는 태그도 허용됩니다. 여는 태그는 `name=` 앞의 임의의 공백(줄바꿈 포함)과 이름 뒤의 선택적 공백 및 `>` 대신 `:`를 쓰는 형태(예: `<tool_call name="X":{json}`)도 허용합니다. 이 태그들은 모두 JSON 본문이나 `<parameter>` 자식 중 어느 쪽이든 가질 수 있습니다.

## 호출로 간주되지 않는 경우

| 경우 | 결과 |
|---|---|
| 펜스 코드 블록이나 인라인 코드 안의 태그 | 텍스트로 유지 |
| `<tool_call name="x">{}</tool_call>` | 버림(호출이 아니라 자리 표시자) |
| 이름이 빈 호출 | 버림 |
| 빈 본문 | 인수가 `{}`가 됨 |
| 닫는 태그가 없는 태그(완결된 JSON 본문 바로 뒤가 응답의 끝이거나 다음 여는 태그인 경우 제외) | 그 태그와 뒤의 모든 텍스트를 텍스트로 유지 |

## 결과 Output

`texttool.ParseReply`는 응답을 `Output` 메시지로 바꿉니다. 파싱된 각 호출은 `Type: "function"`과 `call_` + 16진수 24자의 ID를 가진 `ToolCall`이 되고, `FinishReason`은 `tool_calls`입니다. 호출 블록 밖의 텍스트는 `Content`에 남습니다.

호출이 하나 이상 파싱되면 남은 텍스트를 조정합니다. 프로토콜 태그(남겨진 `</tool_call>`, 펜스 안이나 자체 닫힘 형태의 호출 블록)가 아직 들어 있으면 `Content`를 비우고, 빈 태그 쌍뿐이면 `Processing`으로 설정합니다. 텍스트도 호출도 없는 응답은 `texttool.ErrEmptyReply`를 반환하며, `claude: [Upstream] reply: neither an answer nor tool calls`(또는 `agy: ...`)로 감싸집니다.

## 관련 문서

- [Claude Code CLI](/ko/core-concepts-claude-code): 요구 사항과 프로세스 수명 주기
- [Antigravity CLI](/ko/core-concepts-agy): `agy`의 요구 사항과 프로세스 수명 주기
- [도구 호출](/ko/core-concepts-tool-calls): 공유되는 도구와 결과의 형태
