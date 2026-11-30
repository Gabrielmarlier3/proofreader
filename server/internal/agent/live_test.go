//go:build live

package agent

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"proofreader"
)

func liveConfig(t *testing.T) Config {
	t.Helper()
	binary, model, home := os.Getenv("LIVE_CLAUDE_BINARY"), os.Getenv("LIVE_CLAUDE_MODEL"), os.Getenv("LIVE_CLAUDE_HOME")
	if binary == "" || model == "" || home == "" {
		t.Fatal("LIVE_CLAUDE_BINARY, LIVE_CLAUDE_MODEL and LIVE_CLAUDE_HOME are required")
	}
	work := filepath.Join(home, "work")
	if err := os.MkdirAll(work, 0o700); err != nil {
		t.Fatalf("create working directory: %v", err)
	}
	env := []string{
		"PATH=/usr/local/bin:/usr/bin:/bin",
		"HOME=" + home,
		"SHELL=/bin/sh",
		"DISABLE_AUTOUPDATER=1",
		"CLAUDE_CODE_DISABLE_AUTO_MEMORY=1",
		"CLAUDE_CODE_DISABLE_CLAUDE_MDS=1",
		"CLAUDE_CODE_MAX_RETRIES=2",
	}
	if tokenFile := os.Getenv("LIVE_CLAUDE_TOKEN_FILE"); tokenFile != "" {
		token, err := os.ReadFile(tokenFile)
		if err != nil {
			t.Fatalf("read token file: %v", err)
		}
		env = append(env, "CLAUDE_CONFIG_DIR="+filepath.Join(home, ".claude"), "CLAUDE_CODE_OAUTH_TOKEN="+strings.TrimSpace(string(token)))
	} else {
		login := os.Getenv("LIVE_CLAUDE_CONFIG_DIR")
		if login == "" {
			t.Fatal("LIVE_CLAUDE_TOKEN_FILE or LIVE_CLAUDE_CONFIG_DIR is required")
		}
		env = append(env, "CLAUDE_CONFIG_DIR="+login)
	}
	return Config{Binary: binary, Model: model, SystemPrompt: proofreader.SystemPrompt, Schema: proofreader.EditsSchema, Dir: work, Env: env}
}

func memory(t *testing.T, process *Process) string {
	t.Helper()
	status, err := os.ReadFile("/proc/" + strconv.Itoa(process.cmd.Process.Pid) + "/status")
	if err != nil {
		t.Fatalf("read process status: %v", err)
	}
	for _, line := range strings.Split(string(status), "\n") {
		if strings.HasPrefix(line, "VmRSS") {
			return strings.TrimSpace(strings.TrimPrefix(line, "VmRSS:"))
		}
	}
	return "unknown"
}

func TestLiveCheckOnAWaitingProcessFindsTheErrorsAndReportsItsTimes(t *testing.T) {
	texts := []struct {
		input string
		want  []string
	}{
		{`{"reason_language":"Brazilian Portuguese","paragraphs":["Eu vou na praia amanha com os menino."]}`, []string{"amanhã", "meninos"}},
		{`{"reason_language":"Brazilian Portuguese","paragraphs":["She dont like it, and we was late."]}`, []string{"were"}},
		{`{"reason_language":"English","paragraphs":["Eu vou na praia amanha com os menino."]}`, []string{"amanhã", "meninos"}},
		{`{"reason_language":"English","paragraphs":["Their going to the store tomorow."]}`, []string{"tomorrow"}},
		{`{"reason_language":"Brazilian Portuguese","paragraphs":["Tudo certo por aqui, vc vem hoje?"]}`, nil},
	}
	for i, text := range texts {
		process, err := Start(liveConfig(t))
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
		time.Sleep(5 * time.Second)
		idle := memory(t, process)
		asked := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		output, err := process.Check(ctx, text.input)
		cancel()
		if err != nil {
			t.Fatalf("text %d: %v", i+1, err)
		}
		for _, want := range text.want {
			if !strings.Contains(string(output), want) {
				t.Errorf("text %d: output %s does not suggest %q", i+1, output, want)
			}
		}
		if text.want == nil && strings.Contains(string(output), `"original"`) {
			t.Errorf("text %d: output %s flags a text without errors", i+1, output)
		}
		t.Logf("text %d, answered %s after the question, idle memory %s: %s", i+1, time.Since(asked).Round(10*time.Millisecond), idle, output)
		if err := process.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
	}
}
