package claudecode

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
	"github.com/pardnchiu/go-llm-router/core/oauth/binary/texttool"
	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_utils "github.com/pardnchiu/go-pkg/utils"
)

const (
	idleTimeout   = 15 * time.Minute
	reapInterval  = time.Minute
	cacheTTLShort = "5m"
	cacheTTLLong  = "1h"
	stderrLimit   = 8 << 10
	maxOutputLine = 64 << 20
)

var (
	plainPrompt = strings.ReplaceAll(texttool.BasePrompt, texttool.DEFAULT_TOOL, "You have no native tools.")
	toolPrompt  = plainPrompt + "\n" + texttool.ProtocolPrompt
)

var (
	poolMu    sync.Mutex
	pool      = map[string]*process{}
	reapStart sync.Once
)

type process struct {
	mu         sync.Mutex
	cmd        *exec.Cmd
	stdin      io.WriteCloser
	stdout     *io.PipeReader
	lines      *bufio.Scanner
	stderr     *limitedBuffer
	exited     chan struct{}
	loaded     bool
	id         string
	cacheTTL   string
	spec       string
	tools      string
	sent       []string
	lastAnswer string
	lastUse    time.Time
}

type limitedBuffer struct {
	mu  sync.Mutex
	buf strings.Builder
}

func (b *limitedBuffer) Write(raw []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if room := stderrLimit - b.buf.Len(); room > 0 {
		b.buf.Write(raw[:min(len(raw), room)])
	}
	return len(raw), nil
}

func (b *limitedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.TrimSpace(b.buf.String())
}

type resultLine struct {
	Type           string `json:"type"`
	Subtype        string `json:"subtype"`
	IsError        bool   `json:"is_error"`
	Result         string `json:"result"`
	APIErrorStatus int    `json:"api_error_status"`
	Usage          struct {
		InputTokens              int `json:"input_tokens"`
		OutputTokens             int `json:"output_tokens"`
		CacheReadInputTokens     int `json:"cache_read_input_tokens"`
		CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	} `json:"usage"`
}

type processState struct {
	PID        int      `json:"pid"`
	ID         string   `json:"id"`
	Spec       string   `json:"spec"`
	Tools      string   `json:"tools"`
	Sent       []string `json:"sent"`
	LastAnswer string   `json:"last_answer"`
}

var stateFileName = strings.NewReplacer("@", "_", "/", "_", "|", "_")

func statePath(stateDir, sessionDir, name string) string {
	if stateDir == "" {
		return ""
	}
	return filepath.Join(stateDir, sessionDir, ".claude_code", stateFileName.Replace(name)+".json")
}

func (p *process) restore(path string) {
	state, err := go_pkg_filesystem.ReadJSON[processState](path)
	if err != nil || state.ID == "" {
		return
	}
	if state.PID != os.Getpid() && pidAlive(state.PID) {
		return
	}
	p.id, p.spec, p.tools, p.sent, p.lastAnswer = state.ID, state.Spec, state.Tools, state.Sent, state.LastAnswer
}

func (p *process) save(path string) {
	err := go_pkg_filesystem.WriteJSON(path, processState{
		PID:        os.Getpid(),
		ID:         p.id,
		Spec:       p.spec,
		Tools:      p.tools,
		Sent:       p.sent,
		LastAnswer: p.lastAnswer,
	}, false)
	if err != nil {
		slog.Debug("go_pkg_filesystem.WriteJSON",
			slog.String("path", path),
			slog.String("error", err.Error()))
	}
}

func cacheTTLOf(ctx context.Context) string {
	if llmrouter.CacheTTL(ctx) == cacheTTLLong {
		return cacheTTLLong
	}
	return cacheTTLShort
}

func pidAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}

func acquire(key string) *process {
	reapStart.Do(func() { go reap() })

	for {
		poolMu.Lock()
		p, ok := pool[key]
		if !ok {
			p = &process{}
			pool[key] = p
		}
		poolMu.Unlock()

		p.mu.Lock()
		poolMu.Lock()
		current := pool[key] == p
		poolMu.Unlock()
		if current {
			return p
		}
		p.mu.Unlock()
	}
}

func reap() {
	ticker := time.NewTicker(reapInterval)
	defer ticker.Stop()
	for range ticker.C {
		poolMu.Lock()
		for key, p := range pool {
			if !p.mu.TryLock() {
				continue
			}
			if !p.alive() || time.Since(p.lastUse) > idleTimeout {
				p.stop()
				delete(pool, key)
			}
			p.mu.Unlock()
		}
		poolMu.Unlock()
	}
}

func (p *process) start(model, effort string, withTools bool, sessionID string, resume bool, cacheTTL string) error {
	args := []string{
		"-p",
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"--verbose",
		"--model", model,
		"--effort", effort,
		"--tools", "",
		"--strict-mcp-config",
		"--safe-mode",
	}
	switch {
	case sessionID == "":
		args = append(args, "--no-session-persistence")
	case resume:
		args = append(args, "--resume", sessionID)
	default:
		args = append(args, "--session-id", sessionID)
	}
	if withTools {
		args = append(args, "--system-prompt", toolPrompt)
	} else {
		args = append(args, "--system-prompt", plainPrompt)
	}

	cmd := exec.Command("claude", args...)
	cmd.Dir = os.TempDir()
	cmd.Env = append(os.Environ(), "CLAUDE_CODE_PROMPT_CACHE_TTL="+cacheTTL)
	if sessionID != "" {
		cmd.Env = append(cmd.Env, "CLAUDE_CODE_DISABLE_EXPERIMENTAL_BETAS=1")
	}
	p.cacheTTL = cacheTTL
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("cmd.StdinPipe: %w", err)
	}
	reader, writer := io.Pipe()
	cmd.Stdout = writer
	stderr := &limitedBuffer{}
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("cmd.Start: %w", err)
	}

	exited := make(chan struct{})
	go func() {
		err := cmd.Wait()
		writer.CloseWithError(fmt.Errorf("claude exited: %v", err))
		close(exited)
	}()

	lines := bufio.NewScanner(reader)
	lines.Buffer(make([]byte, 64<<10), maxOutputLine)

	p.cmd, p.stdin, p.stdout, p.lines, p.stderr, p.exited = cmd, stdin, reader, lines, stderr, exited
	return nil
}

func (p *process) alive() bool {
	if p.cmd == nil {
		return false
	}
	select {
	case <-p.exited:
		return false
	default:
		return true
	}
}

func (p *process) stop() {
	if p.cmd == nil {
		return
	}
	_ = p.stdin.Close()
	_ = p.stdout.Close()
	_ = p.cmd.Process.Kill()
	<-p.exited
	p.cmd = nil
}

func (p *process) turn(ctx context.Context, content []map[string]any) (*llmrouter.Output, int, error) {
	raw, err := json.Marshal(map[string]any{
		"type":    "user",
		"message": map[string]any{"role": "user", "content": content},
	})
	if err != nil {
		return nil, 0, fmt.Errorf("json.Marshal: %w", err)
	}
	if _, err := p.stdin.Write(append(raw, '\n')); err != nil {
		return nil, 0, fmt.Errorf("write claude stdin: %w: %s", err, p.stderr.String())
	}

	done := make(chan struct{})
	var line *resultLine
	var readErr error
	go func() {
		defer close(done)
		line, readErr = p.readResult()
	}()

	select {
	case <-done:
	case <-ctx.Done():
		p.stop()
		<-done
		return nil, 0, ctx.Err()
	}

	if readErr != nil {
		return nil, 0, readErr
	}
	if line.IsError {
		return nil, line.APIErrorStatus, fmt.Errorf("claude error (%d): %s", line.APIErrorStatus, go_pkg_utils.TruncateString(line.Result, 1024))
	}
	return buildOutput(line)
}

func (p *process) readResult() (*resultLine, error) {
	for p.lines.Scan() {
		var line resultLine
		if json.Unmarshal(p.lines.Bytes(), &line) != nil || line.Type != "result" {
			continue
		}
		return &line, nil
	}
	if err := p.lines.Err(); err != nil {
		return nil, fmt.Errorf("read claude stdout: %w: %s", err, p.stderr.String())
	}
	return nil, fmt.Errorf("claude exited without a result: %s", p.stderr.String())
}

func buildOutput(line *resultLine) (*llmrouter.Output, int, error) {
	message, finish, err := texttool.ParseReply(line.Result)
	if err != nil {
		return nil, 0, fmt.Errorf("claude: %w", err)
	}
	u := line.Usage
	return &llmrouter.Output{
		Choices: []llmrouter.OutputChoices{{Message: message, FinishReason: finish}},
		Usage: llmrouter.Usage{
			Input:       u.InputTokens,
			Output:      u.OutputTokens,
			CacheCreate: u.CacheCreationInputTokens,
			CacheRead:   u.CacheReadInputTokens,
		},
	}, 0, nil
}
