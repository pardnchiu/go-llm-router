# 스트리밍

정규화된 이벤트 스트림으로 답변을 받는 방법과 스트림 실패가 보고되는 방식을 설명합니다.

## 답변 스트리밍

스트리밍(streaming)은 타입 단언으로 접근하는 선택적 기능입니다.

```go
streamAgent, ok := agent.(llmrouter.StreamAgent)
if !ok {
	log.Fatalf("%s does not support streaming", agent.Name())
}

events, err := streamAgent.SendStream(ctx, messages, nil, llmrouter.ReasoningHigh, llmrouter.ModeDefault)
if err != nil {
	log.Fatal(err)
}

for evt := range events {
	switch evt.Type {
	case llmrouter.StreamEventText:
		fmt.Print(evt.TextDelta)
	case llmrouter.StreamEventUsage:
		fmt.Printf("\n[usage] in=%d out=%d\n", evt.Usage.Input, evt.Usage.Output)
	case llmrouter.StreamEventError:
		log.Fatal(evt.Err)
	}
}
```

## 이벤트 타입

Chat Completions SSE와 Responses SSE는 모두 같은 이벤트 타입으로 정규화되므로, 호출자는 두 업스트림 형식을 구분할 필요가 없습니다.

```go
const (
	StreamEventText      StreamEventType = "text"
	StreamEventReasoning StreamEventType = "reasoning"
	StreamEventToolCall  StreamEventType = "tool_call"
	StreamEventUsage     StreamEventType = "usage"
	StreamEventDone      StreamEventType = "done"
	StreamEventError     StreamEventType = "error"
)
```

## 도구 호출 델타

`tool_call` 이벤트는 `Index`를 키로 하는 `ToolCallDelta`를 담습니다. 한 인덱스의 첫 이벤트에는 `ID`와 `Name`이 있고, 같은 인덱스의 이후 이벤트에는 `Arguments` 조각만 있으므로 `Index`별로 `Arguments`를 이어 붙이십시오. Gemini는 각 호출을 하나의 이벤트에 통째로 보내며 `ThoughtSignature`를 설정합니다. Responses 스트림에서 델타로 오지 않고 마지막 `response.output_item.done` 항목에만 들어 있는 인수는 그 시점에 한 번 내보내므로, 인덱스별 이어 붙이기로도 완전한 JSON을 얻을 수 있습니다. `claude` 요청은 모든 도구에 `eager_input_streaming`을 설정하므로, 전체 HTML 페이지 같은 큰 도구 인수도 서버가 버퍼링한 뒤 한꺼번에 오지 않고 연속된 델타로 도착합니다.

## 스트림 오류

스트림 열기에 실패하면 `SendStream`은 `Provider` / `Code` / `Body`를 담은 `*llmrouter.StreamError`를 반환합니다. 200이 아닌 상태는 `Code`와 `Body`를 채웁니다. `Content-Type`이 SSE가 아닌 200 응답은 `llmrouter.ErrStreamUnsupported`로도 unwrap되므로, 상태 코드에는 `errors.As`를, 기능 미지원에는 `errors.Is`를 모두 사용할 수 있습니다. `cloudflare`는 스트리밍이 없으며 `ErrStreamUnsupported`를 직접 감싼 오류를 반환합니다. 스트림이 열린 뒤의 실패(워치독 타임아웃, 디코딩할 수 없는 프레임, 업스트림 오류 프레임, 읽기 오류)는 하나의 `StreamEventError` 이벤트로 도착하고, 그 후 채널이 닫힙니다. 스트림 본문에는 크기 상한이 없으며, 오류에 인용되는 프레임은 512바이트로 잘립니다.

## 스트림 워치독

모든 SSE 응답은 스트리밍되는 동안 감시됩니다. 스트림이 열린 30초 후 프로브가 실행되고 이후 10초마다 실행되며, 프로브가 세 번 연속 실패하면 스트림이 종료됩니다.

| 조건 | 오류 |
|---|---|
| 바이트가 전혀 도착하지 않음 | `[Timeout] <label> stream: no data for 50s` |
| 프레임은 도착했지만 텍스트, 추론, 도구 호출 콘텐츠를 담은 것이 없음(예: `ping` 이벤트만 도착) | `[Timeout] <label> stream: data without parsable content for 50s` |
| 텍스트, 추론, 도구 인수의 최근 16 KiB가 4종류 이하의 바이트로만 이루어졌거나, 최대 4 KiB의 구간을 반복함(새 바이트 512개마다 검사) | `[Timeout] <label> stream: degenerate repetition in last 16384 bytes: "<last 128 bytes>"` |

세 가지 모두 `context.DeadlineExceeded`를 감싸므로, 호출자는 `errors.Is(err, context.DeadlineExceeded)`로 다른 타임아웃과 마찬가지로 재시도할 수 있습니다. 프로브는 파서가 본문 읽기에서 대기 중일 때만 실패로 집계되므로, 느린 소비자를 기다리는 시간으로는 발동하지 않으며, SSE keep-alive 주석(`:`로 시작하는 줄)도 스트림을 살려 둡니다.

Gemini는 추론하는 동안 몇 분씩 아무것도 보내지 않을 수 있으므로, 그 스트림은 `llmrouter.TimeoutWait`로 `llmrouter.SetIdleWindow`를 호출합니다. 첫 프로브는 10분 후에 실행되고, 무응답이 10분 20초 지속되면 스트림이 종료됩니다. 그래도 끊어진 연결은 더 빨리 감지됩니다. Gemini 클라이언트는 프레임이 없는 상태가 30초 지속되면 HTTP/2 ping을 보내고, 20초 안에 ack가 오지 않으면 연결을 끊기 때문입니다.

디코딩할 수 없는 프레임은 건너뛰며, 세 개가 연속되면 `[Upstream] <label> stream decode: 3 consecutive frames`로 스트림이 종료됩니다.

## 관련 문서

- [스트림 심볼](/ko/api-reference-streaming): `StreamEvent` 필드와 SSE 헬퍼
- [타임아웃과 제한](/ko/configuration-limits): 읽기 상한
