# 도구 호출

모든 공급자에서 도구를 선언하고 도구 결과를 반환하는 방법을 설명합니다.

## 도구 선언

도구 정의는 OpenAI 형식을 따르며, `Parameters`가 `json.RawMessage`이므로 JSON Schema를 그대로 넣을 수 있습니다.

```go
tools := []llmrouter.Tool{{
	Type: "function",
	Function: llmrouter.ToolFunction{
		Name:        "get_weather",
		Description: "Get the current weather for a city",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`),
	},
}}
```

## 결과 반환

결과는 `Role: "tool"`과 `ToolCallID`로 돌려보내며, `ToolCallID`는 assistant 턴의 `ToolCall.ID`를 변경 없이 그대로 전달한 값입니다. Gemini에는 자체 호출 ID가 없으므로 어댑터(adapter)가 `ToolCall.ID`를 함수 이름으로 설정하고, `ToolCallID`를 `functionResponse`의 name으로 보냅니다. Gemini는 추가로 `ToolCall.ThoughtSignature`를 붙이며, 이 값은 **그대로 다시 보내야** 합니다. 그렇지 않으면 다음 턴이 거부됩니다. Gemini는 각 호출의 인수를 `Arguments`에서 다시 만듭니다. `Arguments` 또는 도구의 `Parameters`가 올바른 JSON이 아니면 `Send` / `SendStream`은 요청을 보내기 전에 `[Invalid] gemini: tool call ... arguments` / `tool ... parameters`를 반환하며, 빈 값은 그대로 통과합니다.

## 서버 측 도구: X 검색

`x_search`는 xAI 측에서 실행되는 도구입니다. 한 번의 요청 동안 Grok은 키워드나 의미로 X를 검색하고, 사용자를 조회하고, 스레드 전체를 읽은 뒤 찾은 내용으로 답변합니다. 호출자의 코드는 이 도구를 실행하지 않으며, 이에 대한 도구 호출도 보지 않습니다.

| 항목 | 동작 |
|---|---|
| 공급자 | `xai`(API 키)와 `grok`(OAuth) |
| 모델 | 모든 `grok-*` 채팅 모델. `imagine` 이미지 및 동영상 모델은 제외(`grok.SupportsXSearch`) |
| 첨부 조건 | 요청에 함수 도구가 하나 이상 선언된 경우에만. 도구가 없는 요청에는 첨부하지 않음 |
| 받는 내용 | 최종 답변 텍스트와 호출자 자신의 함수 호출. 검색 단계는 `custom_tool_call` 항목으로 도착하며 `Send`와 `SendStream` 모두 이를 버림 |
| 비용 | xAI는 검색마다 토큰과 별도로 과금하며, 질문 하나가 여러 번의 검색을 유발할 수 있음. 테스트 질문 하나가 모델에 따라 3~27회 검색을 수행함 |
| 끄는 방법 | 아직 옵션이 없음. 도구 없이 요청을 보내거나 Grok 이외의 공급자를 사용 |

```go
agent, _ := router.New(router.Config{
	Name:   "xai@grok-4.3",
	APIKey: os.Getenv("XAI_API_KEY"),
})
out, _, _ := agent.Send(ctx, []llmrouter.Message{
	{Role: "user", Content: "What did @xai post this week?"},
}, tools, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

`tools`는 위의 `get_weather` 예제처럼 비어 있지 않은 함수 도구 목록이면 무엇이든 됩니다. 이 목록이 있다는 사실이 `x_search`를 첨부하는 조건입니다.

## 네이티브 도구: agy의 search_web

`search_web`은 `agy` CLI의 네이티브 도구입니다. `toolDefs`가 있든 없든 모든 `agy@` 에이전트가 호출할 수 있으며, CLI 안에서 실행되므로 여러분의 코드가 실행하지도, 그 호출을 받지도 않습니다.

| 항목 | 동작 |
|---|---|
| 공급자 | `agy`만 |
| 사용 가능 조건 | 항상 사용 가능. 도구가 없는 에이전트와 있는 에이전트 모두 `search_web`을 선언 |
| 사용되는 경우 | 모든 웹 검색, 그리고 `toolDefs`의 어떤 도구도 제공하지 않는 최신 정보나 외부 정보가 필요한 답변 |
| 직접 만든 검색 도구 | `toolDefs`에 있거나 시스템 프롬프트에서 언급된 웹 검색 도구는 `search_web`으로 대체되며 `ToolCall`로 반환되지 않음 |
| 순서 | 같은 답변에서 여러분의 도구도 호출하면 검색을 먼저 끝냄 |
| 받는 내용 | 최종 텍스트와 여러분 자신의 도구 호출. `search_web` 단계는 반환되지 않음 |
| 끄는 방법 | 옵션 없음. `agy` 이외의 공급자를 사용 |

## CLI 공급자

`claude-code`와 `agy`는 동일한 `Tool` 정의를 받고 동일한 `ToolCall` 형식을 반환하지만, CLI는 이를 네이티브 도구로 보지 않습니다. 도구는 텍스트 프로토콜로 렌더링되고, 응답에서 다시 파싱됩니다. [Claude Code 도구 호출](/ko/core-concepts-claude-code-tools)을 참고하십시오.

## 관련 문서

- [메시지 타입](/ko/api-reference-messages): `Tool`, `ToolCall`, `ToolCallFunction` 필드
- [스트리밍](/ko/core-concepts-streaming): `tool_call` 이벤트로 도착하는 도구 호출
