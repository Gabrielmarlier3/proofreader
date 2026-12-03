package check

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	"proofreader/internal/backend"
)

var batch = []string{
	"Eu vou na praia amanha com os menino.",
	"She dont like it, and we was late.",
	"Tudo certo por aqui, vc vem hoje?",
	"Fazem dois anos que eu moro aqui e nunca fui a praia.",
	"O relatório, foi enviado ontem para o cliente.",
	"Their going to the store tomorow.",
}

func capturedOutput(t *testing.T, fixture string) json.RawMessage {
	t.Helper()
	file, err := os.Open("../../testdata/" + fixture)
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	for scanner.Scan() {
		var event struct {
			Type             string          `json:"type"`
			StructuredOutput json.RawMessage `json:"structured_output"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			t.Fatalf("fixture line: %v", err)
		}
		if event.Type == "result" {
			return event.StructuredOutput
		}
	}
	t.Fatal("fixture has no result")
	return nil
}

type spot struct {
	start, end int
	original   string
	suggestion string
}

func spots(paragraph Paragraph) []spot {
	found := []spot{}
	for _, issue := range paragraph.Issues {
		found = append(found, spot{issue.Start, issue.End, issue.Original, issue.Suggestion})
	}
	return found
}

func TestLocatePlacesTheEditsOfACapturedTurn(t *testing.T) {
	result, err := Locate(batch, capturedOutput(t, "claude-check-batch.jsonl"))
	if err != nil {
		t.Fatalf("Locate: %v", err)
	}
	want := [][]spot{
		{{16, 22, "amanha", "amanhã"}, {27, 36, "os menino", "os meninos"}},
		{{0, 8, "She dont", "She doesn't"}, {22, 28, "we was", "we were"}},
		{},
		{{0, 15, "Fazem dois anos", "Faz dois anos"}},
		{{0, 12, "O relatório,", "O relatório"}},
		{{0, 11, "Their going", "They're going"}, {25, 32, "tomorow", "tomorrow"}},
	}
	for i := range want {
		if got := spots(result[i]); !reflect.DeepEqual(got, want[i]) {
			t.Errorf("paragraph %d: issues %v, want %v", i, got, want[i])
		}
	}
	if result[0].Issues[0].Kind != "spelling" || result[0].Issues[0].Reason == "" {
		t.Fatalf("first issue = %+v, want the kind and the reason claude gave", result[0].Issues[0])
	}
}

func TestLocateCountsPositionsInUTF16Units(t *testing.T) {
	paragraphs := []string{"👍 Ótimo, vê o relatorio"}
	raw := json.RawMessage(`{"paragraphs":[{"index":0,"edits":[{"original":"relatorio","suggestion":"relatório","kind":"spelling","reason":"Leva acento."}]}]}`)
	result, err := Locate(paragraphs, raw)
	if err != nil {
		t.Fatalf("Locate: %v", err)
	}
	if got := spots(result[0]); !reflect.DeepEqual(got, []spot{{15, 24, "relatorio", "relatório"}}) {
		t.Fatalf("issues %v, want relatorio at 15..24 in UTF-16 units", got)
	}
}

func TestLocateDropsEditsThatCannotBeTrusted(t *testing.T) {
	paragraphs := []string{"a casa e a casa", "fim"}
	raw := json.RawMessage(`{"paragraphs":[
		{"index":0,"edits":[
			{"original":"casa","suggestion":"Casa","kind":"spelling","reason":"r"},
			{"original":"casa","suggestion":"Casa","kind":"spelling","reason":"r"},
			{"original":"casa","suggestion":"Casa","kind":"spelling","reason":"r"},
			{"original":"a casa e","suggestion":"a casa é","kind":"grammar","reason":"r"},
			{"original":"não existe","suggestion":"x","kind":"grammar","reason":"r"},
			{"original":"e","suggestion":"e","kind":"grammar","reason":"r"},
			{"original":"","suggestion":"x","kind":"grammar","reason":"r"},
			{"original":"a","suggestion":"A","kind":"style","reason":"r"}
		]},
		{"index":7,"edits":[{"original":"fim","suggestion":"Fim","kind":"spelling","reason":"r"}]}
	]}`)
	result, err := Locate(paragraphs, raw)
	if err != nil {
		t.Fatalf("Locate: %v", err)
	}
	want := []spot{{2, 6, "casa", "Casa"}, {11, 15, "casa", "Casa"}}
	if got := spots(result[0]); !reflect.DeepEqual(got, want) {
		t.Fatalf("issues %v, want each repeated excerpt on its own occurrence and nothing else", got)
	}
	if len(result[1].Issues) != 0 {
		t.Fatalf("second paragraph got %v from an index that does not exist", result[1].Issues)
	}
}

func TestLocateRefusesOutputOutsideTheSchema(t *testing.T) {
	if _, err := Locate([]string{"x"}, json.RawMessage(`{"paragraphs":"x"}`)); err == nil {
		t.Fatal("Locate returned nil, want an error for output outside the schema")
	}
}

type recorder struct {
	inputs []string
	err    error
	output json.RawMessage
}

func (r *recorder) Check(ctx context.Context, input string) (json.RawMessage, error) {
	r.inputs = append(r.inputs, input)
	return r.output, r.err
}

func TestCheckSendsTheParagraphsAsSpacedJSONWithoutEscapingHTML(t *testing.T) {
	r := &recorder{output: json.RawMessage(`{"paragraphs":[{"index":0,"edits":[]}]}`)}
	s := &Service{Checker: r, ChecksPerHour: 10, Now: time.Now}
	if _, err := s.Check(context.Background(), []string{`<b>"oi"</b> & tchau`, "Segunda frase."}, "pt-BR"); err != nil {
		t.Fatalf("Check: %v", err)
	}
	want := `{"reason_language": "Brazilian Portuguese", "paragraphs": ["<b>\"oi\"</b> & tchau", "Segunda frase."]}`
	if r.inputs[0] != want {
		t.Fatalf("claude received %s, want %s", r.inputs[0], want)
	}
}

func TestCheckRefusesChecksBeyondTheHourlyCap(t *testing.T) {
	now := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	r := &recorder{output: json.RawMessage(`{"paragraphs":[]}`)}
	s := &Service{Checker: r, ChecksPerHour: 2, Now: func() time.Time { return now }}
	for i := 0; i < 2; i++ {
		if _, err := s.Check(context.Background(), []string{"x"}, "pt-BR"); err != nil {
			t.Fatalf("Check %d: %v", i+1, err)
		}
	}
	if _, err := s.Check(context.Background(), []string{"x"}, "pt-BR"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("third Check returned %v, want ErrRateLimited", err)
	}
	now = now.Add(time.Hour)
	if _, err := s.Check(context.Background(), []string{"x"}, "pt-BR"); err != nil {
		t.Fatalf("Check an hour later: %v", err)
	}
	if len(r.inputs) != 3 {
		t.Fatalf("claude received %d checks, want 3", len(r.inputs))
	}
}

func TestCheckRefusesEveryCheckAfterClaudeRanOutsideTheSubscription(t *testing.T) {
	r := &recorder{err: fmt.Errorf("%w: key source %q", backend.ErrBilling, "ANTHROPIC_API_KEY")}
	s := &Service{Checker: r, ChecksPerHour: 10, Now: time.Now}
	if _, err := s.Check(context.Background(), []string{"x"}, "pt-BR"); !errors.Is(err, ErrBlocked) || !errors.Is(err, backend.ErrBilling) {
		t.Fatalf("Check returned %v, want ErrBlocked carrying ErrBilling", err)
	}
	r.err = nil
	r.output = json.RawMessage(`{"paragraphs":[]}`)
	if _, err := s.Check(context.Background(), []string{"x"}, "pt-BR"); !errors.Is(err, ErrBlocked) {
		t.Fatalf("second Check returned %v, want ErrBlocked until a restart", err)
	}
	if len(r.inputs) != 1 {
		t.Fatalf("claude received %d checks, want none after the block", len(r.inputs))
	}
}

func TestCheckAsksForReasonsInTheLanguageOfTheLocale(t *testing.T) {
	r := &recorder{output: json.RawMessage(`{"paragraphs":[{"index":0,"edits":[]}]}`)}
	s := &Service{Checker: r, ChecksPerHour: 10, Now: time.Now}
	if _, err := s.Check(context.Background(), []string{"She dont"}, "en"); err != nil {
		t.Fatalf("Check: %v", err)
	}
	if want := `{"reason_language": "English", "paragraphs": ["She dont"]}`; r.inputs[0] != want {
		t.Fatalf("claude received %s, want %s", r.inputs[0], want)
	}
	if _, err := s.Check(context.Background(), []string{"x"}, "fr"); err == nil {
		t.Fatal("Check accepted a locale with no reason language")
	}
	if len(r.inputs) != 1 {
		t.Fatalf("claude received %d checks, want none for the unknown locale", len(r.inputs))
	}
}
