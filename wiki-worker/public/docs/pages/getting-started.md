# Getting Started

Install `go-llm-router`, resolve an Agent from a `provider@model` name, and send a first request.

## Requirements

- Go 1.25 or newer
- `github.com/pardnchiu/go-pkg` v0.13.14, the only direct dependency, pulled in by `go get`
- A credential for the provider you target: an API key, an OAuth token for Copilot, Codex, or Grok, or a logged-in CLI on `PATH` for the CLI providers (`claude` for `claude-code`, `agy` for `agy`, both with `EnableBinary: true`)
- Token storage through `core/oauth` uses the go-pkg keychain: macOS Keychain on darwin, `secret-tool` elsewhere with a `.secrets` file fallback

## Install

```bash
go get github.com/pardnchiu/go-llm-router
```

Build from source:

```bash
git clone https://github.com/pardnchiu/go-llm-router.git
cd go-llm-router
go build ./...
```

## Send a first request

`Send` always takes five arguments: a context, messages, tool definitions (`nil` is allowed), a `Reasoning` level, and a `Mode`. Every provider shares this signature, so switching models never changes the request loop.

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/pardnchiu/go-llm-router/core"
	"github.com/pardnchiu/go-llm-router/core/router"
)

func main() {
	agent, err := router.New(router.Config{
		Name:   "claude@claude-opus-5",
		APIKey: os.Getenv("ANTHROPIC_API_KEY"),
	})
	if err != nil {
		log.Fatalf("router.New: %v", err)
	}

	out, code, err := agent.Send(context.Background(),
		[]llmrouter.Message{{Role: "user", Content: "Summarize Go generics in one sentence."}},
		nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
	if err != nil {
		log.Fatalf("Send: http %d: %v", code, err)
	}
	if len(out.Choices) == 0 {
		log.Fatal("no choices returned")
	}

	fmt.Println(out.Choices[0].Message.Content)
	fmt.Printf("input=%d output=%d cache_read=%d\n",
		out.Usage.Input, out.Usage.Output, out.Usage.CacheRead)
}
```

Errors carry the upstream HTTP status alongside them, so a retry policy can branch on `code` instead of parsing error strings.

## Fall back to another provider on 429 or timeout
Every adapter returns the upstream status as `code`, so a fallback chain is a plain loop in your own code. [`llmrouter.HTTPErrorLabel`](/api-reference-decisions#httperrorlabel) sorts the status and error into a category: `Unavailable` covers 429, 503, 529, and no response at all; `Timeout` covers 408, 504, 524, and an expired context. The loop below moves to the next `provider@model` only on those two labels; any other label returns at once, so a bad key or a malformed request surfaces instead of being hidden by the next provider.
```go
func sendWithFallback(ctx context.Context, names []string, keys map[string]string, msgs []llmrouter.Message, perAttempt time.Duration) (*llmrouter.Output, error) {
	var lastErr error
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		agent, err := router.New(router.Config{Name: name, APIKey: keys[name]})
		if err != nil {
			return nil, err
		}
		attemptCtx, cancel := context.WithTimeout(ctx, perAttempt)
		out, code, err := agent.Send(attemptCtx, msgs, nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
		cancel()
		if err == nil {
			return out, nil
		}
		lastErr = fmt.Errorf("%s: http %d: %w", agent.Name(), code, err)
		switch llmrouter.HTTPErrorLabel(code, err) {
		case "Timeout", "Unavailable":
			continue
		default:
			return nil, lastErr
		}
	}
	return nil, lastErr
}
```
```go
names := []string{"openai@gpt-5.1", "gemini@gemini-3-pro", "deepseek@deepseek-chat"}
keys := map[string]string{
	"openai@gpt-5.1":         os.Getenv("OPENAI_API_KEY"),
	"gemini@gemini-3-pro":    os.Getenv("GEMINI_API_KEY"),
	"deepseek@deepseek-chat": os.Getenv("DEEPSEEK_API_KEY"),
}
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
defer cancel()
out, err := sendWithFallback(ctx, names, keys,
	[]llmrouter.Message{{Role: "user", Content: "Summarize Go generics in one sentence."}},
	30*time.Second)
```

Each attempt gets its own deadline and the outer `ctx` caps the whole chain, so one stalled provider cannot spend the entire budget. The order of `names` is your cost and quality priority: `router.New` and `Send` never retry or switch providers on their own.
Whether this loop belongs in your process or in a separately deployed gateway is a deployment decision; see [LLM gateway vs LLM router](https://pardn.io/guides/llm-gateway-vs-router/).
## Next steps

- [Model Routing](/core-concepts-routing): switch providers by changing `Name`
- [Streaming](/core-concepts-streaming): receive the answer as events
- [Model Filters](/core-concepts-model-filters): list the models a provider offers
- [Provider Credentials](/configuration): what each provider needs
