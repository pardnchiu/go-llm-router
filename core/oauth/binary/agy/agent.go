package agy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
	"github.com/pardnchiu/go-llm-router/core/oauth/binary/texttool"
)

func CheckBinary() error {
	if _, err := exec.LookPath("agy"); err != nil {
		return fmt.Errorf("[Not found] agy: CLI not in PATH, install Antigravity CLI and run `agy` once to log in: %w", err)
	}
	return nil
}

func Is(name string) bool {
	prov, _, _ := strings.Cut(name, "@")
	return prov == llmrouter.PROVIDER_AGY
}

type Agent struct {
	model    string
	stateDir string
}

func New(config llmrouter.Config) (*Agent, error) {
	if config.Model == "" {
		return nil, fmt.Errorf("[Invalid] agy: New: Model is required")
	}
	if err := CheckBinary(); err != nil {
		return nil, err
	}
	if !config.EnableBinary {
		return nil, fmt.Errorf("[Denied] agy: New: EnableBinary is required")
	}
	return &Agent{model: config.Model, stateDir: config.StateDir}, nil
}

func (a *Agent) Name() string {
	return llmrouter.PROVIDER_AGY + "@" + a.model
}

func (a *Agent) Send(ctx context.Context, messages []llmrouter.Message, toolDefs []llmrouter.Tool, reasoning llmrouter.Reasoning, _ llmrouter.Mode) (*llmrouter.Output, int, error) {
	effort, err := effortFor(ctx, a.model, reasoning)
	if err != nil {
		return nil, 0, err
	}
	system, rest := texttool.SplitSystem(messages)
	tools := texttool.RenderTools(toolDefs, llmrouter.PreloadTools(ctx))
	withTools := len(toolDefs) > 0
	sessionID := llmrouter.SessionID(ctx)

	if sessionID == "" {
		p := &process{}
		if err := p.start(a.model, effort, withTools, ""); err != nil {
			return nil, 0, err
		}
		out, id, err := p.turn(ctx, renderInitial(system, tools, rest))
		p.id = id
		p.close()
		return out, 0, err
	}

	sum := sha256.Sum256([]byte(system))
	slot := a.model + "|" + hex.EncodeToString(sum[:8])
	if !withTools {
		slot += "|plain"
	}
	p := acquire(sessionID + "|" + slot)
	defer p.mu.Unlock()

	spec := texttool.SpecOf(system, effort)
	list := texttool.Fingerprints(rest)
	path := statePath(a.stateDir, texttool.SessionDir(ctx), slot)
	p.persist = path != ""

	if p.persist && !p.loaded {
		p.loaded = true
		p.restore(path)
	}

	startFresh := func() (string, error) {
		p.close()
		if err := p.start(a.model, effort, withTools, ""); err != nil {
			return "", err
		}
		p.spec = spec
		p.tools = tools
		p.sent = nil
		return renderInitial(system, tools, rest), nil
	}

	reusable := p.spec == spec && (p.alive() || (p.persist && p.id != ""))
	resumed := false
	var content string
	if reusable && len(list) > len(p.sent) && slices.Equal(list[:len(p.sent)], p.sent) {
		content = renderMessages(rest[len(p.sent):], texttool.ToolNames(rest))
	} else if i := texttool.AnswerIndex(rest, p.lastAnswer); reusable && i >= 0 {
		content = renderMessages(rest[i+1:], texttool.ToolNames(rest))
	} else {
		reusable = false
	}
	if !reusable {
		fresh, err := startFresh()
		if err != nil {
			return nil, 0, err
		}
		content = fresh
	} else if !p.alive() {
		p.stop()
		if err := p.start(a.model, effort, withTools, p.id); err != nil {
			return nil, 0, err
		}
		resumed = true
	}
	if tools != p.tools {
		content = tools + "\n\n" + content
		p.tools = tools
	}

	out, id, err := p.turn(ctx, content)
	if err != nil && resumed && ctx.Err() == nil {
		fresh, startErr := startFresh()
		if startErr != nil {
			return nil, 0, startErr
		}
		out, id, err = p.turn(ctx, fresh)
	}
	if id != "" {
		p.id = id
	}
	if err != nil {
		p.close()
		if path != "" {
			_ = os.Remove(path)
		}
		return nil, 0, err
	}
	message := out.Choices[0].Message
	p.sent = append(list, texttool.Fingerprint(message))
	p.lastAnswer = ""
	if len(message.ToolCalls) == 0 {
		p.lastAnswer = texttool.AnswerText(message.Content)
	}
	p.lastUse = time.Now()
	if p.persist {
		p.save(path)
	}
	return out, 0, nil
}
