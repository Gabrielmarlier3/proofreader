package memory

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

type clock struct{ at time.Time }

func (c *clock) now() time.Time { return c.at }

func open(t *testing.T) (*Store, *clock) {
	t.Helper()
	c := &clock{at: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	s, err := Open(filepath.Join(t.TempDir(), "memory.db"), c.now)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s, c
}

var amanha = Edit{Original: "amanha", Suggestion: "amanhã", Kind: "spelling", Reason: "Leva til.", Always: true}

func TestAFirstAnswerIsProvisionalAndASecondOneThatAgreesConfirmsIt(t *testing.T) {
	s, _ := open(t)
	if _, _, found, _ := s.Recall("k"); found {
		t.Fatal("found a sentence never kept")
	}
	if err := s.Remember("k", []Edit{amanha}); err != nil {
		t.Fatalf("Remember: %v", err)
	}
	edits, confirmed, found, _ := s.Recall("k")
	if !found || confirmed || len(edits) != 1 || edits[0].Suggestion != "amanhã" {
		t.Fatalf("after one answer: found %v, confirmed %v, edits %+v", found, confirmed, edits)
	}
	again := amanha
	again.Reason = "A palavra leva til."
	s.Remember("k", []Edit{again})
	if _, confirmed, _, _ := s.Recall("k"); !confirmed {
		t.Fatal("two agreeing answers did not confirm the sentence")
	}
}

func TestAnAnswerThatDiffersReplacesTheKeptOneAndWaitsForAnother(t *testing.T) {
	s, _ := open(t)
	s.Remember("k", []Edit{amanha})
	s.Remember("k", []Edit{amanha})
	s.Remember("k", nil)
	edits, confirmed, _, _ := s.Recall("k")
	if confirmed || len(edits) != 0 {
		t.Fatalf("after a different answer: confirmed %v, edits %+v", confirmed, edits)
	}
}

func TestSentencesUnusedForTheIdleTimeAreSweptAndEveryUseRenewsThem(t *testing.T) {
	s, c := open(t)
	s.Remember("used", []Edit{amanha})
	s.Remember("unused", []Edit{amanha})
	for range 4 {
		c.at = c.at.Add(30 * 24 * time.Hour)
		s.Recall("used")
	}
	s.Sweep(90 * 24 * time.Hour)
	if _, _, found, _ := s.Recall("used"); !found {
		t.Fatal("swept a sentence used every month")
	}
	if _, _, found, _ := s.Recall("unused"); found {
		t.Fatal("kept a sentence unused for 120 days")
	}
}

func TestForgetDropsASentence(t *testing.T) {
	s, _ := open(t)
	s.Remember("k", []Edit{amanha})
	s.Forget("k")
	if _, _, found, _ := s.Recall("k"); found {
		t.Fatal("a forgotten sentence is still kept")
	}
}

func TestAWordEntersTheListAfterThreeAgreeingAnswers(t *testing.T) {
	s, _ := open(t)
	for i := range 3 {
		words, _ := s.Words("pt-BR")
		if len(words) != 0 {
			t.Fatalf("listed after %d answers", i)
		}
		if err := s.Learn("pt-BR", fmt.Sprintf("sentence-%d", i), []Edit{amanha}, nil); err != nil {
			t.Fatalf("Learn: %v", err)
		}
	}
	words, _ := s.Words("pt-BR")
	if words["amanha"].Suggestion != "amanhã" {
		t.Fatalf("words %+v", words)
	}
	if other, _ := s.Words("en"); len(other) != 0 {
		t.Fatalf("listed for another language: %+v", other)
	}
}

func TestAWordIsBlockedForGoodWhenTheModelEverDisagrees(t *testing.T) {
	cases := map[string]func(s *Store){
		"said it depends": func(s *Store) {
			e := amanha
			e.Always = false
			s.Learn("pt-BR", "other", []Edit{e}, nil)
		},
		"suggested another word": func(s *Store) {
			e := amanha
			e.Suggestion = "amanhãs"
			s.Learn("pt-BR", "other", []Edit{e}, nil)
		},
		"left it alone":   func(s *Store) { s.Learn("pt-BR", "other", nil, []string{"Amanha"}) },
		"was turned down": func(s *Store) { s.Block("pt-BR", "amanha") },
	}
	for name, disagree := range cases {
		t.Run(name, func(t *testing.T) {
			s, _ := open(t)
			s.Learn("pt-BR", "first", []Edit{amanha}, nil)
			disagree(s)
			for i := range 5 {
				s.Learn("pt-BR", fmt.Sprintf("later-%d", i), []Edit{amanha}, nil)
			}
			if words, _ := s.Words("pt-BR"); len(words) != 0 {
				t.Fatalf("listed a word after the model disagreed: %+v", words)
			}
		})
	}
}

func TestTheSameSentenceCountsOnceForAWord(t *testing.T) {
	s, _ := open(t)
	for range 5 {
		s.Learn("pt-BR", "same sentence checked again", []Edit{amanha}, nil)
	}
	if words, _ := s.Words("pt-BR"); len(words) != 0 {
		t.Fatalf("one sentence listed a word: %+v", words)
	}
}

func TestOnlyOneWordSpellingFixesCanEnterTheList(t *testing.T) {
	s, _ := open(t)
	phrase := Edit{Original: "a gente fomos", Suggestion: "a gente foi", Kind: "grammar", Always: true}
	split := Edit{Original: "concerteza", Suggestion: "com certeza", Kind: "spelling", Always: true}
	grammar := Edit{Original: "fomos", Suggestion: "foi", Kind: "grammar", Always: true}
	for i := range 3 {
		s.Learn("pt-BR", fmt.Sprintf("sentence-%d", i), []Edit{phrase, split, grammar}, nil)
	}
	if words, _ := s.Words("pt-BR"); len(words) != 0 {
		t.Fatalf("listed %+v", words)
	}
}

func TestCountsTheAnswersOfTheLastDays(t *testing.T) {
	s, c := open(t)
	s.Count(5, 2)
	c.at = c.at.Add(24 * time.Hour)
	s.Count(3, 1)
	c.at = c.at.Add(10 * 24 * time.Hour)
	s.Count(1, 1)
	memory, model, err := s.Answers(7)
	if err != nil || memory != 1 || model != 1 {
		t.Fatalf("answers %d, %d, %v", memory, model, err)
	}
	c.at = c.at.Add(-9 * 24 * time.Hour)
	if memory, model, _ := s.Answers(7); memory != 9 || model != 4 {
		t.Fatalf("answers %d, %d", memory, model)
	}
}

func TestAWordLeftAloneIsBlockedOnlyInItsOwnList(t *testing.T) {
	s, _ := open(t)
	for i := range 3 {
		s.Learn("pt-BR", fmt.Sprintf("sentence-%d", i), []Edit{amanha}, nil)
	}
	s.Learn("codex/v2/pt-BR", "other", nil, []string{"amanha"})
	if words, _ := s.Words("pt-BR"); words["amanha"].Suggestion != "amanhã" {
		t.Fatalf("a word left alone in another list was blocked here: %+v", words)
	}
}
