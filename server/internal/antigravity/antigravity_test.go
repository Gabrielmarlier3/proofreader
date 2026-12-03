package antigravity

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"proofreader/internal/backend"
)

func TestMain(m *testing.M) {
	if os.Getenv("FAKE_AGY_FIXTURE") != "" {
		fake()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// fake stands in for agy: it records what it was given, waits for the turn on stdin and replays a captured run, bent for the case in FAKE_AGY_CASE.
func fake() {
	record, _ := os.OpenFile(os.Getenv("FAKE_AGY_RECORD"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	defer record.Close()
	settings, _ := os.ReadFile(filepath.Join(os.Getenv("HOME"), ".gemini", "antigravity-cli", "settings.json"))
	wd, _ := os.Getwd()
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<20), 1<<20)
	var turn string
	if in.Scan() {
		turn = in.Text()
	}
	seen, _ := json.Marshal(map[string]any{"args": os.Args[1:], "env": os.Environ(), "settings": string(settings), "dir": wd, "turn": turn})
	fmt.Fprintln(record, string(seen))
	data, _ := os.ReadFile(os.Getenv("FAKE_AGY_FIXTURE"))
	which := os.Getenv("FAKE_AGY_CASE")
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		switch {
		case which == "tool" && strings.Contains(line, `"step_type": "agent_response"`):
			line = strings.Replace(line, `"step_type": "agent_response"`, `"step_type": "run_command"`, 1)
		case which == "other model" && strings.Contains(line, `"event": "init"`):
			line = strings.Replace(line, `"permission_mode"`, `"model": "gemini-4-carbon", "permission_mode"`, 1)
		case which == "quota" && strings.Contains(line, `"event": "result"`):
			line = `{"event": "result", "result": {"status": "ERROR", "response": "RESOURCE_EXHAUSTED: weekly quota reached"}}`
		}
		fmt.Println(line)
	}
}

type run struct {
	process *Process
	record  string
	dir     string
}

func stub(t *testing.T, which, model string) run {
	t.Helper()
	fixture, err := filepath.Abs("../../testdata/antigravity-check.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	record := filepath.Join(t.TempDir(), "seen")
	process, err := Start(backend.Setup{
		Binary: os.Args[0], Model: model, SystemPrompt: "proofread prompt", Schema: `{"type":"object"}`, Dir: dir,
		Env: []string{"FAKE_AGY_FIXTURE=" + fixture, "FAKE_AGY_RECORD=" + record, "FAKE_AGY_CASE=" + which, "HOME=/home/person", "LISTED=yes"},
	})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	return run{process: process, record: record, dir: dir}
}

func check(r run) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return r.process.Check(ctx, `{"paragraphs": ["Eu vou amanha na praia."]}`)
}

func seen(t *testing.T, r run) map[string]any {
	t.Helper()
	data, err := os.ReadFile(r.record)
	if err != nil {
		t.Fatalf("read record: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("record: %v", err)
	}
	return m
}

func TestCheckReturnsTheStructuredOutputAndLeavesNoHomeBehind(t *testing.T) {
	r := stub(t, "", "")
	answer, err := check(r)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !strings.Contains(string(answer), `"suggestion": "amanhã"`) {
		t.Fatalf("answer %s", answer)
	}
	got := seen(t, r)
	if !strings.Contains(got["turn"].(string), "proofread prompt") || !strings.Contains(got["turn"].(string), "Eu vou amanha na praia.") {
		t.Fatalf("turn %v", got["turn"])
	}
	if err := r.process.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if entries, _ := os.ReadDir(r.dir); len(entries) != 0 {
		t.Fatalf("left behind %v", entries)
	}
}

func TestStartGivesAgyAHomeOfItsOwnWithEveryToolDenied(t *testing.T) {
	r := stub(t, "", "claude-sonnet-5-5-low")
	if _, err := check(r); err != nil {
		t.Fatalf("Check: %v", err)
	}
	got := seen(t, r)
	args := fmt.Sprint(got["args"])
	for _, want := range []string{"--input-format stream-json", "--output-format stream-json", "--json-schema {\"type\":\"object\"}", "--disable-slash-commands", "--effort low", "--model claude-sonnet-5-5-low"} {
		if !strings.Contains(args, want) {
			t.Errorf("args %s lack %s", args, want)
		}
	}
	settings := got["settings"].(string)
	if !strings.Contains(settings, `"command(*)"`) || !strings.Contains(settings, `"mcp(*)"`) || strings.Contains(settings, "modelProvider") || strings.Contains(settings, "useG1Credits") {
		t.Fatalf("settings %s", settings)
	}
	env := strings.Join(toStrings(got["env"]), " ")
	if strings.Contains(env, "HOME=/home/person") || !strings.Contains(env, "AGY_CLI_DISABLE_AUTO_UPDATE=true") || !strings.Contains(env, "LISTED=yes") {
		t.Fatalf("env %s", env)
	}
	r.process.Close()
}

func TestCheckRefusesAnotherModelAStepThatIsNotAnAnswerAndAUsedUpQuota(t *testing.T) {
	if _, err := check(stub(t, "other model", "claude-sonnet-5-5-low")); !errors.Is(err, backend.ErrBilling) {
		t.Errorf("other model: %v", err)
	}
	if _, err := check(stub(t, "tool", "")); !errors.Is(err, ErrTool) {
		t.Errorf("tool: %v", err)
	}
	var limit *backend.LimitError
	if _, err := check(stub(t, "quota", "")); !errors.As(err, &limit) {
		t.Errorf("quota: %v", err)
	}
}

func TestSessionEnvDropsEveryWayToBillAnAPIKeyOrAProject(t *testing.T) {
	got := SessionEnv([]string{"PATH=/bin", "GEMINI_API_KEY=k", "GOOGLE_CLOUD_PROJECT=p", "AGY_ADC_AUTH=1", "DBUS_SESSION_BUS_ADDRESS=unix:path=/run/bus"})
	if strings.Join(got, " ") != "PATH=/bin DBUS_SESSION_BUS_ADDRESS=unix:path=/run/bus" {
		t.Fatalf("got %v", got)
	}
}

func toStrings(v any) []string {
	list, _ := v.([]any)
	out := make([]string, len(list))
	for i, x := range list {
		out[i], _ = x.(string)
	}
	return out
}
