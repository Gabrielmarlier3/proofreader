package check

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"proofreader/internal/memory"
)

type answering struct {
	inputs  []string
	answers map[string][]memory.Edit
}

// Check answers the edits kept for each paragraph of the input, as claude would.
func (a *answering) Check(ctx context.Context, input string) (json.RawMessage, error) {
	a.inputs = append(a.inputs, input)
	var request struct {
		Paragraphs []string `json:"paragraphs"`
	}
	if err := json.Unmarshal([]byte(input), &request); err != nil {
		return nil, err
	}
	type entry struct {
		Index int           `json:"index"`
		Edits []memory.Edit `json:"edits"`
	}
	out := struct {
		Paragraphs []entry `json:"paragraphs"`
	}{}
	for i, p := range request.Paragraphs {
		out.Paragraphs = append(out.Paragraphs, entry{Index: i, Edits: a.answers[p]})
	}
	return json.Marshal(out)
}

func remembering(t *testing.T, a *answering, perHour int) (*Service, string) {
	t.Helper()
	dir := t.TempDir()
	store, err := memory.Open(filepath.Join(dir, "memory.db"), time.Now)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	return &Service{Checker: a, ChecksPerHour: perHour, Now: time.Now, Memory: store, Version: "v1", Later: func(f func()) { f() }}, dir
}

var fixAmanha = memory.Edit{Original: "amanha", Suggestion: "amanhã", Kind: "spelling", Reason: "Leva til.", Always: true}

func TestAnsweredSentencesComeFromMemoryAndAreConfirmedOnce(t *testing.T) {
	a := &answering{answers: map[string][]memory.Edit{"Eu vou amanha.": {fixAmanha}}}
	s, _ := remembering(t, a, 100)
	for i, want := range []int{1, 2, 2, 2} {
		got, err := s.Check(context.Background(), []string{"Eu vou amanha."}, "pt-BR")
		if err != nil {
			t.Fatalf("check %d: %v", i+1, err)
		}
		if len(got[0].Issues) != 1 || got[0].Issues[0].Start != 7 || got[0].Issues[0].Suggestion != "amanhã" {
			t.Fatalf("check %d: %+v", i+1, got)
		}
		if len(a.inputs) != want {
			t.Fatalf("after check %d claude was asked %d times, want %d", i+1, len(a.inputs), want)
		}
	}
	memory, model, _ := s.Answers()
	if memory != 3 || model != 1 {
		t.Fatalf("answers from memory %d, from claude %d", memory, model)
	}
}

func TestOnlyTheSentencesMemoryDoesNotKnowGoToClaude(t *testing.T) {
	a := &answering{answers: map[string][]memory.Edit{"Eu vou amanha.": {fixAmanha}}}
	s, _ := remembering(t, a, 100)
	s.Check(context.Background(), []string{"Eu vou amanha."}, "pt-BR")
	s.Check(context.Background(), []string{"Eu vou amanha.", "Tudo certo por aqui."}, "pt-BR")
	if len(a.inputs) != 3 {
		t.Fatalf("claude was asked %d times, want the first check, the new sentence and the confirmation", len(a.inputs))
	}
	if asked := a.inputs[1]; strings.Contains(asked, "Eu vou amanha.") || !strings.Contains(asked, "Tudo certo por aqui.") {
		t.Fatalf("claude was asked %s", asked)
	}
}

func TestAListedWordLetsMemoryAnswerTheSentenceWithItFixed(t *testing.T) {
	a := &answering{answers: map[string][]memory.Edit{}}
	s, _ := remembering(t, a, 100)
	for i := range 3 {
		s.Memory.Learn("pt-BR", fmt.Sprintf("sentence-%d", i), []memory.Edit{fixAmanha}, nil)
	}
	s.Check(context.Background(), []string{"Amanhã eu vou cedo."}, "pt-BR")
	asked := len(a.inputs)
	got, err := s.Check(context.Background(), []string{"Amanha eu vou cedo."}, "pt-BR")
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(a.inputs) != asked+1 {
		t.Fatalf("claude was asked %d more times, want only the confirmation", len(a.inputs)-asked)
	}
	if len(got[0].Issues) != 1 || got[0].Issues[0].Original != "Amanha" || got[0].Issues[0].Suggestion != "Amanhã" || got[0].Issues[0].Start != 0 {
		t.Fatalf("issues %+v", got[0].Issues)
	}
}

func TestTheHourlyCapCountsOnlyTheChecksClaudeAnswers(t *testing.T) {
	a := &answering{answers: map[string][]memory.Edit{"Eu vou amanha.": {fixAmanha}}}
	s, _ := remembering(t, a, 1)
	s.Check(context.Background(), []string{"Eu vou amanha."}, "pt-BR")
	if _, err := s.Check(context.Background(), []string{"Eu vou amanha."}, "pt-BR"); err != nil {
		t.Fatalf("a sentence from memory hit the hourly cap: %v", err)
	}
	if _, err := s.Check(context.Background(), []string{"Outra frase nova."}, "pt-BR"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("a new sentence beyond the cap got %v", err)
	}
}

func TestForgetMakesClaudeCheckTheSentenceAgainAndBlocksTheWord(t *testing.T) {
	a := &answering{answers: map[string][]memory.Edit{"Eu vou amanha.": {fixAmanha}}}
	s, _ := remembering(t, a, 100)
	s.Check(context.Background(), []string{"Eu vou amanha."}, "pt-BR")
	if err := s.Forget("Eu vou amanha.", "pt-BR", "amanha"); err != nil {
		t.Fatalf("Forget: %v", err)
	}
	asked := len(a.inputs)
	s.Check(context.Background(), []string{"Eu vou amanha."}, "pt-BR")
	if len(a.inputs) != asked+1 {
		t.Fatal("a forgotten sentence did not go to claude again")
	}
	for i := range 3 {
		s.Memory.Learn("pt-BR", fmt.Sprintf("sentence-%d", i), []memory.Edit{fixAmanha}, nil)
	}
	if words, _ := s.Memory.Words("pt-BR"); len(words) != 0 {
		t.Fatalf("a word turned down entered the list: %+v", words)
	}
}

func TestTheDatabaseHoldsNoSentence(t *testing.T) {
	a := &answering{answers: map[string][]memory.Edit{"Encontrei a Juliana amanha na padaria.": {fixAmanha}}}
	s, dir := remembering(t, a, 100)
	s.Check(context.Background(), []string{"Encontrei a Juliana amanha na padaria."}, "pt-BR")
	s.Check(context.Background(), []string{"Encontrei a Juliana amanha na padaria."}, "pt-BR")
	files, _ := filepath.Glob(filepath.Join(dir, "memory.db*"))
	for _, file := range files {
		data, _ := os.ReadFile(file)
		for _, word := range []string{"Juliana", "padaria", "Encontrei"} {
			if strings.Contains(string(data), word) {
				t.Fatalf("%s holds %q", filepath.Base(file), word)
			}
		}
	}
}

func TestACheckWithoutMemoryWorksAsBefore(t *testing.T) {
	a := &answering{answers: map[string][]memory.Edit{"Eu vou amanha.": {fixAmanha}}}
	s := &Service{Checker: a, ChecksPerHour: 10, Now: time.Now}
	for range 2 {
		got, err := s.Check(context.Background(), []string{"Eu vou amanha."}, "pt-BR")
		if err != nil || len(got[0].Issues) != 1 {
			t.Fatalf("got %+v, %v", got, err)
		}
	}
	if len(a.inputs) != 2 {
		t.Fatalf("claude was asked %d times", len(a.inputs))
	}
}

func TestCleanFixesListedWordsButNotInsideAddresses(t *testing.T) {
	words := map[string]memory.Word{"amanha": {Suggestion: "amanhã", Kind: "spelling"}, "voce": {Suggestion: "você", Kind: "spelling"}}
	cases := map[string]string{
		"Voce vem amanha.":           "Você vem amanhã.",
		"VOCE VEM AMANHA":            "VOCÊ VEM AMANHÃ",
		"veja www.amanha.com hoje":   "veja www.amanha.com hoje",
		"escreva para voce@mail.com": "escreva para voce@mail.com",
		"o usuario voce_2 e amanha":  "o usuario voce_2 e amanhã",
		"amanhã já está certo":       "amanhã já está certo",
	}
	for in, want := range cases {
		if got, _ := Clean(in, words); got != want {
			t.Errorf("Clean(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEachBackendLearnsAndUsesAWordListOfItsOwn(t *testing.T) {
	a := &answering{answers: map[string][]memory.Edit{}}
	claude, _ := remembering(t, a, 100)
	other := &Service{Checker: a, ChecksPerHour: 100, Now: time.Now, Memory: claude.Memory, Version: "v2", WordList: "codex/v2", Later: func(f func()) { f() }}
	for i := range 3 {
		claude.Memory.Learn("pt-BR", fmt.Sprintf("sentence-%d", i), []memory.Edit{fixAmanha}, nil)
	}
	if words, _ := claude.Memory.Words(claude.list("pt-BR")); words["amanha"].Suggestion != "amanhã" {
		t.Fatalf("claude lost the list it always had: %+v", words)
	}
	if words, _ := other.Memory.Words(other.list("pt-BR")); len(words) != 0 {
		t.Fatalf("another backend used claude's words: %+v", words)
	}
}
