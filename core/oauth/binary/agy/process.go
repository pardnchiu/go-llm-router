package agy

import (
	"bufio"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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
	AGENT_PLAIN       = "go-llm-router-plain"
	AGENT_TOOL        = "go-llm-router-tool"
	IDLE_TIMEOUT      = 15 * time.Minute
	REAP_INTERVAL     = time.Minute
	STDERR_LIMIT      = 8 << 10
	MAX_OUTPUT_LINE   = 64 << 20
	STATUS_SUCCESS    = "SUCCESS"
	STEP_STATE_DONE   = "DONE"
	EVENT_STEP_UPDATE = "step_update"
	EVENT_RESULT      = "result"
)

var (
	//go:embed prompts/bare.md
	bare string

	//go:embed prompts/search.md
	searchPrompt string

	plainPrompt = strings.ReplaceAll(texttool.BasePrompt, texttool.DEFAULT_TOOL, searchPrompt)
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
	persist    bool
	id         string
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
	if room := STDERR_LIMIT - b.buf.Len(); room > 0 {
		b.buf.Write(raw[:min(len(raw), room)])
	}
	return len(raw), nil
}

func (b *limitedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.TrimSpace(b.buf.String())
}

type tokenUsage struct {
	InputTokens     int `json:"input_tokens"`
	OutputTokens    int `json:"output_tokens"`
	CacheReadTokens int `json:"cache_read_tokens"`
}

type streamLine struct {
	Event      string `json:"event"`
	StepUpdate struct {
		State string      `json:"state"`
		Usage *tokenUsage `json:"usage"`
	} `json:"step_update"`
	Result struct {
		ConversationID string `json:"conversation_id"`
		Status         string `json:"status"`
		Response       string `json:"response"`
		Error          string `json:"error"`
	} `json:"result"`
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

var conversationIDPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func statePath(stateDir, sessionDir, name string) string {
	if stateDir == "" {
		return ""
	}
	return filepath.Join(stateDir, sessionDir, ".agy", stateFileName.Replace(name)+".json")
}

func workspace() (string, error) {
	dic := map[string]string{
		AGENT_PLAIN: fmt.Sprintf(bare, AGENT_PLAIN, plainPrompt),
		AGENT_TOOL:  fmt.Sprintf(bare, AGENT_TOOL, toolPrompt),
	}
	sum := sha256.Sum256([]byte(dic[AGENT_PLAIN] + "\x00" + dic[AGENT_TOOL]))
	dir := filepath.Join(os.TempDir(), "go-llm-router-agy", hex.EncodeToString(sum[:8]))
	for name, content := range dic {
		path := filepath.Join(dir, ".agents", "agents", name+".md")
		if current, err := go_pkg_filesystem.ReadText(path); err == nil && current == content {
			continue
		}
		if err := go_pkg_filesystem.WriteText(path, content); err != nil {
			return "", fmt.Errorf("go_pkg_filesystem: WriteText: %w", err)
		}
	}
	return dir, nil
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
		slog.Debug("[Internal] go_pkg_filesystem: WriteJSON",
			slog.String("path", path),
			slog.String("error", err.Error()))
	}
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
	ticker := time.NewTicker(REAP_INTERVAL)
	defer ticker.Stop()
	for range ticker.C {
		poolMu.Lock()
		for key, p := range pool {
			if !p.mu.TryLock() {
				continue
			}
			if !p.alive() || time.Since(p.lastUse) > IDLE_TIMEOUT {
				if p.persist {
					p.stop()
				} else {
					p.close()
				}
				delete(pool, key)
			}
			p.mu.Unlock()
		}
		poolMu.Unlock()
	}
}

func (p *process) start(model, effort string, withTools bool, conversationID string) error {
	dir, err := workspace()
	if err != nil {
		return err
	}
	agent := AGENT_PLAIN
	if withTools {
		agent = AGENT_TOOL
	}
	args := []string{
		"--agent", agent,
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"--disable-slash-commands",
		"--model", model,
	}
	if effort != "" {
		args = append(args, "--effort", effort)
	}
	if conversationID != "" {
		if !conversationIDPattern.MatchString(conversationID) {
			return fmt.Errorf("[Invalid] agy: conversation id: %q", conversationID)
		}
		args = append(args, "--conversation", conversationID)
	}

	cmd := exec.Command("agy", args...)
	cmd.Dir = dir
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("exec: StdinPipe: %w", err)
	}
	reader, writer := io.Pipe()
	cmd.Stdout = writer
	stderr := &limitedBuffer{}
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("[Unavailable] exec: Start agy: %w", err)
	}

	exited := make(chan struct{})
	go func() {
		err := cmd.Wait()
		writer.CloseWithError(fmt.Errorf("[Unavailable] agy: exited: %v", err))
		close(exited)
	}()

	lines := bufio.NewScanner(reader)
	lines.Buffer(make([]byte, 64<<10), MAX_OUTPUT_LINE)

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

func (p *process) close() {
	p.stop()
	if p.id == "" {
		return
	}
	id := p.id
	p.id = ""
	clean(id)
}

func clean(id string) {
	if !conversationIDPattern.MatchString(id) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), llmrouter.TimeoutHTTPShort)
	defer cancel()
	cmd := exec.CommandContext(ctx, "agy", "conversations", "clean", "--yes", id)
	cmd.Dir = os.TempDir()
	if raw, err := cmd.CombinedOutput(); err != nil {
		slog.Debug("[Upstream] agy: conversations clean",
			slog.String("id", id),
			slog.String("error", err.Error()),
			slog.String("output", go_pkg_utils.TruncateString(strings.TrimSpace(string(raw)), 200)))
	}

	home, err := os.UserHomeDir()
	if err != nil {
		slog.Debug("[Internal] os: UserHomeDir", slog.String("error", err.Error()))
		return
	}
	if err := os.RemoveAll(filepath.Join(home, ".gemini", "antigravity-cli", "brain", id)); err != nil {
		slog.Debug("[Internal] os: RemoveAll brain",
			slog.String("id", id),
			slog.String("error", err.Error()))
	}
}

func (p *process) turn(ctx context.Context, content string) (*llmrouter.Output, string, error) {
	raw, err := json.Marshal(map[string]any{
		"event":   "user",
		"message": map[string]any{"content": content},
	})
	if err != nil {
		return nil, "", fmt.Errorf("json: Marshal: %w", err)
	}
	if _, err := p.stdin.Write(append(raw, '\n')); err != nil {
		return nil, "", fmt.Errorf("[Unavailable] agy: write stdin: %w: %s", err, p.stderr.String())
	}

	done := make(chan struct{})
	var line *streamLine
	var usage llmrouter.Usage
	var readErr error
	go func() {
		defer close(done)
		line, usage, readErr = p.readResult()
	}()

	select {
	case <-done:
	case <-ctx.Done():
		p.stop()
		<-done
		return nil, "", fmt.Errorf("[Canceled] agy: turn: %w", ctx.Err())
	}

	if readErr != nil {
		return nil, "", readErr
	}
	id := line.Result.ConversationID
	if line.Result.Status != STATUS_SUCCESS {
		return nil, id, fmt.Errorf("[Upstream] agy: status %s: %s", line.Result.Status, go_pkg_utils.TruncateString(line.Result.Error, 1024))
	}
	message, finish, err := texttool.ParseReply(line.Result.Response)
	if err != nil {
		return nil, id, fmt.Errorf("agy: %w", err)
	}
	return &llmrouter.Output{
		Choices: []llmrouter.OutputChoices{{Message: message, FinishReason: finish}},
		Usage:   usage,
	}, id, nil
}

func (p *process) readResult() (*streamLine, llmrouter.Usage, error) {
	var usage llmrouter.Usage
	for p.lines.Scan() {
		var line streamLine
		if json.Unmarshal(p.lines.Bytes(), &line) != nil {
			continue
		}
		switch line.Event {
		case EVENT_STEP_UPDATE:
			if u := line.StepUpdate.Usage; u != nil && line.StepUpdate.State == STEP_STATE_DONE {
				usage.Input += u.InputTokens
				usage.Output += u.OutputTokens
				usage.CacheRead += u.CacheReadTokens
			}
		case EVENT_RESULT:
			return &line, usage, nil
		}
	}
	if err := p.lines.Err(); err != nil {
		return nil, usage, fmt.Errorf("[Unavailable] agy: read stdout: %w: %s", err, p.stderr.String())
	}
	return nil, usage, fmt.Errorf("[Unavailable] agy: exited without a result: %s", p.stderr.String())
}
