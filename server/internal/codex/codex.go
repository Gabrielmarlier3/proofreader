// Package codex answers checks through one long-running codex app-server on the person's ChatGPT plan. It is the only package that starts codex.
package codex

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"

	"proofreader/internal/backend"
	"proofreader/internal/safe"
)

const (
	stderrKept = 2000
	streamLine = 4 << 20
	replyWait  = 30 * time.Second
	closeGrace = 3 * time.Second
	fullUse    = 100
)

// Off lists the features of codex a check never needs, so the model gets no tool to run, browse or change anything.
var Off = []string{
	"shell_tool", "unified_exec", "apps", "browser_use", "browser_use_external", "browser_use_full_cdp_access", "computer_use",
	"image_generation", "multi_agent", "plugins", "hooks", "view_image", "skill_search", "tool_suggest", "goals", "sleep_tool",
	"in_app_browser", "fast_mode", "ultrafast_mode", "code_mode_host", "incremental_tools", "workspace_dependencies",
	"skill_mcp_dependency_install", "remote_plugin",
}

var allowedItems = map[string]bool{"userMessage": true, "agentMessage": true, "reasoning": true}

// ErrTool says the model tried to use a tool during a check, which a check never needs.
var ErrTool = errors.New("codex: the model tried to use a tool")

// Server is one codex app-server, started on the first check and again after it ends; every check is an ephemeral thread on it.
type Server struct {
	setup  backend.Setup
	schema json.RawMessage

	mu   sync.Mutex
	conn *conn
}

type message struct {
	ID     *int64          `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type conn struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stderr *tail

	writeMu sync.Mutex
	mu      sync.Mutex
	next    int64
	replies map[int64]chan message
	threads map[string]chan message
	limits  rateLimits
	done    chan struct{}
	err     error
}

type rateLimits struct {
	Primary   *window `json:"primary"`
	Secondary *window `json:"secondary"`
	Credits   *struct {
		HasCredits bool `json:"hasCredits"`
	} `json:"credits"`
	RateLimitReachedType *string `json:"rateLimitReachedType"`
}

type window struct {
	UsedPercent float64 `json:"usedPercent"`
	ResetsAt    int64   `json:"resetsAt"`
}

// New prepares a server for setup; the schema must be valid JSON.
func New(setup backend.Setup) (*Server, error) {
	if !json.Valid([]byte(setup.Schema)) {
		return nil, errors.New("codex: the output schema is not JSON")
	}
	return &Server{setup: setup, schema: json.RawMessage(setup.Schema)}, nil
}

// Check runs one check as an ephemeral thread and returns the answer, which codex holds to the output schema.
func (s *Server) Check(ctx context.Context, input string) (json.RawMessage, error) {
	c, err := s.connection()
	if err != nil {
		return nil, err
	}
	if err := c.limit(); err != nil {
		return nil, err
	}
	var thread struct {
		Thread struct {
			ID string `json:"id"`
		} `json:"thread"`
		Model              string            `json:"model"`
		ModelProvider      string            `json:"modelProvider"`
		InstructionSources []json.RawMessage `json:"instructionSources"`
	}
	err = c.call(ctx, "thread/start", map[string]any{
		"ephemeral": true, "baseInstructions": s.setup.SystemPrompt, "model": s.setup.Model,
		"approvalPolicy": "never", "sandbox": "read-only", "cwd": s.setup.Dir,
	}, &thread)
	if err != nil {
		return nil, err
	}
	if thread.ModelProvider != "openai" || thread.Model != s.setup.Model {
		return nil, fmt.Errorf("%w: provider %q, model %q", backend.ErrBilling, thread.ModelProvider, thread.Model)
	}
	if len(thread.InstructionSources) > 0 {
		return nil, fmt.Errorf("codex: the person's own instructions were loaded: %s", thread.InstructionSources)
	}
	events := c.follow(thread.Thread.ID)
	defer c.unfollow(thread.Thread.ID)
	var turn struct {
		Turn struct {
			ID string `json:"id"`
		} `json:"turn"`
	}
	err = c.call(ctx, "turn/start", map[string]any{
		"threadId": thread.Thread.ID, "input": []map[string]any{{"type": "text", "text": input}},
		"outputSchema": s.schema, "effort": "medium",
	}, &turn)
	if err != nil {
		return nil, err
	}
	return c.await(ctx, thread.Thread.ID, turn.Turn.ID, events)
}

// Close ends the app-server, if one is running.
func (s *Server) Close() error {
	s.mu.Lock()
	c := s.conn
	s.conn = nil
	s.mu.Unlock()
	if c == nil {
		return nil
	}
	return c.close()
}

func (s *Server) connection() (*conn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conn != nil {
		select {
		case <-s.conn.done:
			s.conn = nil
		default:
			return s.conn, nil
		}
	}
	c, err := start(s.setup)
	if err != nil {
		return nil, err
	}
	s.conn = c
	return c, nil
}

func start(setup backend.Setup) (*conn, error) {
	args := []string{"app-server",
		"-c", `forced_login_method="chatgpt"`,
		"-c", "project_doc_max_bytes=0",
		"-c", `web_search="disabled"`,
		"-c", `otel.metrics_exporter="none"`,
	}
	for _, feature := range Off {
		args = append(args, "--disable", feature)
	}
	cmd := exec.Command(setup.Binary, args...)
	cmd.Dir = setup.Dir
	cmd.Env = setup.Env
	c := &conn{cmd: cmd, stderr: &tail{}, replies: map[int64]chan message{}, threads: map[string]chan message{}, done: make(chan struct{})}
	cmd.Stderr = c.stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("codex: open stdin: %w", err)
	}
	c.stdin = stdin
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("codex: open stdout: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("codex: start %s: %w", setup.Binary, err)
	}
	safe.Go("codex stream", func() { c.read(stdout) })
	ctx, cancel := context.WithTimeout(context.Background(), replyWait)
	defer cancel()
	if err := c.open(ctx); err != nil {
		_ = c.close()
		return nil, err
	}
	return c, nil
}

// open greets the server and makes sure it answers on a ChatGPT plan, never on an API key.
func (c *conn) open(ctx context.Context) error {
	if err := c.call(ctx, "initialize", map[string]any{"clientInfo": map[string]string{"name": "proofreader", "version": "1"}}, nil); err != nil {
		return err
	}
	if err := c.send(message{Method: "initialized"}); err != nil {
		return err
	}
	var account struct {
		Account *struct {
			Type     string `json:"type"`
			PlanType string `json:"planType"`
		} `json:"account"`
	}
	if err := c.call(ctx, "account/read", map[string]any{}, &account); err != nil {
		return err
	}
	if account.Account == nil {
		return fmt.Errorf("%w: codex is not signed in", backend.ErrBilling)
	}
	if account.Account.Type != "chatgpt" {
		return fmt.Errorf("%w: codex is signed in with %q", backend.ErrBilling, account.Account.Type)
	}
	var limits struct {
		RateLimits rateLimits `json:"rateLimits"`
	}
	if err := c.call(ctx, "account/rateLimits/read", map[string]any{}, &limits); err == nil {
		c.mu.Lock()
		c.limits = limits.RateLimits
		c.mu.Unlock()
	}
	return nil
}

// limit refuses a check once a window of the plan is used up, so codex never moves on to purchased credits.
func (c *conn) limit() error {
	c.mu.Lock()
	limits := c.limits
	c.mu.Unlock()
	for _, w := range []*window{limits.Primary, limits.Secondary} {
		if w != nil && w.UsedPercent >= fullUse {
			return &backend.LimitError{ResetsAt: resetTime(w.ResetsAt)}
		}
	}
	if limits.RateLimitReachedType != nil {
		return &backend.LimitError{ResetsAt: resetTime(limits.Primary.resets())}
	}
	return nil
}

func (w *window) resets() int64 {
	if w == nil {
		return 0
	}
	return w.ResetsAt
}

func resetTime(at int64) *time.Time {
	if at == 0 {
		return nil
	}
	t := time.Unix(at, 0)
	return &t
}

func (c *conn) await(ctx context.Context, threadID, turnID string, events <-chan message) (json.RawMessage, error) {
	var answer string
	for {
		select {
		case <-ctx.Done():
			interrupt, cancel := context.WithTimeout(context.Background(), replyWait)
			_ = c.call(interrupt, "turn/interrupt", map[string]any{"threadId": threadID, "turnId": turnID}, nil)
			cancel()
			return nil, ctx.Err()
		case <-c.done:
			return nil, fmt.Errorf("codex: the app-server ended during a check (%v): %s", c.err, c.stderr)
		case event := <-events:
			switch event.Method {
			case "item/started", "item/completed":
				var item struct {
					Item struct {
						Type string `json:"type"`
						Text string `json:"text"`
					} `json:"item"`
				}
				if err := json.Unmarshal(event.Params, &item); err != nil {
					return nil, fmt.Errorf("codex: read an item: %w", err)
				}
				if !allowedItems[item.Item.Type] {
					interrupt, cancel := context.WithTimeout(context.Background(), replyWait)
					_ = c.call(interrupt, "turn/interrupt", map[string]any{"threadId": threadID, "turnId": turnID}, nil)
					cancel()
					return nil, fmt.Errorf("%w: %s", ErrTool, item.Item.Type)
				}
				if event.Method == "item/completed" && item.Item.Type == "agentMessage" {
					answer = item.Item.Text
				}
			case "turn/completed":
				var done struct {
					Turn struct {
						Status string `json:"status"`
						Error  *struct {
							Message        string          `json:"message"`
							CodexErrorInfo json.RawMessage `json:"codexErrorInfo"`
						} `json:"error"`
					} `json:"turn"`
				}
				if err := json.Unmarshal(event.Params, &done); err != nil {
					return nil, fmt.Errorf("codex: read the end of a turn: %w", err)
				}
				if done.Turn.Status != "completed" {
					return nil, c.failure(done.Turn.Status, done.Turn.Error)
				}
				if !json.Valid([]byte(answer)) {
					return nil, fmt.Errorf("codex: the answer is not JSON: %q", answer)
				}
				return json.RawMessage(answer), nil
			}
		}
	}
}

func (c *conn) failure(status string, turnErr *struct {
	Message        string          `json:"message"`
	CodexErrorInfo json.RawMessage `json:"codexErrorInfo"`
}) error {
	if turnErr == nil {
		return fmt.Errorf("codex: the turn ended %s", status)
	}
	var kind string
	_ = json.Unmarshal(turnErr.CodexErrorInfo, &kind)
	switch kind {
	case "usageLimitExceeded", "rateLimitExceeded":
		c.mu.Lock()
		primary := c.limits.Primary
		c.mu.Unlock()
		return &backend.LimitError{ResetsAt: resetTime(primary.resets())}
	case "unauthorized":
		return fmt.Errorf("%w: codex lost its sign-in: %s", backend.ErrBilling, turnErr.Message)
	}
	return fmt.Errorf("codex: the turn ended %s: %s", status, turnErr.Message)
}

func (c *conn) follow(threadID string) <-chan message {
	events := make(chan message, 256)
	c.mu.Lock()
	c.threads[threadID] = events
	c.mu.Unlock()
	return events
}

func (c *conn) unfollow(threadID string) {
	c.mu.Lock()
	delete(c.threads, threadID)
	c.mu.Unlock()
}

// call sends a request and waits for its reply, decoding the result into out when out is not nil.
func (c *conn) call(ctx context.Context, method string, params any, out any) error {
	raw, err := json.Marshal(params)
	if err != nil {
		return fmt.Errorf("codex: encode %s: %w", method, err)
	}
	reply := make(chan message, 1)
	c.mu.Lock()
	c.next++
	id := c.next
	c.replies[id] = reply
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.replies, id)
		c.mu.Unlock()
	}()
	if err := c.send(message{ID: &id, Method: method, Params: raw}); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.done:
		return fmt.Errorf("codex: the app-server ended before answering %s (%v): %s", method, c.err, c.stderr)
	case m := <-reply:
		if m.Error != nil {
			return fmt.Errorf("codex: %s failed: %s", method, m.Error.Message)
		}
		if out == nil {
			return nil
		}
		if err := json.Unmarshal(m.Result, out); err != nil {
			return fmt.Errorf("codex: decode %s: %w", method, err)
		}
		return nil
	}
}

func (c *conn) send(m message) error {
	line, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("codex: encode a message: %w", err)
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if _, err := c.stdin.Write(append(line, '\n')); err != nil {
		return fmt.Errorf("codex: write to the app-server: %w: %s", err, c.stderr)
	}
	return nil
}

// read routes every line of the app-server: replies to their callers, events to their threads, and a refusal to any request it makes.
func (c *conn) read(stdout io.Reader) {
	defer close(c.done)
	reader := bufio.NewReaderSize(stdout, streamLine)
	for {
		line, err := reader.ReadBytes('\n')
		if len(strings.TrimSpace(string(line))) > 0 {
			var m message
			if jsonErr := json.Unmarshal(line, &m); jsonErr != nil {
				c.err = fmt.Errorf("codex: a line is not JSON: %w", jsonErr)
				return
			}
			c.route(m)
		}
		if err != nil {
			if err != io.EOF {
				c.err = err
			}
			return
		}
	}
}

func (c *conn) route(m message) {
	switch {
	case m.ID != nil && m.Method == "":
		c.mu.Lock()
		reply := c.replies[*m.ID]
		c.mu.Unlock()
		if reply != nil {
			reply <- m
		}
	case m.ID != nil:
		_ = c.send(message{ID: m.ID, Result: json.RawMessage(`{"decision":"decline"}`)})
	case m.Method == "account/rateLimits/updated":
		var update struct {
			RateLimits rateLimits `json:"rateLimits"`
		}
		if json.Unmarshal(m.Params, &update) == nil {
			c.mu.Lock()
			c.limits = update.RateLimits
			c.mu.Unlock()
		}
	case m.Method == "item/started" || m.Method == "item/completed" || m.Method == "turn/completed":
		var target struct {
			ThreadID string `json:"threadId"`
		}
		if json.Unmarshal(m.Params, &target) != nil || target.ThreadID == "" {
			return
		}
		c.mu.Lock()
		events := c.threads[target.ThreadID]
		c.mu.Unlock()
		if events != nil {
			select {
			case events <- m:
			default:
			}
		}
	}
}

func (c *conn) close() error {
	_ = c.stdin.Close()
	select {
	case <-c.done:
	case <-time.After(closeGrace):
		_ = c.cmd.Process.Kill()
	}
	err := c.cmd.Wait()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return fmt.Errorf("codex: wait for the app-server: %w", err)
	}
	return nil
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
