package deepseek

import (
	llmrouter "github.com/pardnchiu/go-llm-router/core"
)

func (a *Agent) ReasoningLimits() (llmrouter.Reasoning, llmrouter.Reasoning) {
	return llmrouter.ReasoningNone, llmrouter.ReasoningMax
}

func (a *Agent) effort(reasoning llmrouter.Reasoning) string {
	low, high := a.ReasoningLimits()
	return llmrouter.ClampReasoning(reasoning, low, high, label, a.model).String()
}
