package check

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"proofreader/internal/memory"
)

const (
	idleFor        = 90 * 24 * time.Hour
	sweepEvery     = 24 * time.Hour
	confirmTimeout = 90 * time.Second
)

// Version names what an answer depends on, so a new model, prompt or schema starts the memory over.
func Version(model, prompt, schema string) string {
	sum := sha256.Sum256([]byte(model + "\x00" + prompt + "\x00" + schema))
	return hex.EncodeToString(sum[:8])
}

// key is the fingerprint a sentence is kept under; the sentence itself is never stored.
func (s *Service) key(locale, sentence string) string {
	sum := sha256.Sum256([]byte(s.Version + "\x00" + locale + "\x00" + sentence))
	return hex.EncodeToString(sum[:])
}

// recall finds the edits of a sentence in memory, as written or with the words of the list fixed, whether two answers agreed on them, and the text to check again when not.
func (s *Service) recall(locale, sentence string) ([]memory.Edit, bool, string, bool) {
	if s.Memory == nil {
		return nil, false, "", false
	}
	edits, confirmed, found, err := s.Memory.Recall(s.key(locale, sentence))
	if err != nil {
		slog.Error("could not read the memory", "error", err)
		return nil, false, "", false
	}
	if found {
		return edits, confirmed, sentence, true
	}
	words, err := s.Memory.Words(s.list(locale))
	if err != nil {
		slog.Error("could not read the word list", "error", err)
		return nil, false, "", false
	}
	cleaned, fixes := Clean(sentence, words)
	if len(fixes) == 0 {
		return nil, false, "", false
	}
	edits, confirmed, found, err = s.Memory.Recall(s.key(locale, cleaned))
	if err != nil || !found {
		return nil, false, "", false
	}
	return append(fixes, edits...), confirmed, cleaned, true
}

// list names the word list of a locale: Claude keeps the one it always had, and any other backend has its own, so their words never mix.
func (s *Service) list(locale string) string {
	if s.WordList == "" {
		return locale
	}
	return s.WordList + "/" + locale
}

// learn keeps an answer of claude for a sentence and what it says about the words of the list.
func (s *Service) learn(locale, sentence string, edits []memory.Edit) {
	if s.Memory == nil {
		return
	}
	key := s.key(locale, sentence)
	if err := s.Memory.Remember(key, edits); err != nil {
		slog.Error("could not keep an answer", "error", err)
	}
	if err := s.Memory.Learn(s.list(locale), key, edits, untouched(sentence, edits)); err != nil {
		slog.Error("could not learn the words of an answer", "error", err)
	}
}

// confirm asks claude again about sentences answered from a first answer only, so a second one confirms or replaces it.
func (s *Service) confirm(locale, language string, sentences []string) {
	ctx, cancel := context.WithTimeout(context.Background(), confirmTimeout)
	defer cancel()
	answers, err := s.ask(ctx, language, sentences)
	if err != nil {
		return
	}
	for i, sentence := range sentences {
		s.learn(locale, sentence, answers[i])
	}
}

func (s *Service) count(memory, model int) {
	if s.Memory == nil {
		return
	}
	if err := s.Memory.Count(memory, model); err != nil {
		slog.Error("could not count the answers", "error", err)
	}
}

func (s *Service) sweep() {
	if s.Memory == nil {
		return
	}
	s.mu.Lock()
	due := s.Now().Sub(s.swept) >= sweepEvery
	if due {
		s.swept = s.Now()
	}
	s.mu.Unlock()
	if !due {
		return
	}
	go func() {
		if err := s.Memory.Sweep(idleFor); err != nil {
			slog.Error("could not sweep the memory", "error", err)
		}
	}()
}

// Forget drops what is remembered for a sentence whose fix the person turned down, and keeps that word out of the list.
func (s *Service) Forget(sentence, locale, original string) error {
	if s.Memory == nil {
		return nil
	}
	if err := s.Memory.Forget(s.key(locale, sentence)); err != nil {
		return err
	}
	if words, err := s.Memory.Words(s.list(locale)); err == nil {
		if cleaned, fixes := Clean(sentence, words); len(fixes) > 0 {
			if err := s.Memory.Forget(s.key(locale, cleaned)); err != nil {
				return err
			}
		}
	}
	if word := strings.TrimSpace(original); word != "" && !strings.ContainsFunc(word, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.Is(unicode.Mn, r) }) {
		return s.Memory.Block(s.list(locale), word)
	}
	return nil
}

// Answers returns how many sentences of the last week were answered from memory and by claude.
func (s *Service) Answers() (int, int, error) {
	if s.Memory == nil {
		return 0, 0, nil
	}
	return s.Memory.Answers(7)
}

// Clean fixes the words of the list in a sentence, keeping their case, and returns the fixed sentence and those fixes.
func Clean(sentence string, words map[string]memory.Word) (string, []memory.Edit) {
	if len(words) == 0 {
		return sentence, nil
	}
	var out strings.Builder
	var fixes []memory.Edit
	last := 0
	for _, span := range memory.Tokens(sentence) {
		token := sentence[span[0]:span[1]]
		word, known := words[strings.ToLower(token)]
		if !known || inAddress(sentence, span) {
			continue
		}
		suggestion := sameCase(token, word.Suggestion)
		out.WriteString(sentence[last:span[0]])
		out.WriteString(suggestion)
		last = span[1]
		fixes = append(fixes, memory.Edit{Original: token, Suggestion: suggestion, Kind: word.Kind, Reason: word.Reason})
	}
	if len(fixes) == 0 {
		return sentence, nil
	}
	out.WriteString(sentence[last:])
	return out.String(), fixes
}

// inAddress says whether a word is part of a link, e-mail, user name or code: a chunk without spaces holding digits, @, /, :, _ or a dot inside it.
func inAddress(text string, span [2]int) bool {
	start, end := span[0], span[1]
	for start > 0 {
		r, size := utf8.DecodeLastRuneInString(text[:start])
		if unicode.IsSpace(r) {
			break
		}
		start -= size
	}
	for end < len(text) {
		r, size := utf8.DecodeRuneInString(text[end:])
		if unicode.IsSpace(r) {
			break
		}
		end += size
	}
	chunk := text[start:end]
	for i, r := range chunk {
		switch {
		case unicode.IsDigit(r), r == '@', r == '/', r == ':', r == '_':
			return true
		case r == '.':
			next, _ := utf8.DecodeRuneInString(chunk[i+1:])
			if unicode.IsLetter(next) {
				return true
			}
		}
	}
	return false
}

func sameCase(token, suggestion string) string {
	if utf8.RuneCountInString(token) > 1 && strings.ToUpper(token) == token {
		return strings.ToUpper(suggestion)
	}
	if first, _ := utf8.DecodeRuneInString(token); unicode.IsUpper(first) {
		head, size := utf8.DecodeRuneInString(suggestion)
		return string(unicode.ToUpper(head)) + suggestion[size:]
	}
	return suggestion
}

// untouched lists the words of a sentence outside every excerpt an answer fixed, which claude therefore judged right there.
func untouched(sentence string, edits []memory.Edit) []string {
	spans := spansOf(sentence, edits)
	var words []string
	for _, token := range memory.Tokens(sentence) {
		inside := false
		for _, span := range spans {
			if token[0] < span[1] && span[0] < token[1] {
				inside = true
				break
			}
		}
		if !inside {
			words = append(words, sentence[token[0]:token[1]])
		}
	}
	return words
}
