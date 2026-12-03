package codex

import (
	"bufio"
	"bytes"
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

type fixture struct {
	Initialize    json.RawMessage `json:"initialize"`
	Account       json.RawMessage `json:"account"`
	Thread        json.RawMessage `json:"thread"`
	Turn          json.RawMessage `json:"turn"`
	Notifications []struct {
		Method string          `json:"method"`
		Params json.RawMessage `json:"params"`
	} `json:"notifications"`
}

func TestMain(m *testing.M) {
	if os.Getenv("FAKE_CODEX_FIXTURE") != "" {
		fake()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// fake answers like codex app-server, replaying a captured session and bending it for the case named in FAKE_CODEX_CASE.
func fake() {
	var f fixture
	data, _ := os.ReadFile(os.Getenv("FAKE_CODEX_FIXTURE"))
	_ = json.Unmarshal(data, &f)
	record, _ := os.OpenFile(os.Getenv("FAKE_CODEX_RECORD"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	defer record.Close()
	args, _ := json.Marshal(map[string]any{"args": os.Args[1:], "env": os.Environ()})
	fmt.Fprintln(record, string(args))
	which := os.Getenv("FAKE_CODEX_CASE")
	out := bufio.NewWriter(os.Stdout)
	flat := func(raw json.RawMessage) string {
		var b bytes.Buffer
		_ = json.Compact(&b, raw)
		return b.String()
	}
	reply := func(id json.RawMessage, result json.RawMessage) {
		fmt.Fprintf(out, `{"id":%s,"result":%s}`+"\n", id, flat(result))
		out.Flush()
	}
	notify := func(method string, params json.RawMessage) {
		fmt.Fprintf(out, `{"method":%q,"params":%s}`+"\n", method, flat(params))
		out.Flush()
	}
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<20), 1<<20)
	for in.Scan() {
		var m struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		_ = json.Unmarshal(in.Bytes(), &m)
		fmt.Fprintln(record, in.Text())
		limits := `{"rateLimits":{"primary":{"usedPercent":0,"windowDurationMins":43200,"resetsAt":1798854434},"secondary":null,"credits":{"hasCredits":false},"rateLimitReachedType":null}}`
		if which == "used up" {
			limits = `{"rateLimits":{"primary":{"usedPercent":100,"windowDurationMins":43200,"resetsAt":1798854434},"secondary":null,"credits":{"hasCredits":true},"rateLimitReachedType":null}}`
		}
		switch m.Method {
		case "initialize":
			reply(m.ID, f.Initialize)
		case "account/read":
			account := f.Account
			if which == "api key" {
				account = json.RawMessage(`{"account":{"type":"apiKey"},"requiresOpenaiAuth":true}`)
			}
			reply(m.ID, account)
		case "account/rateLimits/read":
			reply(m.ID, json.RawMessage(limits))
		case "thread/start":
			thread := string(f.Thread)
			switch which {
			case "other model":
				thread = strings.ReplaceAll(thread, `"model": "gpt-6-luna"`, `"model": "gpt-6.1-sol"`)
			case "own instructions":
				thread = strings.Replace(thread, `"instructionSources": []`, `"instructionSources": ["/home/person/.codex/AGENTS.md"]`, 1)
			}
			reply(m.ID, json.RawMessage(thread))
		case "turn/start":
			reply(m.ID, f.Turn)
			for _, n := range f.Notifications {
				params := n.Params
				if which == "tool" && n.Method == "item/completed" && strings.Contains(string(params), `"agentMessage"`) {
					notify("item/started", json.RawMessage(strings.Replace(string(params), `"type": "agentMessage"`, `"type": "commandExecution"`, 1)))
					break
				}
				if which == "limit" && n.Method == "turn/completed" {
					params = json.RawMessage(strings.Replace(strings.Replace(string(params), `"status": "completed"`, `"status": "failed"`, 1),
						`"error": null`, `"error": {"message": "You've hit your usage limit.", "codexErrorInfo": "usageLimitExceeded"}`, 1))
				}
				notify(n.Method, params)
			}
		case "turn/interrupt":
			reply(m.ID, json.RawMessage(`{}`))
		}
	}
}

type run struct {
	server *Server
	record string
}

func stub(t *testing.T, which string) run {
	t.Helper()
	fixture, err := filepath.Abs("../../testdata/codex-check.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	record := filepath.Join(dir, "seen")
	setup := backend.Setup{
		Binary: os.Args[0], Model: "gpt-6-luna", SystemPrompt: "proofread prompt", Schema: `{"type":"object"}`, Dir: dir,
		Env: []string{"FAKE_CODEX_FIXTURE=" + fixture, "FAKE_CODEX_RECORD=" + record, "FAKE_CODEX_CASE=" + which, "LISTED=yes"},
	}
	server, err := New(setup)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { server.Close() })
	return run{server: server, record: record}
}

func check(r run) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return r.server.Check(ctx, `{"paragraphs": ["Eu vou amanha na praia."]}`)
}

func seen(t *testing.T, r run) (map[string]any, map[string]map[string]any) {
	t.Helper()
	data, err := os.ReadFile(r.record)
	if err != nil {
		t.Fatalf("read record: %v", err)
	}
	var start map[string]any
	requests := map[string]map[string]any{}
	for i, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("record line %d: %v", i, err)
		}
		if i == 0 {
			start = m
			continue
		}
		if method, ok := m["method"].(string); ok {
			params, _ := m["params"].(map[string]any)
			requests[method] = params
		}
	}
	return start, requests
}

func TestCheckReturnsTheAnswerOfAnEphemeralThreadHeldToTheSchema(t *testing.T) {
	r := stub(t, "")
	answer, err := check(r)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	var out struct {
		Paragraphs []struct {
			Edits []struct{ Original, Suggestion string } `json:"edits"`
		} `json:"paragraphs"`
	}
	if err := json.Unmarshal(answer, &out); err != nil || out.Paragraphs[0].Edits[0].Suggestion != "amanhã" {
		t.Fatalf("answer %s (%v)", answer, err)
	}
	_, requests := seen(t, r)
	thread := requests["thread/start"]
	if thread["ephemeral"] != true || thread["baseInstructions"] != "proofread prompt" || thread["model"] != "gpt-6-luna" ||
		thread["approvalPolicy"] != "never" || thread["sandbox"] != "read-only" {
		t.Fatalf("thread/start %v", thread)
	}
	turn := requests["turn/start"]
	if turn["effort"] != "medium" || fmt.Sprint(turn["outputSchema"]) != "map[type:object]" {
		t.Fatalf("turn/start %v", turn)
	}
}

func TestStartTurnsEveryToolOffAndAllowsOnlyAChatGPTLogin(t *testing.T) {
	r := stub(t, "")
	if _, err := check(r); err != nil {
		t.Fatalf("Check: %v", err)
	}
	start, _ := seen(t, r)
	args := strings.Join(toStrings(start["args"]), " ")
	if !strings.HasPrefix(args, "app-server ") || !strings.Contains(args, `forced_login_method="chatgpt"`) || !strings.Contains(args, `web_search="disabled"`) {
		t.Fatalf("args %s", args)
	}
	for _, feature := range Off {
		if !strings.Contains(args, "--disable "+feature) {
			t.Errorf("feature %s left on", feature)
		}
	}
	var env []string
	for _, kv := range toStrings(start["env"]) {
		if !strings.HasPrefix(strings.ToUpper(kv), "SYSTEMROOT=") {
			env = append(env, kv)
		}
	}
	if len(env) != 4 || env[3] != "LISTED=yes" {
		t.Fatalf("env %v", env)
	}
}

func TestCheckRefusesWhatWouldNotRunOnTheChatGPTPlan(t *testing.T) {
	for _, which := range []string{"api key", "other model"} {
		t.Run(which, func(t *testing.T) {
			if _, err := check(stub(t, which)); !errors.Is(err, backend.ErrBilling) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestCheckRefusesAThreadThatLoadedThePersonsOwnInstructions(t *testing.T) {
	if _, err := check(stub(t, "own instructions")); err == nil || !strings.Contains(err.Error(), "own instructions") {
		t.Fatalf("got %v", err)
	}
}

func TestCheckStopsATurnThatReachesForATool(t *testing.T) {
	r := stub(t, "tool")
	if _, err := check(r); !errors.Is(err, ErrTool) {
		t.Fatalf("got %v", err)
	}
	if _, requests := seen(t, r); requests["turn/interrupt"] == nil {
		t.Fatal("the turn was not interrupted")
	}
}

func TestAUsedUpPlanIsALimitBeforeAndDuringATurn(t *testing.T) {
	var limit *backend.LimitError
	r := stub(t, "used up")
	if _, err := check(r); !errors.As(err, &limit) || limit.ResetsAt == nil || limit.ResetsAt.Unix() != 1798854434 {
		t.Fatalf("used-up plan: %v", err)
	}
	if _, requests := seen(t, r); requests["thread/start"] != nil {
		t.Fatal("a thread started on a used-up plan")
	}
	if _, err := check(stub(t, "limit")); !errors.As(err, &limit) {
		t.Fatalf("limit during the turn: %v", err)
	}
}

func TestTheServerAnswersSeveralChecksAndStartsAgainAfterItEnds(t *testing.T) {
	r := stub(t, "")
	for i := range 2 {
		if _, err := check(r); err != nil {
			t.Fatalf("check %d: %v", i, err)
		}
	}
	r.server.conn.cmd.Process.Kill()
	<-r.server.conn.done
	if _, err := check(r); err != nil {
		t.Fatalf("after the app-server ended: %v", err)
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

func TestSessionEnvDropsEveryWayToBillAnAPIKey(t *testing.T) {
	got := SessionEnv([]string{"PATH=/bin", "OPENAI_API_KEY=sk-1", "CODEX_API_KEY=sk-2", "codex_access_token=t", "OPENAI_BASE_URL=https://x", "HOME=/home/person"})
	if strings.Join(got, " ") != "PATH=/bin HOME=/home/person" {
		t.Fatalf("got %v", got)
	}
}
