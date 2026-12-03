package web

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"proofreader/internal/backend"
	"proofreader/internal/check"
)

const key = "0123456789abcdef0123456789abcdef"

type fake struct {
	got    []string
	locale string
	result []check.Paragraph
	err    error
}

func (f *fake) Check(ctx context.Context, paragraphs []string, locale string) ([]check.Paragraph, error) {
	f.got = paragraphs
	f.locale = locale
	return f.result, f.err
}

func (f *fake) Forget(sentence, locale, original string) error {
	f.got = []string{sentence, original}
	f.locale = locale
	return f.err
}

func (f *fake) Answers() (int, int, error) {
	return 3, 1, f.err
}

func post(t *testing.T, s *Server, auth, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/v1/check", strings.NewReader(body))
	if auth != "" {
		request.Header.Set("Authorization", auth)
	}
	response := httptest.NewRecorder()
	s.Handler().ServeHTTP(response, request)
	return response
}

func server(f *fake) *Server {
	return &Server{AccessKey: key, Service: f, CheckTimeout: time.Second}
}

func TestCheckAnswersWithTheIssuesOfEachParagraph(t *testing.T) {
	f := &fake{result: []check.Paragraph{{Issues: []check.Issue{{Start: 16, End: 22, Original: "amanha", Suggestion: "amanhã", Kind: "spelling", Reason: "Leva til."}}}}}
	response := post(t, server(f), "Bearer "+key, `{"paragraphs":["Eu vou na praia amanha."]}`)
	if response.Code != http.StatusOK {
		t.Fatalf("status %d, want 200: %s", response.Code, response.Body)
	}
	want := `{"paragraphs":[{"issues":[{"start":16,"end":22,"original":"amanha","suggestion":"amanhã","kind":"spelling","reason":"Leva til."}]}]}`
	if got := strings.TrimSpace(response.Body.String()); got != want {
		t.Fatalf("body %s, want %s", got, want)
	}
	if len(f.got) != 1 || f.got[0] != "Eu vou na praia amanha." || f.locale != "pt-BR" {
		t.Fatalf("service received %q in %q, want the paragraph in pt-BR, the default", f.got, f.locale)
	}
}

func TestCheckPassesTheLocaleTheExtensionAsksFor(t *testing.T) {
	f := &fake{result: []check.Paragraph{{Issues: []check.Issue{}}}}
	if response := post(t, server(f), "Bearer "+key, `{"paragraphs":["She dont"],"locale":"en"}`); response.Code != http.StatusOK || f.locale != "en" {
		t.Fatalf("status %d, locale %q, want 200 and en", response.Code, f.locale)
	}
}

func TestCheckRefusesAMissingOrWrongKey(t *testing.T) {
	for _, auth := range []string{"", key, "Bearer wrong", "Basic " + key} {
		f := &fake{}
		response := post(t, server(f), auth, `{"paragraphs":["x"]}`)
		if response.Code != http.StatusUnauthorized {
			t.Errorf("authorization %q: status %d, want 401", auth, response.Code)
		}
		if f.got != nil {
			t.Errorf("authorization %q reached the service", auth)
		}
	}
}

func TestCheckRefusesRequestsOutsideTheLimits(t *testing.T) {
	many := `"x"` + strings.Repeat(`,"x"`, check.MaxParagraphs)
	cases := map[string]struct {
		body   string
		status int
	}{
		"not JSON":             {`paragraphs`, http.StatusBadRequest},
		"unknown field":        {`{"paragraphs":["x"],"extra":1}`, http.StatusBadRequest},
		"no paragraph":         {`{"paragraphs":[]}`, http.StatusBadRequest},
		"too many paragraphs":  {`{"paragraphs":[` + many + `]}`, http.StatusBadRequest},
		"blank paragraph":      {`{"paragraphs":["  "]}`, http.StatusBadRequest},
		"paragraph too long":   {`{"paragraphs":["` + strings.Repeat("é", check.MaxParagraphChars+1) + `"]}`, http.StatusBadRequest},
		"body over the limit":  {`{"paragraphs":["` + strings.Repeat("a", maxBody) + `"]}`, http.StatusRequestEntityTooLarge},
		"unknown locale":       {`{"paragraphs":["x"],"locale":"fr"}`, http.StatusBadRequest},
		"longest paragraph ok": {`{"paragraphs":["` + strings.Repeat("é", check.MaxParagraphChars) + `"]}`, http.StatusOK},
	}
	for name, c := range cases {
		f := &fake{result: []check.Paragraph{{Issues: []check.Issue{}}}}
		if response := post(t, server(f), "Bearer "+key, c.body); response.Code != c.status {
			t.Errorf("%s: status %d, want %d: %s", name, response.Code, c.status, response.Body)
		}
	}
}

func TestCheckTellsTheExtensionWhyItFailed(t *testing.T) {
	resets := time.Date(2026, 11, 30, 15, 0, 0, 0, time.UTC)
	cases := []struct {
		err    error
		status int
		body   string
	}{
		{check.ErrRateLimited, http.StatusTooManyRequests, `{"error":"rate_limited"}`},
		{&backend.LimitError{ResetsAt: &resets}, http.StatusTooManyRequests, `{"error":"subscription_limit","resets_at":"2026-11-30T15:00:00Z"}`},
		{&backend.LimitError{}, http.StatusTooManyRequests, `{"error":"subscription_limit"}`},
		{check.ErrBlocked, http.StatusServiceUnavailable, `{"error":"billing_guard"}`},
		{errors.New("claude died"), http.StatusBadGateway, `{"error":"check_failed"}`},
	}
	for _, c := range cases {
		response := post(t, server(&fake{err: c.err}), "Bearer "+key, `{"paragraphs":["x"]}`)
		if response.Code != c.status || strings.TrimSpace(response.Body.String()) != c.body {
			t.Errorf("%v: status %d body %s, want %d %s", c.err, response.Code, response.Body, c.status, c.body)
		}
	}
}

func TestHealthAnswersWithoutAKey(t *testing.T) {
	response := httptest.NewRecorder()
	server(&fake{}).Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", response.Code)
	}
}

func send(t *testing.T, s *Server, method, path, auth, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if auth != "" {
		request.Header.Set("Authorization", auth)
	}
	response := httptest.NewRecorder()
	s.Handler().ServeHTTP(response, request)
	return response
}

func TestForgetDropsWhatTheServerRemembersForASentence(t *testing.T) {
	f := &fake{}
	s := &Server{AccessKey: key, Service: f, CheckTimeout: time.Second}
	response := send(t, s, http.MethodPost, "/v1/forget", "Bearer "+key, `{"paragraph":"Eu vou amanha.","locale":"pt-BR","original":"amanha"}`)
	if response.Code != http.StatusNoContent || f.got[0] != "Eu vou amanha." || f.got[1] != "amanha" || f.locale != "pt-BR" {
		t.Fatalf("status %d, got %v %s", response.Code, f.got, f.locale)
	}
	if send(t, s, http.MethodPost, "/v1/forget", "Bearer wrong", `{"paragraph":"x","locale":"pt-BR"}`).Code != http.StatusUnauthorized {
		t.Fatal("forget accepted a wrong key")
	}
	if send(t, s, http.MethodPost, "/v1/forget", "Bearer "+key, `{"paragraph":"","locale":"pt-BR"}`).Code != http.StatusBadRequest {
		t.Fatal("forget accepted an empty paragraph")
	}
}

func TestStatsSaysHowManySentencesCameFromMemory(t *testing.T) {
	s := &Server{AccessKey: key, Service: &fake{}, CheckTimeout: time.Second}
	response := send(t, s, http.MethodGet, "/v1/stats", "Bearer "+key, "")
	if response.Code != http.StatusOK || strings.TrimSpace(response.Body.String()) != `{"days":7,"memory":3,"model":1}` {
		t.Fatalf("status %d, body %s", response.Code, response.Body.String())
	}
	if send(t, s, http.MethodGet, "/v1/stats", "", "").Code != http.StatusUnauthorized {
		t.Fatal("stats answered without a key")
	}
}
