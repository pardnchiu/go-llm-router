package agy

import (
	"strings"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
	"github.com/pardnchiu/go-llm-router/core/oauth/binary/texttool"
)

type textWriter struct {
	strings.Builder
}

func (w *textWriter) WriteText(s string) {
	w.WriteString(s)
}

func (w *textWriter) WriteImage(_ string) {
	w.WriteString("[image omitted: agy accepts text input only]")
}

func renderInitial(system string, toolDefs []llmrouter.Tool, messages []llmrouter.Message) string {
	w := &textWriter{}
	texttool.WriteInitial(w, system, toolDefs, messages)
	return w.String()
}

func renderMessages(messages []llmrouter.Message, idName map[string]string) string {
	w := &textWriter{}
	texttool.WriteMessages(w, messages, idName)
	return w.String()
}
