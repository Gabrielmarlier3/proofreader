// Package check sends paragraphs to claude and turns its edits into issues located in the text.
package check

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"proofreader/internal/backend"
	"proofreader/internal/memory"
)

var (
	ErrRateLimited = errors.New("check: the hourly cap of checks was reached")
	ErrBlocked     = errors.New("check: checks are refused until a restart because claude ran outside the subscription")
)

var kinds = map[string]bool{"spelling": true, "grammar": true, "punctuation": true}

// Languages names, for claude, the language of the reasons for each locale a client may ask for.
var Languages = map[string]string{"pt-BR": "Brazilian Portuguese", "en": "English"}

type Checker interface {
	Check(ctx context.Context, input string) (json.RawMessage, error)
}

// Issue is one error of a paragraph. Start and End count UTF-16 code units, as JavaScript strings do.
type Issue struct {
	Start      int    `json:"start"`
	End        int    `json:"end"`
	Original   string `json:"original"`
	Suggestion string `json:"suggestion"`
	Kind       string `json:"kind"`
	Reason     string `json:"reason"`
}

type Paragraph struct {
	Issues []Issue `json:"issues"`
}

type Service struct {
	Checker       Checker
	ChecksPerHour int
	Now           func() time.Time
	Memory        *memory.Store
	Version       string
	WordList      string
	Later         func(func())

	mu      sync.Mutex
	checked []time.Time
	blocked bool
	swept   time.Time
}

type output struct {
	Paragraphs []struct {
		Index int           `json:"index"`
		Edits []memory.Edit `json:"edits"`
	} `json:"paragraphs"`
}

// Check finds the errors of each paragraph, in the order given, with reasons in the language of locale: from memory when it knows the sentence, from claude otherwise.
func (s *Service) Check(ctx context.Context, paragraphs []string, locale string) ([]Paragraph, error) {
	language, ok := Languages[locale]
	if !ok {
		return nil, fmt.Errorf("check: no reason language for locale %q", locale)
	}
	result := make([]Paragraph, len(paragraphs))
	var ask []string
	var at []int
	var recheck []string
	for i, p := range paragraphs {
		edits, confirmed, again, found := s.recall(locale, p)
		if !found {
			ask = append(ask, p)
			at = append(at, i)
			continue
		}
		result[i] = Paragraph{Issues: place(p, edits)}
		if !confirmed {
			recheck = append(recheck, again)
		}
	}
	s.count(len(paragraphs)-len(ask), len(ask))
	if len(ask) > 0 {
		answers, err := s.ask(ctx, language, ask)
		if err != nil {
			return nil, err
		}
		for k, i := range at {
			result[i] = Paragraph{Issues: place(ask[k], answers[k])}
			s.learn(locale, ask[k], answers[k])
		}
	}
	if len(recheck) > 0 {
		later := s.Later
		if later == nil {
			later = func(f func()) { go f() }
		}
		later(func() { s.confirm(locale, language, recheck) })
	}
	s.sweep()
	return result, nil
}

// ask sends the paragraphs to claude and returns the edits it found in each one.
func (s *Service) ask(ctx context.Context, language string, paragraphs []string) ([][]memory.Edit, error) {
	if err := s.admit(); err != nil {
		return nil, err
	}
	input, err := message(language, paragraphs)
	if err != nil {
		return nil, err
	}
	raw, err := s.Checker.Check(ctx, input)
	if errors.Is(err, backend.ErrBilling) {
		s.mu.Lock()
		s.blocked = true
		s.mu.Unlock()
		return nil, fmt.Errorf("%w: %w", ErrBlocked, err)
	}
	if err != nil {
		return nil, err
	}
	return editsOf(len(paragraphs), raw)
}

// The user message for claude: JSON with a space after every separator, a shape in which the model misses fewer errors than compact JSON.
func message(language string, paragraphs []string) (string, error) {
	quoted := make([]string, len(paragraphs))
	for i, p := range paragraphs {
		q, err := quote(p)
		if err != nil {
			return "", err
		}
		quoted[i] = q
	}
	lang, err := quote(language)
	if err != nil {
		return "", err
	}
	return `{"reason_language": ` + lang + `, "paragraphs": [` + strings.Join(quoted, ", ") + `]}`, nil
}

func quote(text string) (string, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(text); err != nil {
		return "", fmt.Errorf("check: encode paragraphs: %w", err)
	}
	return strings.TrimSpace(out.String()), nil
}

func (s *Service) admit() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.blocked {
		return ErrBlocked
	}
	now := s.Now()
	recent := s.checked[:0]
	for _, at := range s.checked {
		if now.Sub(at) < time.Hour {
			recent = append(recent, at)
		}
	}
	s.checked = recent
	if len(s.checked) >= s.ChecksPerHour {
		return ErrRateLimited
	}
	s.checked = append(s.checked, now)
	return nil
}

// Locate keeps the edits whose excerpt is really in the paragraph and places each one without overlaps.
func Locate(paragraphs []string, raw json.RawMessage) ([]Paragraph, error) {
	edits, err := editsOf(len(paragraphs), raw)
	if err != nil {
		return nil, err
	}
	result := make([]Paragraph, len(paragraphs))
	for i, text := range paragraphs {
		result[i] = Paragraph{Issues: place(text, edits[i])}
	}
	return result, nil
}

// editsOf reads the structured output of claude as the edits of each paragraph, in order.
func editsOf(count int, raw json.RawMessage) ([][]memory.Edit, error) {
	var out output
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("check: structured output does not match the schema: %w", err)
	}
	edits := make([][]memory.Edit, count)
	for i := range edits {
		edits[i] = []memory.Edit{}
	}
	for _, entry := range out.Paragraphs {
		if entry.Index < 0 || entry.Index >= count {
			continue
		}
		for _, edit := range entry.Edits {
			if edit.Original == "" || edit.Original == edit.Suggestion || !kinds[edit.Kind] {
				continue
			}
			edit.Reason = strings.TrimSpace(edit.Reason)
			edits[entry.Index] = append(edits[entry.Index], edit)
		}
	}
	return edits, nil
}

// place finds each edit's excerpt in the text, without overlaps, and returns the issues in the order of the text.
func place(text string, edits []memory.Edit) []Issue {
	issues := []Issue{}
	var spans [][2]int
	for _, edit := range edits {
		start, ok := firstFree(text, edit.Original, spans)
		if !ok {
			continue
		}
		end := start + len(edit.Original)
		spans = append(spans, [2]int{start, end})
		issues = append(issues, Issue{
			Start:      units(text[:start]),
			End:        units(text[:end]),
			Original:   edit.Original,
			Suggestion: edit.Suggestion,
			Kind:       edit.Kind,
			Reason:     edit.Reason,
		})
	}
	sort.Slice(issues, func(a, b int) bool { return issues[a].Start < issues[b].Start })
	return issues
}

// spansOf returns, as byte offsets, where the edits' excerpts sit in the text, placed as place does.
func spansOf(text string, edits []memory.Edit) [][2]int {
	var spans [][2]int
	for _, edit := range edits {
		if start, ok := firstFree(text, edit.Original, spans); ok {
			spans = append(spans, [2]int{start, start + len(edit.Original)})
		}
	}
	return spans
}

func firstFree(text, excerpt string, taken [][2]int) (int, bool) {
	for from := 0; from <= len(text)-len(excerpt); {
		at := strings.Index(text[from:], excerpt)
		if at < 0 {
			return 0, false
		}
		start := from + at
		end := start + len(excerpt)
		free := true
		for _, span := range taken {
			if start < span[1] && span[0] < end {
				free = false
				break
			}
		}
		if free {
			return start, true
		}
		from = start + 1
	}
	return 0, false
}

func units(text string) int {
	n := 0
	for _, r := range text {
		n += utf16.RuneLen(r)
	}
	return n
}
