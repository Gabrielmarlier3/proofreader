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

	"proofreader/internal/agent"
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

	mu      sync.Mutex
	checked []time.Time
	blocked bool
}

type output struct {
	Paragraphs []struct {
		Index int `json:"index"`
		Edits []struct {
			Original   string `json:"original"`
			Suggestion string `json:"suggestion"`
			Kind       string `json:"kind"`
			Reason     string `json:"reason"`
		} `json:"edits"`
	} `json:"paragraphs"`
}

// Check finds the errors of each paragraph, in the order given, with reasons in the language of locale.
func (s *Service) Check(ctx context.Context, paragraphs []string, locale string) ([]Paragraph, error) {
	language, ok := Languages[locale]
	if !ok {
		return nil, fmt.Errorf("check: no reason language for locale %q", locale)
	}
	if err := s.admit(); err != nil {
		return nil, err
	}
	input, err := message(language, paragraphs)
	if err != nil {
		return nil, err
	}
	raw, err := s.Checker.Check(ctx, input)
	if errors.Is(err, agent.ErrBilling) {
		s.mu.Lock()
		s.blocked = true
		s.mu.Unlock()
		return nil, fmt.Errorf("%w: %w", ErrBlocked, err)
	}
	if err != nil {
		return nil, err
	}
	return Locate(paragraphs, raw)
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
	var out output
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("check: structured output does not match the schema: %w", err)
	}
	result := make([]Paragraph, len(paragraphs))
	spans := make([][][2]int, len(paragraphs))
	for i := range result {
		result[i].Issues = []Issue{}
	}
	for _, entry := range out.Paragraphs {
		if entry.Index < 0 || entry.Index >= len(paragraphs) {
			continue
		}
		text := paragraphs[entry.Index]
		for _, edit := range entry.Edits {
			if edit.Original == "" || edit.Original == edit.Suggestion || !kinds[edit.Kind] {
				continue
			}
			start, ok := firstFree(text, edit.Original, spans[entry.Index])
			if !ok {
				continue
			}
			end := start + len(edit.Original)
			spans[entry.Index] = append(spans[entry.Index], [2]int{start, end})
			result[entry.Index].Issues = append(result[entry.Index].Issues, Issue{
				Start:      units(text[:start]),
				End:        units(text[:end]),
				Original:   edit.Original,
				Suggestion: edit.Suggestion,
				Kind:       edit.Kind,
				Reason:     strings.TrimSpace(edit.Reason),
			})
		}
	}
	for i := range result {
		sort.Slice(result[i].Issues, func(a, b int) bool { return result[i].Issues[a].Start < result[i].Issues[b].Start })
	}
	return result, nil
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
