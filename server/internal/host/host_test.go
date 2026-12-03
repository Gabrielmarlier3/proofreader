package host

import (
	"context"
	"encoding/json"
	"io"
	"sync"
	"testing"
	"time"

	"proofreader/internal/check"
	"proofreader/internal/nativemsg"
)

type fake struct {
	mu      sync.Mutex
	locales []string
	stopped chan struct{}
}

func (f *fake) Check(ctx context.Context, paragraphs []string, locale string) ([]check.Paragraph, error) {
	f.mu.Lock()
	f.locales = append(f.locales, locale)
	f.mu.Unlock()
	if paragraphs[0] == "block" {
		<-ctx.Done()
		if f.stopped != nil {
			close(f.stopped)
		}
		return nil, ctx.Err()
	}
	return []check.Paragraph{{Issues: []check.Issue{{Start: 0, End: 6, Original: paragraphs[0][:6], Suggestion: "x", Kind: "spelling", Reason: "r"}}}}, nil
}

func (f *fake) Forget(sentence, locale, original string) error {
	f.mu.Lock()
	f.locales = append(f.locales, "forget:"+locale+":"+original)
	f.mu.Unlock()
	return nil
}

type session struct {
	t       *testing.T
	in      *nativemsg.Writer
	inPipe  *io.PipeWriter
	out     *io.PipeReader
	stopped chan error
}

func open(t *testing.T, service Checker) *session {
	t.Helper()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	h := &Host{Service: service, Status: func() any { return map[string]string{"version": "test"} }, CheckTimeout: 5 * time.Second}
	s := &session{t: t, in: nativemsg.NewWriter(inW), inPipe: inW, out: outR, stopped: make(chan error, 1)}
	go func() { s.stopped <- h.Serve(inR, outW); outW.Close() }()
	return s
}

func (s *session) send(v any) {
	s.t.Helper()
	if err := s.in.Write(v); err != nil {
		s.t.Fatalf("send: %v", err)
	}
}

func (s *session) receive() map[string]any {
	s.t.Helper()
	message, err := nativemsg.Read(s.out)
	if err != nil {
		s.t.Fatalf("receive: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(message, &got); err != nil {
		s.t.Fatalf("reply is not JSON: %s", message)
	}
	return got
}

func (s *session) close() error {
	s.inPipe.Close()
	select {
	case err := <-s.stopped:
		return err
	case <-time.After(3 * time.Second):
		s.t.Fatal("Serve did not return after the browser closed the pipe")
		return nil
	}
}

func TestHostAnswersStatusAndChecksByID(t *testing.T) {
	service := &fake{}
	s := open(t, service)
	s.send(map[string]any{"id": "s1", "type": "status"})
	if got := s.receive(); got["id"] != "s1" || got["ok"] != true || got["status"].(map[string]any)["version"] != "test" {
		t.Fatalf("status reply = %v", got)
	}
	s.send(map[string]any{"id": "c1", "type": "check", "paragraphs": []string{"amanha cedo"}, "locale": "en"})
	got := s.receive()
	issues := got["paragraphs"].([]any)[0].(map[string]any)["issues"].([]any)
	if got["id"] != "c1" || got["ok"] != true || issues[0].(map[string]any)["original"] != "amanha" {
		t.Fatalf("check reply = %v", got)
	}
	if err := s.close(); err != nil {
		t.Fatalf("Serve: %v", err)
	}
	if len(service.locales) != 1 || service.locales[0] != "en" {
		t.Fatalf("service got locales %v, want [en]", service.locales)
	}
}

func TestHostRefusesWhatItCannotCheck(t *testing.T) {
	s := open(t, &fake{})
	for _, bad := range []map[string]any{
		{"id": "a", "type": "check", "paragraphs": []string{"  "}},
		{"id": "b", "type": "check", "paragraphs": []string{"x"}, "locale": "fr"},
		{"id": "c", "type": "dance"},
		{"type": "status"},
	} {
		s.send(bad)
		if got := s.receive(); got["ok"] == true || got["error"] != "invalid_request" {
			t.Fatalf("reply to %v = %v, want invalid_request", bad, got)
		}
	}
	if err := s.close(); err != nil {
		t.Fatalf("Serve: %v", err)
	}
}

func TestHostAbortsTheCheckNamedByTheExtension(t *testing.T) {
	s := open(t, &fake{})
	s.send(map[string]any{"id": "slow", "type": "check", "paragraphs": []string{"block"}})
	s.send(map[string]any{"id": "slow", "type": "abort"})
	if got := s.receive(); got["id"] != "slow" || got["error"] != "aborted" {
		t.Fatalf("reply = %v, want slow aborted", got)
	}
	if err := s.close(); err != nil {
		t.Fatalf("Serve: %v", err)
	}
}

func TestHostCancelsRunningChecksWhenTheBrowserLeaves(t *testing.T) {
	service := &fake{stopped: make(chan struct{})}
	s := open(t, service)
	s.send(map[string]any{"id": "slow", "type": "check", "paragraphs": []string{"block"}})
	time.Sleep(50 * time.Millisecond)
	go func() { _, _ = io.Copy(io.Discard, s.out) }()
	if err := s.close(); err != nil {
		t.Fatalf("Serve: %v", err)
	}
	select {
	case <-service.stopped:
	case <-time.After(time.Second):
		t.Fatal("the running check was not cancelled")
	}
}

func TestHostWithoutClaudeAnswersEveryCheckWithItsProblem(t *testing.T) {
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	h := &Host{Status: func() any { return map[string]string{"problem": "not_configured"} }, CheckTimeout: time.Second, Unavailable: "not_configured"}
	done := make(chan error, 1)
	go func() { done <- h.Serve(inR, outW); outW.Close() }()
	writer := nativemsg.NewWriter(inW)
	if err := writer.Write(map[string]any{"id": "c1", "type": "check", "paragraphs": []string{"oi"}}); err != nil {
		t.Fatalf("send: %v", err)
	}
	message, err := nativemsg.Read(outR)
	if err != nil {
		t.Fatalf("receive: %v", err)
	}
	if string(message) != `{"id":"c1","ok":false,"error":"not_configured"}` {
		t.Fatalf("reply = %s", message)
	}
	inW.Close()
	if err := <-done; err != nil {
		t.Fatalf("Serve: %v", err)
	}
}

func TestHostForgetsASentenceTheExtensionTurnedDown(t *testing.T) {
	service := &fake{}
	s := open(t, service)
	s.send(map[string]any{"id": "f1", "type": "forget", "paragraphs": []string{"Eu vou amanha."}, "locale": "pt-BR", "original": "amanha"})
	if got := s.receive(); got["id"] != "f1" || got["ok"] != true {
		t.Fatalf("forget reply = %v", got)
	}
	s.send(map[string]any{"id": "f2", "type": "forget", "paragraphs": []string{"a", "b"}, "locale": "pt-BR"})
	if got := s.receive(); got["error"] != "invalid_request" {
		t.Fatalf("forget of two paragraphs = %v", got)
	}
	if err := s.close(); err != nil {
		t.Fatalf("Serve: %v", err)
	}
	if len(service.locales) != 1 || service.locales[0] != "forget:pt-BR:amanha" {
		t.Fatalf("service got %v", service.locales)
	}
}

func TestEachCheckGoesToTheBackendItNamesAndAMissingOneSaysSo(t *testing.T) {
	codex := &fake{}
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	h := &Host{
		For: func(backend string) Checker {
			if backend == "codex" {
				return codex
			}
			return nil
		},
		Status:       func() any { return nil },
		CheckTimeout: 5 * time.Second,
		Unavailable:  "not_configured",
	}
	s := &session{t: t, in: nativemsg.NewWriter(inW), inPipe: inW, out: outR, stopped: make(chan error, 1)}
	go func() { s.stopped <- h.Serve(inR, outW); outW.Close() }()
	s.send(map[string]any{"id": "1", "type": "check", "paragraphs": []string{"amanha cedo"}, "locale": "pt-BR", "backend": "codex"})
	if got := s.receive(); got["ok"] != true {
		t.Fatalf("check on codex: %v", got)
	}
	s.send(map[string]any{"id": "2", "type": "check", "paragraphs": []string{"amanha cedo"}, "locale": "pt-BR", "backend": "copilot"})
	if got := s.receive(); got["error"] != "backend_missing" {
		t.Fatalf("check on a missing backend: %v", got)
	}
	if len(codex.locales) != 1 {
		t.Fatalf("codex got %v", codex.locales)
	}
	s.inPipe.Close()
	<-s.stopped
}
