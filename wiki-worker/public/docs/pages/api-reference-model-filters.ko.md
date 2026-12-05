# 모델 필터 심볼

`Models` 필터링의 기반이 되는 타입과 분류 함수를 정리합니다.

## 심볼

| 심볼 | 시그니처 |
|---|---|
| `ModelFilter` | `struct{ TextOnly, STTOnly, TTSOnly, ImageOnly, DecisionOnly bool }` |
| `ModelInfo` | `struct{ ID string; Thinking bool; Efforts, Endpoints []string }` |
| `IsTextModel` / `IsSTTModel` / `IsTTSModel` / `IsImageModel` | `func(id string) bool` |
| `MatchModelFilter` | `func(id string, filter ModelFilter) bool`; 네 가지 표식 플래그를 검사하고 `DecisionOnly`는 무시합니다 |

## 목록 응답 타입

`Models`가 필터링 전에 디코딩하는 와이어 형태입니다.

| 타입 | 사용처 | 필드 |
|---|---|---|
| `Models` | `claude`, `openai`, `xai`, `grok`, `deepseek`, `nvidia`, `ollama-cloud`, `openrouter` | `Data[].ID` |
| `CopilotModels` | `copilot` | `Data[]`: `ID`, `ModelPickerEnabled`, `SupportedEndpoints`, `Capabilities.Type`, `Capabilities.Supports.ReasoningEffort`, `Policy.State` |
| `MistralModels` | `mistral` | `Data[]`: `ID`, `Capabilities.CompletionChat`, `Capabilities.Reasoning` |
| `GeminiModels` | `gemini` | `Models[]`: `Name`, `SupportedGenerationMethods`, `Thinking` |
| `CloudFlareModels` | `cloudflare` | `Result[]`: `Name`, `Task.Name` |

## 관련 문서

- [모델 필터](/ko/core-concepts-model-filters): 플래그 규칙과 공급자별 지원 현황
