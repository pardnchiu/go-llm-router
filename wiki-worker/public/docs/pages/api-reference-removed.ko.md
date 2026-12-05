# 제거된 API

더 이상 존재하지 않는 내보낸(exported) 심볼과 이를 제거한 릴리스, 대신 사용할 항목을 정리합니다.

## v1.0.0

v1.0.0에서는 공급자 패키지를 인증 방식별로 재편하고, 세 개의 Grok 패키지를 `core/grok`으로 통합했으며, Grok 공급자 이름을 맞바꿨습니다(`grok@`는 이제 OAuth 구독, `xai@`는 API 키입니다. `grok-oauth@`는 더 이상 인식되지 않으며 라우터의 compat 폴백으로 넘어갑니다). 아래에서 이동한 패키지는 행에 따로 적혀 있지 않은 한 새 경로에서 동일한 내보내기를 유지합니다.

| 심볼 | 패키지 | 상태 | 마지막 존재 버전 | 대체 |
|---|---|---|---|---|
| `PROVIDER_GROK_OAUTH` | `core` | Removed in v1.0.0 | v0.10.5 | `llmrouter.PROVIDER_GROK` (`grok`, OAuth); API 키 공급자는 이제 `llmrouter.PROVIDER_XAI` (`xai`)입니다 |
| `Config.EnableClaude` | `core`, `core/router` | Removed in v1.0.0 (이름 변경) | v0.10.5 | `Config.EnableBinary`, `claude-code@`와 `agy@` 모두에 필요 |
| `New`, `Models`, `Usage`, `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/grokOauth` (패키지 `grokoauth`) | Removed in v1.0.0 | v0.10.5 | `core/grok`의 `Token`을 사용하는 `grok.New`, `grok.Models`, `grok.Usage` |
| `RequestImage` | `core/grok` | Removed in v1.0.0 | v0.10.5 | `(*grok.Agent).GenerateImage` |
| `ResponsesAPI`, `BuildBody`, `ParseSSEStream` | `core/xai` | Removed in v1.0.0 | v0.10.5 | 공개 대체 없음; `core/grok` 내부 구현 |
| `SupportsXSearch` | `core/xai` | Removed in v1.0.0 (이동) | v0.10.5 | `grok.SupportsXSearch` |
| `Content`, `Output`, `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/claude` | Removed in v1.0.0 (이동) | v0.10.5 | `core/api_key/claude`의 동일 심볼 |
| `ImageInput`, `ReadImageStream`, `Agent.Name`, `Agent.Send`, `Agent.SendStream`, `Agent.Speak`, `Agent.Transcribe` | `core/openai` | Removed in v1.0.0 (이동) | v0.10.5 | `core/api_key/openai`의 동일 심볼 |
| `Content`, `FunctionCall`, `FunctionResponse`, `InlineData`, `ModelInfos`, `Output`, `Part`, `Agent.Name`, `Agent.Send`, `Agent.SendStream`, `Agent.Speak`, `Agent.Transcribe` | `core/gemini` | Removed in v1.0.0 (이동) | v0.10.5 | `core/api_key/gemini`의 동일 심볼 |
| `VoiceReply` | `core/gemini/summary` | Removed in v1.0.0 (이동) | v0.10.5 | `core/api_key/gemini/summary`의 동일 심볼 |
| `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/deepseek` | Removed in v1.0.0 (이동) | v0.10.5 | `core/api_key/deepseek`의 동일 심볼 |
| `ModelInfos`, `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/mistral` | Removed in v1.0.0 (이동) | v0.10.5 | `core/api_key/mistral`의 동일 심볼 |
| `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/nvidia` | Removed in v1.0.0 (이동) | v0.10.5 | `core/api_key/nvidia`의 동일 심볼 |
| `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/cloudflare` | Removed in v1.0.0 (이동) | v0.10.5 | `core/api_key/cloudflare`의 동일 심볼 |
| `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/compat` | Removed in v1.0.0 (이동) | v0.10.5 | `core/api_key/compat`의 동일 심볼 |
| `Agent.Decide`, `Agent.Name` | `core/typesafe` | Removed in v1.0.0 (이동) | v0.10.5 | `core/api_key/typesafe`의 동일 심볼 |
| `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/ollamaCloud` | Removed in v1.0.0 (이동) | v0.10.5 | `core/api_key/ollamacloud`의 동일 심볼 |
| `Agent.Decide`, `Agent.Name`, `Agent.Send`, `Agent.SendStream`, `Agent.Speak`, `Agent.Transcribe` | `core/openRouter` | Removed in v1.0.0 (이동) | v0.10.5 | `core/api_key/openrouter`의 동일 심볼 |
| `CheckBinary`, `Is`, `Agent.Name`, `Agent.Send`, `limitedBuffer.String`, `limitedBuffer.Write` | `core/claudeCode` (패키지 `claudeCode`) | Removed in v1.0.0 (이동) | v0.10.5 | `core/oauth/binary/claudecode`(패키지 `claudecode`)의 동일 심볼; 텍스트 도구 호출 프로토콜은 `core/oauth/binary/texttool`에 있음 |
| `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/openaiCodex` (패키지 `openaicodex`) | Removed in v1.0.0 (이동) | v0.10.5 | `core/oauth/codex`(패키지 `codex`)의 동일 심볼 |
| `ModelInfos`, `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/copilot` | Removed in v1.0.0 (이동) | v0.10.5 | `core/oauth/copilot`의 동일 심볼 |
| `ConvertInput`, `ConvertOutput`, `ConvertTools`, `Output`, `ToolCall` | `core/copilot/response` (패키지 `copilotResponse`) | Removed in v1.0.0 (이동) | v0.10.5 | `core/oauth/copilot/response`(패키지 `response`, 별칭 `oauthcopilotresponse`)의 동일 심볼 |
| `ClearToken`, `DeviceCode`, `EnsureFresh`, `HasToken`, `Load`, `Login`, `LoginWithCallback`, `LoginWithDeviceCode` | `core/oauth/codex` (패키지 `oauthCodex`) | Removed in v1.0.0 (이동) | v0.10.5 | `core/oauth/login/codex`(패키지 `codex`, 별칭 `oauthlogincodex`)의 동일 심볼 |
| `ClearToken`, `DeviceCode`, `EnsureFreshSession`, `GopilotAccessToken`, `HasToken`, `Load`, `LoginWithCallback` | `core/oauth/copilot` (패키지 `oauthCopilot`) | Removed in v1.0.0 (이동) | v0.10.5 | `core/oauth/login/copilot`(패키지 `copilot`, 별칭 `oauthlogincopilot`)의 동일 심볼 |
| `ClearToken`, `EnsureFresh`, `HasToken`, `Load`, `LoginWithCallback`, `Submit` | `core/oauth/grok` (패키지 `oauthGrok`) | Removed in v1.0.0 (이동) | v0.10.5 | `core/oauth/login/grok`(패키지 `grok`, 별칭 `oauthlogingrok`)의 동일 심볼 |

## v0.9.3

| 심볼 | 패키지 | 상태 | 마지막 존재 버전 | 대체 |
|---|---|---|---|---|
| `Usage` | `core/ollamaCloud` | Removed in v0.9.3 | v0.9.2 | 공개 대체 없음; Ollama Cloud는 2026-08-31 요금 변경 이후 한도 대신 지출액을 보고함 |

## v0.9.0

v0.9.0에서는 공급자 이름을 `core`의 공유 상수로 옮겼습니다. `Name()`의 출력은 바뀌지 않았습니다.

| 심볼 | 패키지 | 상태 | 마지막 존재 버전 | 대체 |
|---|---|---|---|---|
| `Prefix` | `core/claude` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_CLAUDE + "@"` |
| `Prefix` | `core/cloudflare` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_CLOUDFLARE + "@"` |
| `Prefix` | `core/copilot` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_COPILOT + "@"` |
| `Prefix` | `core/deepseek` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_DEEPSEEK + "@"` |
| `Prefix` | `core/gemini` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_GEMINI + "@"` |
| `Prefix` | `core/grok` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_GROK + "@"` |
| `Prefix` | `core/grokOauth` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_GROK_OAUTH + "@"` |
| `Prefix` | `core/mistral` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_MISTRAL + "@"` |
| `Prefix` | `core/nvidia` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_NVIDIA + "@"` |
| `Prefix` | `core/ollamaCloud` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_OLLAMA_CLOUD + "@"` |
| `Prefix` | `core/openRouter` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_OPENROUTER + "@"` |
| `Prefix` | `core/openai` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_OPENAI + "@"` |
| `Prefix` | `core/openaiCodex` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_CODEX + "@"` |

## v0.5.3

| 심볼 | 패키지 | 상태 | 마지막 존재 버전 | 대체 |
|---|---|---|---|---|
| `ImageOptions` | `core/openaiCodex` | Removed in v0.5.3 | v0.5.2 | `ImageAgent.GenerateImage`를 통한 `llmrouter.ImageOptions`, 모든 이미지 공급자가 공유 |

## v0.3.0

v0.3.0에서는 문자열 추론 수준을 타입이 있는 `llmrouter.Reasoning`으로 대체했으며, 문자열 헬퍼도 함께 제거되었습니다.

| 심볼 | 패키지 | 상태 | 마지막 존재 버전 | 대체 |
|---|---|---|---|---|
| `ReasoningDisabled` | `core` | Removed in v0.3.0 | v0.2.0 | `ReasoningNone`과 비교 |
| `ClampReasoningLevel` | `core` | Removed in v0.3.0 | v0.2.0 | `ClampReasoning` |
| `FloorReasoningLevel` | `core` | Removed in v0.3.0 | v0.2.0 | `ClampReasoning` |
| `MinReasoningLevel` | `core` | Removed in v0.3.0 | v0.2.0 | `ReasoningAgent.ReasoningLimits` (하한) |
| `MaxReasoningLevel` | `core` | Removed in v0.3.0 | v0.2.0 | `ReasoningAgent.ReasoningLimits` (상한) |
| `SupportReasoningEffort` | `core` | Removed in v0.3.0 | v0.2.0 | `ReasoningAgent` 타입 단언 |
| `SupportsReasoningSwitch` | `core` | Removed in v0.3.0 | v0.2.0 | `ReasoningAgent` 타입 단언 |
| `GetThinkingType` | `core` | Removed in v0.3.0 | v0.2.0 | 공개 대체 없음; 각 어댑터가 내부에서 `Reasoning`을 매핑 |
| `GetThinkingConfig` | `core` | Removed in v0.3.0 | v0.2.0 | 공개 대체 없음; 각 어댑터가 내부에서 `Reasoning`을 매핑 |
| `ThinkingBudget` | `core` | Removed in v0.3.0 | v0.2.0 | 공개 대체 없음; 각 어댑터가 내부에서 `Reasoning`을 매핑 |
| `RateLimitCooldown` | `core` | Removed in v0.3.0 | v0.2.0 | 공개 대체 없음 |

## 관련 문서

- [추론 수준](/ko/core-concepts-reasoning)
- [릴리스 노트](/released/)
