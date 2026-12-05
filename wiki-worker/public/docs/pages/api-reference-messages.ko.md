# 메시지 타입

요청 메시지, 도구, 응답 출력 타입의 필드입니다.

## 타입

| 타입 | 필드 |
|---|---|
| `Message` | `Role`, `Content` (`string` 또는 `[]ContentPart`), `ReasoningContent`, `ToolCalls`, `ToolCallID` |
| `ContentPart` | `Type` (`text` / `image_url`), `Text`, `ImageURL` |
| `ImageURL` | `URL` (data URI 허용), `Detail` |
| `Tool` / `ToolFunction` | `Type`, `Function{Name, Description, Parameters json.RawMessage}` |
| `ToolCall` | `ID`, `Type`, `Function` (`ToolCallFunction{Name, Arguments}`), `ThoughtSignature` |
| `Output` | `Choices`, `Usage`, `ServiceTier`, `Error` |
| `OutputChoices` | `Message`, `Delta`, `FinishReason` |
| `Usage` | `Input`, `Output`, `CacheCreate`, `CacheRead`; 사용자 정의 `UnmarshalJSON` |

## 관련 문서

- [도구 호출](/ko/core-concepts-tool-calls)
- [사용량 정규화](/ko/core-concepts-usage)
