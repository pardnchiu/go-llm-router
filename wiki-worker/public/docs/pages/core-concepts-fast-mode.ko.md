# Fast 모드

`ModeFast`가 각 공급사의 priority tier에 어떻게 매핑되는지, 그리고 조용한 다운그레이드를 어떻게 드러내는지 설명합니다.

## 지원 여부 확인

지원 여부는 모델 세대에 따라 다르므로 보내기 전에 확인하십시오.

```go
mode := llmrouter.ModeDefault
if llmrouter.SupportFast("claude", "claude-opus-5") {
	mode = llmrouter.ModeFast
}
```

## 공급사별 매핑

어댑터는 해당 모델에 대해 `SupportFast`가 true일 때만 `ModeFast`를 적용하며, 그렇지 않으면 요청은 기본 tier로 전송됩니다.

| 공급자 | 요청 변경 사항 | `SupportFast`가 true인 대상 |
|---|---|---|
| `claude` | `"speed": "fast"`와 `anthropic-beta: fast-mode-2026-02-01` | `opus-5` 또는 `opus-4-8`을 포함하는 모델 |
| `openai` | `service_tier: "priority"` | GPT 5.4 이상(codex 모델은 5.3부터), `-pro`와 `-nano` 제외 |
| `xai`, `grok` | `service_tier: "priority"` | `imagine` 모델을 제외한 모든 모델 |
| `openrouter` | `service_tier: "priority"` | 해당 공급사 규칙을 통과하는 `openai/`, `google/`, `x-ai/` 모델 |

`SupportFast("gemini", ...)`는 `gemini-3.5-flash`, `gemini-3.1-flash-lite`, `gemini-3.1-pro`, `gemini-3-flash`, `gemini-2.5-pro`, `gemini-2.5-flash` 접두사에 대해 true를 반환하지만, 이를 실제로 반영하는 것은 `openrouter`뿐입니다. `gemini` 어댑터는 표에 없는 다른 모든 공급자와 마찬가지로 `Mode`를 무시합니다.

## 다운그레이드 경고

fast 요청 후 어댑터는 실제로 제공된 tier(`service_tier` 또는 Claude의 `usage.speed`)를 `WarnFastDowngrade`에 전달합니다. 그 값이 비어 있지 않고 `fast`나 `priority`도 아니면 경고를 기록합니다. fast로 과금되었지만 조용히 다운그레이드된 요청은 비용과 지연 시간 모두를 설명할 수 없게 만들기 때문입니다.

## 관련 문서

- [추론 수준](/ko/core-concepts-reasoning)
- [추론과 모드 심볼](/ko/api-reference-reasoning): 시그니처
