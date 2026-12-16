package texttool

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
)

var messagePrefixPattern = regexp.MustCompile(`\A\s*(?:sendAt|sender|channelId)\s*:[^\n]*(?:\n|\z)`)

type Writer interface {
	WriteText(s string)
	WriteImage(url string)
}

func SplitSystem(messages []llmrouter.Message) (string, []llmrouter.Message) {
	list := []string{}
	i := 0
	for ; i < len(messages) && messages[i].Role == "system"; i++ {
		list = append(list, ContentText(messages[i].Content))
	}
	return strings.Join(list, "\n\n"), messages[i:]
}

func SpecOf(system, effort string) string {
	sum := sha256.Sum256([]byte(effort + "\x00" + system))
	return hex.EncodeToString(sum[:])
}

func RenderTools(toolDefs []llmrouter.Tool, preload []string) string {
	if len(toolDefs) == 0 {
		return ""
	}
	names := make([]string, 0, len(toolDefs))
	schemas := []string{}
	for _, t := range toolDefs {
		name := t.Function.Name
		names = append(names, name)
		if name == "find_tools" || slices.Contains(preload, name) {
			raw, _ := json.Marshal(t.Function)
			schemas = append(schemas, name+": "+string(raw))
		}
	}
	text := "<tools>\nnames: " + strings.Join(names, ", ")
	for _, schema := range schemas {
		text += "\n" + schema
	}
	return text + "\n</tools>"
}

func Fingerprints(messages []llmrouter.Message) []string {
	list := make([]string, 0, len(messages))
	for _, m := range messages {
		list = append(list, Fingerprint(m))
	}
	return list
}

func Fingerprint(m llmrouter.Message) string {
	var sb strings.Builder
	sb.WriteString(m.Role)
	sb.WriteByte(0)
	if m.Role == "assistant" {
		for _, c := range m.ToolCalls {
			sb.WriteString(c.ID)
			sb.WriteByte(0)
			sb.WriteString(c.Function.Name)
			sb.WriteByte(0)
		}
	} else {
		sb.WriteString(m.ToolCallID)
		sb.WriteByte(0)
		sb.WriteString(ContentText(m.Content))
	}
	sum := sha256.Sum256([]byte(sb.String()))
	return hex.EncodeToString(sum[:])
}

func ToolNames(messages []llmrouter.Message) map[string]string {
	dic := map[string]string{}
	for _, m := range messages {
		for _, c := range m.ToolCalls {
			dic[c.ID] = c.Function.Name
		}
	}
	return dic
}

func AnswerIndex(messages []llmrouter.Message, answer string) int {
	if answer == "" {
		return -1
	}
	for i, m := range slices.Backward(messages) {
		if m.Role != "assistant" || len(m.ToolCalls) > 0 {
			continue
		}
		if i == len(messages)-1 || AnswerText(m.Content) != answer {
			return -1
		}
		return i
	}
	return -1
}

func AnswerText(content any) string {
	return strings.TrimSpace(messagePrefixPattern.ReplaceAllString(ContentText(content), ""))
}

func WriteInitial(w Writer, system string, tools string, messages []llmrouter.Message) {
	w.WriteText(fmt.Sprintf("<system_prompt>\n%s\n</system_prompt>\n\n", system))
	if tools != "" {
		w.WriteText(tools + "\n\n")
	}
	WriteMessages(w, messages, ToolNames(messages))
}

func WriteMessages(w Writer, messages []llmrouter.Message, idName map[string]string) {
	for i, m := range messages {
		if i > 0 {
			w.WriteText("\n\n")
		}
		switch m.Role {
		case "tool":
			w.WriteText(fmt.Sprintf("<tool_result name=%q>\n", idName[m.ToolCallID]))
			writeContent(w, m.Content)
			w.WriteText("\n</tool_result>")
		case "assistant":
			w.WriteText("<assistant>\n")
			if text := ContentText(m.Content); text != "" {
				w.WriteText(text + "\n")
			}
			for _, c := range m.ToolCalls {
				w.WriteText(fmt.Sprintf("<tool_call name=%q>%s</tool_call>\n", c.Function.Name, c.Function.Arguments))
			}
			w.WriteText("</assistant>")
		default:
			w.WriteText(fmt.Sprintf("<%s>\n", m.Role))
			writeContent(w, m.Content)
			w.WriteText(fmt.Sprintf("\n</%s>", m.Role))
		}
	}
}

func writeContent(w Writer, content any) {
	parts, ok := contentParts(content)
	if !ok {
		w.WriteText(ContentText(content))
		return
	}
	for i, p := range parts {
		if i > 0 {
			w.WriteText("\n")
		}
		switch {
		case p.Type == "text":
			w.WriteText(p.Text)
		case p.ImageURL != nil:
			w.WriteImage(p.ImageURL.URL)
		}
	}
}

func contentParts(content any) ([]llmrouter.ContentPart, bool) {
	switch v := content.(type) {
	case nil, string:
		return nil, false
	case []llmrouter.ContentPart:
		return v, true
	}
	raw, err := json.Marshal(content)
	if err != nil {
		return nil, false
	}
	var parts []llmrouter.ContentPart
	if json.Unmarshal(raw, &parts) != nil {
		return nil, false
	}
	return parts, true
}

func ContentText(content any) string {
	if s, ok := content.(string); ok {
		return s
	}
	if content == nil {
		return ""
	}
	parts, ok := contentParts(content)
	if !ok {
		raw, err := json.Marshal(content)
		if err != nil {
			return fmt.Sprint(content)
		}
		return string(raw)
	}
	list := make([]string, 0, len(parts))
	for _, p := range parts {
		switch {
		case p.Type == "text":
			list = append(list, p.Text)
		case p.ImageURL != nil:
			sum := sha256.Sum256([]byte(p.ImageURL.URL))
			list = append(list, "[image "+hex.EncodeToString(sum[:8])+"]")
		}
	}
	return strings.Join(list, "\n")
}
