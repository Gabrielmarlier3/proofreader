// Package antigravity answers checks through the Antigravity CLI (agy) on the person's Google plan. It is the only package that starts agy.
package antigravity

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"proofreader/internal/backend"
	"proofreader/internal/safe"
)

const (
	stderrKept  = 2000
	streamLine  = 4 << 20
	eventBuffer = 64
	closeGrace  = 3 * time.Second
)

// ErrTool says the agent took a step other than answering, which a check never needs.
var ErrTool = errors.New("antigravity: the agent took a step other than answering")

// allowedSteps are the only steps an answer takes.
var allowedSteps = map[string]bool{"user_input": true, "agent_response": true, "finish": true}

// settings is the only configuration agy reads: every tool denied, no telemetry, and no setting that would bill a Google Cloud project, an API key or purchased credits.
const settings = `{
  "enableTelemetry": false,
  "permissions": {
    "deny": ["command(*)", "read_file(*)", "write_file(*)", "edit_file(*)", "mcp(*)", "browser(*)", "web_fetch(*)", "web_search(*)"]
  }
}
`

// Process is one agy run, started ahead of time with a home of its own that is removed when it ends, so no text stays on disk.
type Process struct {
	model      string
	prompt     string
	home       string
	cmd        *exec.Cmd
	stdin      io.WriteCloser
	events     chan event
	readErr    error
	stderr     *tail
	stderrDone chan struct{}
	once       sync.Once
}

type event struct {
	Event string `json:"event"`
	Init  *struct {
		Model string `json:"model"`
	} `json:"init"`
	StepUpdate *struct {
		StepType string `json:"step_type"`
	} `json:"step_update"`
	Result *struct {
		Status           string          `json:"status"`
		Response         string          `json:"response"`
		StructuredOutput json.RawMessage `json:"structured_output"`
	} `json:"result"`
}

// Start launches agy in a fresh home holding only Proofreader's settings, waiting for the text on its input.
func Start(setup backend.Setup) (*Process, error) {
	home, err := os.MkdirTemp(setup.Dir, "home-")
	if err != nil {
		return nil, fmt.Errorf("antigravity: create a home: %w", err)
	}
	config := filepath.Join(home, ".gemini", "antigravity-cli")
	work := filepath.Join(home, "work")
	for _, dir := range []string{config, work} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			os.RemoveAll(home)
			return nil, fmt.Errorf("antigravity: create %s: %w", dir, err)
		}
	}
	if err := os.WriteFile(filepath.Join(config, "settings.json"), []byte(settings), 0o600); err != nil {
		os.RemoveAll(home)
		return nil, fmt.Errorf("antigravity: write the settings: %w", err)
	}
	args := []string{"-p", "", "--input-format", "stream-json", "--output-format", "stream-json", "--json-schema", setup.Schema, "--disable-slash-commands", "--effort", "low"}
	if setup.Model != "" {
		args = append(args, "--model", setup.Model)
	}
	cmd := exec.Command(setup.Binary, args...)
	cmd.Dir = work
	cmd.Env = append(append([]string{}, setup.Env...), "HOME="+home, "USERPROFILE="+home, "AGY_CLI_DISABLE_AUTO_UPDATE=true")
	p := &Process{model: setup.Model, prompt: setup.SystemPrompt, home: home, cmd: cmd, events: make(chan event, eventBuffer), stderr: &tail{}, stderrDone: make(chan struct{})}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		os.RemoveAll(home)
		return nil, fmt.Errorf("antigravity: open stderr: %w", err)
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		os.RemoveAll(home)
		return nil, fmt.Errorf("antigravity: open stdin: %w", err)
	}
	p.stdin = stdin
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		os.RemoveAll(home)
		return nil, fmt.Errorf("antigravity: open stdout: %w", err)
	}
	if err := cmd.Start(); err != nil {
		os.RemoveAll(home)
		return nil, fmt.Errorf("antigravity: start %s: %w", setup.Binary, err)
	}
	safe.Go("agy stream", func() {
		defer close(p.events)
		p.readErr = read(stdout, p.events)
	})
	safe.Go("agy stderr", func() {
		defer close(p.stderrDone)
		_, _ = io.Copy(p.stderr, stderr)
	})
	return p, nil
}

// Check sends the instructions and the text as the only turn and returns the structured answer. The process is not reused.
func (p *Process) Check(ctx context.Context, input string) (json.RawMessage, error) {
	var message struct {
		Event   string `json:"event"`
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	message.Event = "user"
	message.Message.Content = p.prompt + "\n\nParagraphs to check:\n" + input
	line, _ := json.Marshal(message)
	if _, err := p.stdin.Write(append(line, '\n')); err != nil {
		return nil, fmt.Errorf("antigravity: send the text: %w: %s", err, p.stderr)
	}
	if err := p.stdin.Close(); err != nil {
		return nil, fmt.Errorf("antigravity: close the input: %w", err)
	}
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case e, open := <-p.events:
			if !open {
				p.awaitStderr()
				return nil, failure(fmt.Sprintf("ended without a result (%v)", p.readErr), p.stderr.String())
			}
			switch {
			case e.Init != nil && p.model != "" && e.Init.Model != "" && e.Init.Model != p.model:
				return nil, fmt.Errorf("%w: model %q instead of %q", backend.ErrBilling, e.Init.Model, p.model)
			case e.StepUpdate != nil && !allowedSteps[e.StepUpdate.StepType]:
				return nil, fmt.Errorf("%w: %s", ErrTool, e.StepUpdate.StepType)
			case e.Result != nil:
				if e.Result.Status != "SUCCESS" {
					return nil, failure("reported "+e.Result.Status, e.Result.Response+" "+p.stderr.String())
				}
				if len(e.Result.StructuredOutput) == 0 || string(e.Result.StructuredOutput) == "null" {
					return nil, fmt.Errorf("antigravity: no structured output: %q", e.Result.Response)
				}
				return e.Result.StructuredOutput, nil
			}
		}
	}
}

// failure names the reason agy gave: a used-up quota is a limit, and a missing sign-in says so.
func failure(what, said string) error {
	lower := strings.ToLower(said)
	switch {
	case strings.Contains(lower, "quota") || strings.Contains(lower, "rate limit") || strings.Contains(lower, "resource_exhausted"):
		return &backend.LimitError{}
	case strings.Contains(lower, "authentication required") || strings.Contains(lower, "not signed in") || strings.Contains(lower, "login"):
		return fmt.Errorf("antigravity: agy is not signed in: %s", strings.TrimSpace(said))
	}
	return fmt.Errorf("antigravity: agy %s: %s", what, strings.TrimSpace(said))
}

// Close lets the process leave after its turn, then removes its home.
func (p *Process) Close() error {
	return p.stop(closeGrace)
}

// Kill ends the process at once, for a check that was abandoned or failed, then removes its home.
func (p *Process) Kill() error {
	return p.stop(0)
}

func (p *Process) stop(grace time.Duration) error {
	var err error
	p.once.Do(func() {
		_ = p.stdin.Close()
		timer := time.NewTimer(grace)
		defer timer.Stop()
		deadline := timer.C
		for open := true; open; {
			select {
			case _, open = <-p.events:
			case <-deadline:
				_ = p.cmd.Process.Kill()
				deadline = nil
			}
		}
		p.awaitStderr()
		_ = p.cmd.Wait()
		if removeErr := os.RemoveAll(p.home); removeErr != nil {
			err = fmt.Errorf("antigravity: remove the home of a run: %w", removeErr)
		}
	})
	return err
}

func (p *Process) awaitStderr() {
	select {
	case <-p.stderrDone:
	case <-time.After(time.Second):
	}
}

func read(stream io.Reader, events chan<- event) error {
	reader := bufio.NewReaderSize(stream, streamLine)
	for {
		line, err := reader.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			var e event
			if jsonErr := json.Unmarshal(line, &e); jsonErr == nil {
				events <- e
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("antigravity: read the stream: %w", err)
		}
	}
}

// dropped lists the variables that would make agy bill an API key, a Google Cloud project or another endpoint instead of the person's plan.
var dropped = []string{"GEMINI_API_KEY", "GOOGLE_API_KEY", "AGY_ADC_AUTH", "GOOGLE_GEMINI_BASE_URL", "GOOGLE_APPLICATION_CREDENTIALS"}

// SessionEnv is the person's environment without any variable that would sign agy in another way than their Google login.
func SessionEnv(environ []string) []string {
	kept := make([]string, 0, len(environ))
	for _, kv := range environ {
		name, _, _ := strings.Cut(kv, "=")
		drop := strings.HasPrefix(strings.ToUpper(name), "GOOGLE_CLOUD")
		for _, d := range dropped {
			if strings.EqualFold(name, d) {
				drop = true
			}
		}
		if !drop {
			kept = append(kept, kv)
		}
	}
	return kept
}

type tail struct {
	mu   sync.Mutex
	text []byte
}

func (t *tail) Write(b []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.text = append(t.text, b...)
	if len(t.text) > stderrKept {
		t.text = t.text[len(t.text)-stderrKept:]
	}
	return len(b), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.TrimSpace(string(t.text))
}
