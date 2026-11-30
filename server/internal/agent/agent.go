// Package agent runs the claude processes that check the text. It is the only package that starts claude.
package agent

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"

	"proofreader/internal/safe"
)

const (
	closeGrace  = 5 * time.Second
	stderrWait  = time.Second
	stderrKept  = 2000
	streamLine  = 1 << 20
	eventBuffer = 16
)

// ErrBilling says the process would spend something other than the subscription.
var ErrBilling = errors.New("agent: claude is not running on the subscription alone")

// LimitError says the subscription refused the check. ResetsAt is nil when the stream gave no time.
type LimitError struct {
	ResetsAt *time.Time
}

func (e *LimitError) Error() string {
	return "agent: the subscription usage limit was reached"
}

type Config struct {
	Binary       string
	Model        string
	SystemPrompt string
	Schema       string
	Dir          string
	Env          []string
}

// Process is one claude process, started ahead of time and used for a single check.
type Process struct {
	model      string
	cmd        *exec.Cmd
	stdin      io.WriteCloser
	events     chan streamEvent
	readErr    error
	stderr     *tail
	stderrDone chan struct{}
	tree       tree
}

type streamEvent struct {
	Type             string          `json:"type"`
	Subtype          string          `json:"subtype"`
	Model            string          `json:"model"`
	APIKeySource     string          `json:"apiKeySource"`
	IsError          bool            `json:"is_error"`
	Result           string          `json:"result"`
	StructuredOutput json.RawMessage `json:"structured_output"`
	APIErrorStatus   *int            `json:"api_error_status"`
	RateLimitInfo    *struct {
		Status         string `json:"status"`
		ResetsAt       int64  `json:"resetsAt"`
		IsUsingOverage bool   `json:"isUsingOverage"`
	} `json:"rate_limit_info"`
}

type userMessage struct {
	Type    string `json:"type"`
	Message struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"message"`
	ParentToolUseID *string `json:"parent_tool_use_id"`
}

type tail struct {
	mu   sync.Mutex
	text []byte
}

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.text = append(t.text, p...)
	if len(t.text) > stderrKept {
		t.text = t.text[len(t.text)-stderrKept:]
	}
	return len(p), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.TrimSpace(string(t.text))
}

// Start launches claude with no tool, an output schema and exactly the environment given.
func Start(cfg Config) (*Process, error) {
	cmd := exec.Command(cfg.Binary,
		"-p",
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"--verbose",
		"--model", cfg.Model,
		"--effort", "low",
		"--tools", "",
		"--permission-mode", "dontAsk",
		"--permission-prompts", "none",
		"--restricted",
		"--safe-mode",
		"--strict-mcp-config",
		"--disable-slash-commands",
		"--no-session-persistence",
		"--json-schema", cfg.Schema,
		"--system-prompt", cfg.SystemPrompt,
	)
	cmd.Dir = cfg.Dir
	cmd.Env = cfg.Env
	prepare(cmd)
	process := &Process{model: cfg.Model, cmd: cmd, events: make(chan streamEvent, eventBuffer), stderr: &tail{}, stderrDone: make(chan struct{})}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("agent: open stderr: %w", err)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("agent: open stdin: %w", err)
	}
	process.stdin = stdin
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("agent: open stdout: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("agent: start %s: %w", cfg.Binary, err)
	}
	tree, err := attach(cmd)
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, fmt.Errorf("agent: hold the processes of claude: %w", err)
	}
	process.tree = tree
	safe.Go("claude stream", func() {
		defer close(process.events)
		process.readErr = readStream(stdout, process.events)
	})
	safe.Go("claude stderr", func() {
		defer close(process.stderrDone)
		_, _ = io.Copy(process.stderr, stderr)
	})
	return process, nil
}

// Check sends the text and waits for the structured output. The process is not reused afterwards.
func (p *Process) Check(ctx context.Context, input string) (json.RawMessage, error) {
	message := userMessage{Type: "user"}
	message.Message.Role = "user"
	message.Message.Content = input
	line, _ := json.Marshal(message)
	if _, err := p.stdin.Write(append(line, '\n')); err != nil {
		return nil, fmt.Errorf("agent: send text: %w: %s", err, p.stderr)
	}

	limited := false
	var resetsAt *time.Time
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case event, open := <-p.events:
			if !open {
				p.awaitStderr()
				return nil, fmt.Errorf("agent: claude ended without a result (%v): %s", p.readErr, p.stderr)
			}
			if event.Subtype == "init" && (event.APIKeySource != "none" || !strings.HasPrefix(event.Model, "claude-"+p.model+"-")) {
				return nil, fmt.Errorf("%w: key source %q, model %q", ErrBilling, event.APIKeySource, event.Model)
			}
			if info := event.RateLimitInfo; info != nil {
				if info.IsUsingOverage {
					return nil, fmt.Errorf("%w: the check was billed as usage beyond the plan", ErrBilling)
				}
				if info.Status == "rejected" {
					limited = true
					if info.ResetsAt != 0 {
						at := time.Unix(info.ResetsAt, 0)
						resetsAt = &at
					}
				}
			}
			if event.Type != "result" {
				continue
			}
			if event.APIErrorStatus != nil && *event.APIErrorStatus == 429 {
				limited = true
			}
			if event.IsError && limited {
				return nil, &LimitError{ResetsAt: resetsAt}
			}
			if event.IsError {
				return nil, fmt.Errorf("agent: claude reported an error (%s): %s", event.Subtype, event.Result)
			}
			if len(event.StructuredOutput) == 0 || string(event.StructuredOutput) == "null" {
				return nil, fmt.Errorf("agent: claude gave no structured output: %s", event.Result)
			}
			return event.StructuredOutput, nil
		}
	}
}

// Close ends the process after its turn, killing its whole tree when it does not leave by itself.
func (p *Process) Close() error {
	return p.stop(closeGrace)
}

// Kill ends the process and its whole tree at once, for a check that was abandoned or failed.
func (p *Process) Kill() error {
	return p.stop(0)
}

func (p *Process) stop(grace time.Duration) error {
	if err := p.stdin.Close(); err != nil {
		return fmt.Errorf("agent: close stdin: %w", err)
	}
	defer p.tree.release()
	killed := false
	timer := time.NewTimer(grace)
	defer timer.Stop()
	deadline := timer.C
	for open := true; open; {
		select {
		case _, open = <-p.events:
		case <-deadline:
			if err := p.tree.kill(p.cmd); err != nil {
				return fmt.Errorf("agent: kill claude: %w", err)
			}
			killed = true
			deadline = nil
		}
	}
	p.awaitStderr()
	waitErr := p.cmd.Wait()
	if err := p.tree.kill(p.cmd); err != nil {
		return fmt.Errorf("agent: kill leftover processes: %w", err)
	}
	if waitErr != nil && !killed {
		return fmt.Errorf("agent: claude exited with an error: %w: %s", waitErr, p.stderr)
	}
	return nil
}

// awaitStderr gives the copy of stderr a moment to finish, so an error carries the last thing claude wrote.
func (p *Process) awaitStderr() {
	select {
	case <-p.stderrDone:
	case <-time.After(stderrWait):
	}
}

func readStream(stream io.Reader, events chan<- streamEvent) error {
	reader := bufio.NewReaderSize(stream, streamLine)
	for {
		line, err := reader.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			var event streamEvent
			if err := json.Unmarshal(line, &event); err != nil {
				return fmt.Errorf("agent: stream line is not JSON: %w", err)
			}
			if event.Type == "result" || event.Type == "rate_limit_event" || event.Subtype == "init" {
				events <- event
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("agent: read stream: %w", err)
		}
	}
}
