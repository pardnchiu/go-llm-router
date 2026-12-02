package claudecode

import (
	"strings"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
	"github.com/pardnchiu/go-llm-router/core/oauth/binary/texttool"
)

type blockWriter struct {
	list []map[string]any
	text strings.Builder
}

func (w *blockWriter) WriteText(s string) {
	w.text.WriteString(s)
}

func (w *blockWriter) WriteImage(url string) {
	source := imageSource(url)
	if source == nil {
		w.text.WriteString("[image omitted: unsupported image URL]")
		return
	}
	w.flush()
	w.list = append(w.list, map[string]any{"type": "image", "source": source})
}

func (w *blockWriter) flush() {
	if w.text.Len() == 0 {
		return
	}
	w.list = append(w.list, map[string]any{"type": "text", "text": w.text.String()})
	w.text.Reset()
}

func (w *blockWriter) blocks() []map[string]any {
	w.flush()
	return w.list
}

func imageSource(url string) map[string]any {
	if rest, ok := strings.CutPrefix(url, "data:"); ok {
		meta, data, found := strings.Cut(rest, ",")
		mediaType, isBase64 := strings.CutSuffix(meta, ";base64")
		if !found || !isBase64 || !strings.HasPrefix(mediaType, "image/") || data == "" {
			return nil
		}
		return map[string]any{"type": "base64", "media_type": mediaType, "data": data}
	}
	if strings.HasPrefix(url, "https://") || strings.HasPrefix(url, "http://") {
		return map[string]any{"type": "url", "url": url}
	}
	return nil
}

func renderInitial(system string, toolDefs []llmrouter.Tool, messages []llmrouter.Message) []map[string]any {
	w := &blockWriter{}
	texttool.WriteInitial(w, system, toolDefs, messages)
	return w.blocks()
}

func renderMessages(messages []llmrouter.Message, idName map[string]string) []map[string]any {
	w := &blockWriter{}
	texttool.WriteMessages(w, messages, idName)
	return w.blocks()
}
