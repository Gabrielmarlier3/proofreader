//go:build unix

package agent

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type stub struct {
	config Config
	record string
}

func stubClaude(t *testing.T, script string) stub {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "claude")
	record := filepath.Join(dir, "seen")
	header := "#!/bin/sh\ndir=" + dir + "\nrecord=" + record + "\n"
	if err := os.WriteFile(path, []byte(header+script+"\n"), 0o755); err != nil {
		t.Fatalf("write stub: %v", err)
	}
	return stub{
		record: record,
		config: Config{Binary: path, Model: "haiku", SystemPrompt: "proofread prompt", Schema: `{"type":"object"}`, Dir: dir, Env: []string{"PATH=/usr/bin:/bin", "LISTED=yes"}},
	}
}

func replay(t *testing.T, fixture string) stub {
	t.Helper()
	path, err := filepath.Abs(filepath.Join("../../testdata", fixture))
	if err != nil {
		t.Fatalf("fixture path: %v", err)
	}
	return stubClaude(t, `IFS= read -r line
printf '%s\n' "$line" > "$record"
cat "`+path+`"
while IFS= read -r line; do :; done`)
}

func start(t *testing.T, s stub) *Process {
	t.Helper()
	process, err := Start(s.config)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	return process
}

func read(t *testing.T, path string) string {
	t.Helper()
	seen, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read record: %v", err)
	}
	return string(seen)
}

func TestCheckReturnsTheStructuredOutputOfTheTurn(t *testing.T) {
	s := replay(t, "claude-check-one.jsonl")
	process := start(t, s)
	output, err := process.Check(context.Background(), `{"paragraphs":["texto"]}`)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !strings.Contains(string(output), `"suggestion":"relatório"`) {
		t.Fatalf("output = %s, want the edits of the captured turn", output)
	}
	if err := process.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if want := `{"type":"user","message":{"role":"user","content":"{\"paragraphs\":[\"texto\"]}"},"parent_tool_use_id":null}` + "\n"; read(t, s.record) != want {
		t.Fatalf("claude received %s, want %s", read(t, s.record), want)
	}
}

func TestStartGivesClaudeNoToolTheSchemaAndTheSubscriptionModel(t *testing.T) {
	s := stubClaude(t, `for arg in "$@"; do printf '[%s]\n' "$arg"; done > "$record"`)
	process := start(t, s)
	if err := process.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	seen := read(t, s.record)
	for _, want := range []string{"[-p]", "[--input-format]\n[stream-json]", "[--output-format]\n[stream-json]", "[--model]\n[haiku]", "[--tools]\n[]\n", "[--permission-mode]\n[dontAsk]", "[--permission-prompts]\n[none]", "[--restricted]", "[--safe-mode]", "[--strict-mcp-config]", "[--no-session-persistence]", `[--json-schema]` + "\n" + `[{"type":"object"}]`, "[--system-prompt]\n[proofread prompt]"} {
		if !strings.Contains(seen, want) {
			t.Errorf("claude did not receive %q; it received:\n%s", want, seen)
		}
	}
	if strings.Contains(seen, "[--allowedTools]") {
		t.Errorf("claude received an allowed tool list:\n%s", seen)
	}
}

func TestStartGivesClaudeOnlyTheEnvironmentListed(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "must-not-leak")
	s := stubClaude(t, `env > "$record"`)
	process := start(t, s)
	if err := process.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	seen := read(t, s.record)
	if strings.Contains(seen, "ANTHROPIC_API_KEY") {
		t.Fatalf("claude inherited the API key of the parent process: %s", seen)
	}
	if !strings.Contains(seen, "LISTED=yes") {
		t.Fatalf("claude did not receive the listed environment: %s", seen)
	}
}

func TestCheckRefusesATurnPaidByAnAPIKey(t *testing.T) {
	process := start(t, replay(t, "claude-api-key.jsonl"))
	_, err := process.Check(context.Background(), "text")
	if !errors.Is(err, ErrBilling) {
		t.Fatalf("Check returned %v, want ErrBilling", err)
	}
	if err := process.Kill(); err != nil {
		t.Fatalf("Kill: %v", err)
	}
}

func TestCheckRefusesAModelOtherThanTheConfiguredOne(t *testing.T) {
	s := replay(t, "claude-check-one.jsonl")
	s.config.Model = "sonnet"
	process := start(t, s)
	_, err := process.Check(context.Background(), "text")
	if !errors.Is(err, ErrBilling) {
		t.Fatalf("Check returned %v, want ErrBilling", err)
	}
	if err := process.Kill(); err != nil {
		t.Fatalf("Kill: %v", err)
	}
}

func TestCheckFailsWithWhatClaudeWroteWhenItDiesDuringTheTurn(t *testing.T) {
	process := start(t, stubClaude(t, `IFS= read -r line; echo 'not logged in' >&2; exit 1`))
	_, err := process.Check(context.Background(), "text")
	if err == nil || !strings.Contains(err.Error(), "not logged in") {
		t.Fatalf("Check returned %v, want an error that carries what claude wrote", err)
	}
	if err := process.Close(); err == nil {
		t.Fatal("Close returned nil, want the exit error of claude")
	}
}

func TestKillEndsAnAbandonedCheckAtOnce(t *testing.T) {
	process := start(t, stubClaude(t, `IFS= read -r line; sleep 60`))
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err := process.Check(ctx, "text")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Check returned %v, want context.DeadlineExceeded", err)
	}
	started := time.Now()
	if err := process.Kill(); err != nil {
		t.Fatalf("Kill: %v", err)
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("Kill took %s to end the process", elapsed)
	}
}

func TestCloseLetsAnIdleProcessLeaveByItself(t *testing.T) {
	process := start(t, stubClaude(t, `while IFS= read -r line; do :; done`))
	started := time.Now()
	if err := process.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if elapsed := time.Since(started); elapsed > closeGrace {
		t.Fatalf("Close took %s, want the process to leave when stdin closes", elapsed)
	}
}

func alive(pid int) bool {
	stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return syscall.Kill(pid, 0) == nil
	}
	fields := strings.Fields(string(stat))
	return len(fields) > 2 && fields[2] != "Z"
}

func TestKillAlsoEndsWhatClaudeStarted(t *testing.T) {
	s := stubClaude(t, `sleep 60 &
echo $! > "$record"
IFS= read -r line
sleep 60`)
	process := start(t, s)
	var child int
	deadline := time.Now().Add(2 * time.Second)
	for child == 0 && time.Now().Before(deadline) {
		if seen, err := os.ReadFile(s.record); err == nil {
			child, _ = strconv.Atoi(strings.TrimSpace(string(seen)))
		}
		time.Sleep(10 * time.Millisecond)
	}
	if child == 0 {
		t.Fatal("the stub did not report the process it started")
	}
	if err := process.Kill(); err != nil {
		t.Fatalf("Kill: %v", err)
	}
	for deadline = time.Now().Add(2 * time.Second); alive(child); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("process %d started by claude is still running after Kill", child)
		}
	}
}
