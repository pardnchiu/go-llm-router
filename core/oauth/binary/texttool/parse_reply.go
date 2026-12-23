package texttool

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
	go_pkg_utils "github.com/pardnchiu/go-pkg/utils"
)

const placeholderText = "Processing"

var ErrEmptyReply = errors.New("[Upstream] reply: neither an answer nor tool calls")

var (
	// * sonnet/opus origin
	// * 1. <tool_call name=[tool name]>[tool arguments]</tool_call>
	// * 2. <invoke name=[tool name]>
	// *      <parameter name=[parameter name]>[parameter value]</parameter>
	// *    </invoke>
	// * no tool call
	// * <tool_call name="x">{}</tool_call> => json parse is no key or name is x then skip
	// * haiku discovered 2026/10/09
	// * 1. <invoke_tool name=[tool name]>
	// *      <parameter name=[parameter name]>[parameter value]</parameter>
	// *    </invoke_tool>
	// * 2. <invoke_tool>
	// *      <parameter name="name">[tool name]</parameter>
	// *      <parameter name="arguments">[tool arguments]</parameter>
	// *    </invoke_tool>
	// * not on rule discovered 2026/10/09
	// * </parameter_name> for close not with </parameter>
	toolCallOpenPattern  = regexp.MustCompile(`<(?:(?:tool_call|(?:[a-z]+:)?invoke(?:_tool)?)\s+name="([^"]+)"\s*[>:]|invoke_tool>)`)
	toolCallClosePattern = regexp.MustCompile(`</(?:tool_call|(?:[a-z]+:)?invoke(?:_tool)?)>`)
	parameterPattern     = regexp.MustCompile(`(?s)<(?:[a-z]+:)?parameter name="([^"]+)">(.*?)</(?:[a-z]+:)?parameter(?:_name)?>`)
	emptyTagsPattern     = regexp.MustCompile(`^(?:\s*<[A-Za-z_:]+>\s*</[A-Za-z_:]+>\s*)+$`)
	protocolTagPattern   = regexp.MustCompile(`</?(?:tool_call|(?:[a-z]+:)?invoke(?:_tool)?)\b`)
)

type toolCallBlock struct {
	name string
	body string
}

func ParseReply(text string) (llmrouter.Message, string, error) {
	rest, blocks := splitToolCalls(text)
	message := llmrouter.Message{
		Role:    "assistant",
		Content: strings.TrimSpace(rest),
	}
	placeholder := emptyTagsPattern.MatchString(message.Content.(string))
	if placeholder {
		message.Content = ""
	}
	addCall := func(name, args string) {
		if name = strings.TrimSpace(name); name == "" {
			return
		}
		message.ToolCalls = append(message.ToolCalls, llmrouter.ToolCall{
			ID:       "call_" + strings.ReplaceAll(go_pkg_utils.UUID(), "-", "")[:24],
			Type:     "function",
			Function: llmrouter.ToolCallFunction{Name: name, Arguments: args},
		})
	}
	for _, block := range blocks {
		name, args := block.name, strings.TrimSpace(block.body)
		if name == "" {
			name, args = wrappedCall(args)
		}
		switch {
		case parameterPattern.MatchString(args):
			args = invokeArguments(args)
		case args == "":
			args = "{}"
		}
		var dic map[string]any
		if strings.TrimSpace(name) == "x" && json.Unmarshal([]byte(args), &dic) == nil && len(dic) == 0 {
			continue
		}
		addCall(name, args)
	}

	if len(message.ToolCalls) > 0 {
		switch {
		case protocolTagPattern.MatchString(message.Content.(string)):
			message.Content = ""
		case placeholder:
			message.Content = placeholderText
		}
		return message, "tool_calls", nil
	}
	if message.Content == "" {
		return message, "", ErrEmptyReply
	}
	return message, "stop", nil
}

func codeFenceRanges(text string) [][2]int {
	var list [][2]int
	fenceStart, fenceChar, fenceLen := -1, byte(0), 0
	for offset := 0; offset < len(text); {
		end := strings.IndexByte(text[offset:], '\n')
		next := len(text)
		if end >= 0 {
			next = offset + end + 1
		}
		line := strings.TrimLeft(text[offset:next], " ")
		if len(text[offset:next])-len(line) <= 3 && line != "" && (line[0] == '`' || line[0] == '~') {
			n := len(line) - len(strings.TrimLeft(line, line[:1]))
			switch {
			case fenceStart < 0 && n >= 3:
				fenceStart, fenceChar, fenceLen = offset, line[0], n
			case fenceStart >= 0 && line[0] == fenceChar && n >= fenceLen && strings.TrimSpace(line[n:]) == "":
				list = append(list, [2]int{fenceStart, next})
				fenceStart = -1
			}
		}
		offset = next
	}
	if fenceStart >= 0 {
		list = append(list, [2]int{fenceStart, len(text)})
	}
	return list
}

func inlineCodeRanges(text string, fences [][2]int) [][2]int {
	var list [][2]int
	for offset := 0; offset < len(text); {
		if i := slices.IndexFunc(fences, func(r [2]int) bool { return offset >= r[0] && offset < r[1] }); i >= 0 {
			offset = fences[i][1]
			continue
		}
		if text[offset] != '`' {
			offset++
			continue
		}
		n := len(text[offset:]) - len(strings.TrimLeft(text[offset:], "`"))
		limit := len(text)
		if i := strings.Index(text[offset:], "\n\n"); i >= 0 {
			limit = offset + i
		}
		if i := slices.IndexFunc(fences, func(r [2]int) bool { return r[0] > offset }); i >= 0 {
			limit = min(limit, fences[i][0])
		}
		closeEnd := -1
		for cursor := offset + n; cursor < limit; {
			if text[cursor] != '`' {
				cursor++
				continue
			}
			m := len(text[cursor:limit]) - len(strings.TrimLeft(text[cursor:limit], "`"))
			if m == n {
				closeEnd = cursor + m
				break
			}
			cursor += m
		}
		if closeEnd < 0 {
			offset += n
			continue
		}
		list = append(list, [2]int{offset, closeEnd})
		offset = closeEnd
	}
	return list
}

func splitToolCalls(text string) (string, []toolCallBlock) {
	var rest strings.Builder
	var list []toolCallBlock
	fences := codeFenceRanges(text)
	codeRanges := append(fences, inlineCodeRanges(text, fences)...)
	cursor, search := 0, 0
	for search < len(text) {
		open := toolCallOpenPattern.FindStringSubmatchIndex(text[search:])
		if open == nil {
			break
		}
		start := search + open[0]
		bodyStart := search + open[1]
		name := ""
		if open[2] >= 0 {
			name = text[search+open[2] : search+open[3]]
		}

		if i := slices.IndexFunc(codeRanges, func(r [2]int) bool { return start >= r[0] && start < r[1] }); i >= 0 {
			search = codeRanges[i][1]
			continue
		}

		body, end, ok := jsonToolCallBody(text, bodyStart)
		if !ok {
			closing := toolCallClosePattern.FindStringIndex(text[bodyStart:])
			if closing == nil {
				break
			}
			body = text[bodyStart : bodyStart+closing[0]]
			end = bodyStart + closing[1]
		}
		writeText(&rest, text, cursor, start, codeRanges)
		list = append(list, toolCallBlock{name: name, body: body})
		cursor, search = end, end
	}
	writeText(&rest, text, cursor, len(text), codeRanges)
	return rest.String(), list
}

func writeText(rest *strings.Builder, text string, from, to int, codeRanges [][2]int) {
	for from < to {
		loc := toolCallClosePattern.FindStringIndex(text[from:to])
		if loc == nil {
			break
		}
		at := from + loc[0]
		if slices.ContainsFunc(codeRanges, func(r [2]int) bool { return at >= r[0] && at < r[1] }) {
			rest.WriteString(text[from : from+loc[1]])
		} else {
			rest.WriteString(text[from:at])
		}
		from += loc[1]
	}
	rest.WriteString(text[from:to])
}

func jsonToolCallBody(text string, bodyStart int) (string, int, bool) {
	trimmed := strings.TrimLeft(text[bodyStart:], " \t\r\n")
	if !strings.HasPrefix(trimmed, "{") {
		return "", 0, false
	}
	jsonStart := len(text) - len(trimmed)
	decoder := json.NewDecoder(strings.NewReader(trimmed))
	var raw json.RawMessage
	var body string
	var jsonEnd int
	if decoder.Decode(&raw) == nil {
		jsonEnd = jsonStart + int(decoder.InputOffset())
		body = text[jsonStart:jsonEnd]
	} else {
		escaped, size, ok := escapeControlChars(trimmed)
		if !ok {
			return "", 0, false
		}
		jsonEnd = jsonStart + size
		body = escaped
	}
	after := strings.TrimLeft(text[jsonEnd:], " \t\r\n")
	if open := toolCallOpenPattern.FindStringIndex(after); after == "" || (open != nil && open[0] == 0) {
		return body, len(text) - len(after), true
	}
	closing := toolCallClosePattern.FindStringIndex(after)
	if closing == nil || closing[0] != 0 {
		return "", 0, false
	}
	return body, len(text) - len(after) + closing[1], true
}

func escapeControlChars(text string) (string, int, bool) {
	var body strings.Builder
	depth, inString, escaped := 0, false, false
	for i := 0; i < len(text); i++ {
		c := text[i]
		if inString && c < 0x20 {
			if escaped {
				return "", 0, false
			}
			fmt.Fprintf(&body, `\u%04x`, c)
			continue
		}
		body.WriteByte(c)
		switch {
		case escaped:
			escaped = false
		case inString && c == '\\':
			escaped = true
		case c == '"':
			inString = !inString
		case inString:
		case c == '{' || c == '[':
			depth++
		case c == '}' || c == ']':
			depth--
			if depth == 0 {
				return body.String(), i + 1, json.Valid([]byte(body.String()))
			}
		}
	}
	return "", 0, false
}

func wrappedCall(body string) (string, string) {
	name, args := "", ""
	for _, m := range parameterPattern.FindAllStringSubmatch(body, -1) {
		switch m[1] {
		case "name":
			name = strings.TrimSpace(m[2])
		case "arguments":
			args = strings.TrimSpace(m[2])
		}
	}
	return name, args
}

func invokeArguments(body string) string {
	dic := map[string]any{}
	for _, m := range parameterPattern.FindAllStringSubmatch(body, -1) {
		value := strings.TrimSpace(m[2])
		var parsed any
		if json.Unmarshal([]byte(value), &parsed) == nil {
			dic[m[1]] = parsed
			continue
		}
		dic[m[1]] = value
	}
	raw, err := json.Marshal(dic)
	if err != nil {
		return "{}"
	}
	return string(raw)
}
