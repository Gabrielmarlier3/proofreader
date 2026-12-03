// Package memory keeps, in SQLite, the fixes found for each checked sentence under a fingerprint of it, and the words whose fix holds in any sentence.
package memory

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const wordAgreements = 3

// Edit is one fix the model found in a sentence, as it wrote it.
type Edit struct {
	Original   string `json:"original"`
	Suggestion string `json:"suggestion"`
	Kind       string `json:"kind"`
	Reason     string `json:"reason"`
	Always     bool   `json:"always,omitempty"`
}

// Word is a fix that holds in any sentence: a word that does not exist, with its only correction.
type Word struct {
	Suggestion string
	Kind       string
	Reason     string
}

type Store struct {
	db  *sql.DB
	now func() time.Time
}

const schema = `
CREATE TABLE IF NOT EXISTS sentences (
	key TEXT PRIMARY KEY,
	edits TEXT NOT NULL,
	confirmed INTEGER NOT NULL,
	last_used INTEGER NOT NULL,
	uses INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS words (
	locale TEXT NOT NULL,
	original TEXT NOT NULL,
	suggestion TEXT NOT NULL,
	kind TEXT NOT NULL,
	reason TEXT NOT NULL,
	agreements INTEGER NOT NULL,
	blocked INTEGER NOT NULL,
	seen TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (locale, original)
);
CREATE TABLE IF NOT EXISTS answers (
	day TEXT PRIMARY KEY,
	memory INTEGER NOT NULL,
	model INTEGER NOT NULL
);`

// Open opens or creates the database at path.
func Open(path string, now func() time.Time) (*Store, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("memory: open %s: %w", path, err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("memory: create the tables: %w", err)
	}
	return &Store{db: db, now: now}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

// Recall returns the fixes kept under key and whether two answers of the model agreed on them, renewing the entry.
func (s *Store) Recall(key string) ([]Edit, bool, bool, error) {
	var raw string
	var confirmed bool
	err := s.db.QueryRow(`SELECT edits, confirmed FROM sentences WHERE key = ?`, key).Scan(&raw, &confirmed)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, false, nil
	}
	if err != nil {
		return nil, false, false, fmt.Errorf("memory: read a sentence: %w", err)
	}
	var edits []Edit
	if err := json.Unmarshal([]byte(raw), &edits); err != nil {
		return nil, false, false, fmt.Errorf("memory: decode a sentence: %w", err)
	}
	if _, err := s.db.Exec(`UPDATE sentences SET last_used = ?, uses = uses + 1 WHERE key = ?`, s.now().Unix(), key); err != nil {
		return nil, false, false, fmt.Errorf("memory: renew a sentence: %w", err)
	}
	return edits, confirmed, true, nil
}

// Remember keeps an answer of the model under key: a first answer stays provisional, a second one that agrees confirms it, and one that differs replaces it.
func (s *Store) Remember(key string, edits []Edit) error {
	encoded, err := json.Marshal(edits)
	if err != nil {
		return fmt.Errorf("memory: encode a sentence: %w", err)
	}
	var raw string
	err = s.db.QueryRow(`SELECT edits FROM sentences WHERE key = ?`, key).Scan(&raw)
	confirmed := false
	if err == nil {
		var before []Edit
		if json.Unmarshal([]byte(raw), &before) == nil && Same(before, edits) {
			confirmed = true
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("memory: read a sentence: %w", err)
	}
	_, err = s.db.Exec(`INSERT INTO sentences (key, edits, confirmed, last_used, uses) VALUES (?, ?, ?, ?, 1)
		ON CONFLICT (key) DO UPDATE SET edits = excluded.edits, confirmed = excluded.confirmed, last_used = excluded.last_used`,
		key, string(encoded), confirmed, s.now().Unix())
	if err != nil {
		return fmt.Errorf("memory: keep a sentence: %w", err)
	}
	return nil
}

// Forget drops what is kept under key, after the person turned down one of its fixes.
func (s *Store) Forget(key string) error {
	if _, err := s.db.Exec(`DELETE FROM sentences WHERE key = ?`, key); err != nil {
		return fmt.Errorf("memory: forget a sentence: %w", err)
	}
	return nil
}

// Sweep drops the sentences not used for longer than idle.
func (s *Store) Sweep(idle time.Duration) error {
	if _, err := s.db.Exec(`DELETE FROM sentences WHERE last_used < ?`, s.now().Add(-idle).Unix()); err != nil {
		return fmt.Errorf("memory: sweep the sentences: %w", err)
	}
	return nil
}

// Same says whether two answers found the same fixes, whatever words they used for the reasons.
func Same(a, b []Edit) bool {
	key := func(edits []Edit) []string {
		out := make([]string, len(edits))
		for i, e := range edits {
			out[i] = e.Original + "\x00" + e.Suggestion + "\x00" + e.Kind
		}
		sort.Strings(out)
		return out
	}
	x, y := key(a), key(b)
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

// Words returns the words confirmed by enough answers of the model and never contradicted, by their lowercase form, with reasons in the language of locale.
func (s *Store) Words(locale string) (map[string]Word, error) {
	rows, err := s.db.Query(`SELECT original, suggestion, kind, reason FROM words WHERE locale = ? AND blocked = 0 AND agreements >= ?`, locale, wordAgreements)
	if err != nil {
		return nil, fmt.Errorf("memory: read the words: %w", err)
	}
	defer rows.Close()
	words := map[string]Word{}
	for rows.Next() {
		var original string
		var w Word
		if err := rows.Scan(&original, &w.Suggestion, &w.Kind, &w.Reason); err != nil {
			return nil, fmt.Errorf("memory: read a word: %w", err)
		}
		words[original] = w
	}
	return words, rows.Err()
}

// Learn counts, once per sentence, the fixes the model said hold in any sentence, and blocks for good a word it ever fixed otherwise or left alone.
func (s *Store) Learn(locale, sentence string, edits []Edit, untouched []string) error {
	mark := sentence
	if len(mark) > 12 {
		mark = mark[:12]
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("memory: learn the words: %w", err)
	}
	defer tx.Rollback()
	for _, e := range edits {
		original, suggestion := strings.ToLower(e.Original), strings.ToLower(e.Suggestion)
		if !single(original) {
			continue
		}
		if !e.Always || e.Kind != "spelling" || !single(suggestion) {
			if err := block(tx, locale, original); err != nil {
				return err
			}
			continue
		}
		var known, seen string
		err := tx.QueryRow(`SELECT suggestion, seen FROM words WHERE locale = ? AND original = ?`, locale, original).Scan(&known, &seen)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			_, err = tx.Exec(`INSERT INTO words (locale, original, suggestion, kind, reason, agreements, blocked, seen) VALUES (?, ?, ?, ?, ?, 1, 0, ?)`, locale, original, suggestion, e.Kind, e.Reason, mark)
		case err != nil:
		case known != suggestion:
			err = block(tx, locale, original)
		case strings.Contains(seen, mark):
		default:
			_, err = tx.Exec(`UPDATE words SET agreements = agreements + 1, reason = ?, seen = ? WHERE locale = ? AND original = ?`, e.Reason, seen+","+mark, locale, original)
		}
		if err != nil {
			return fmt.Errorf("memory: learn a word: %w", err)
		}
	}
	for _, word := range untouched {
		if _, err := tx.Exec(`UPDATE words SET blocked = 1 WHERE locale = ? AND original = ?`, locale, strings.ToLower(word)); err != nil {
			return fmt.Errorf("memory: block a word: %w", err)
		}
	}
	return tx.Commit()
}

// Block stops a word from ever being fixed without the model, after the person turned its fix down.
func (s *Store) Block(locale, word string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("memory: block a word: %w", err)
	}
	defer tx.Rollback()
	if err := block(tx, locale, strings.ToLower(word)); err != nil {
		return err
	}
	return tx.Commit()
}

func block(tx *sql.Tx, locale, original string) error {
	_, err := tx.Exec(`INSERT INTO words (locale, original, suggestion, kind, reason, agreements, blocked) VALUES (?, ?, '', '', '', 0, 1)
		ON CONFLICT (locale, original) DO UPDATE SET blocked = 1`, locale, original)
	if err != nil {
		return fmt.Errorf("memory: block a word: %w", err)
	}
	return nil
}

func single(word string) bool {
	if word == "" {
		return false
	}
	for _, r := range word {
		if !isLetter(r) {
			return false
		}
	}
	return true
}

// Count adds today's sentences answered from memory and by the model.
func (s *Store) Count(memory, model int) error {
	if memory == 0 && model == 0 {
		return nil
	}
	_, err := s.db.Exec(`INSERT INTO answers (day, memory, model) VALUES (?, ?, ?)
		ON CONFLICT (day) DO UPDATE SET memory = memory + excluded.memory, model = model + excluded.model`,
		s.now().UTC().Format(time.DateOnly), memory, model)
	if err != nil {
		return fmt.Errorf("memory: count the answers: %w", err)
	}
	return nil
}

// Answers returns how many sentences of the last days were answered from memory and by the model.
func (s *Store) Answers(days int) (int, int, error) {
	from := s.now().UTC().AddDate(0, 0, -(days - 1)).Format(time.DateOnly)
	var memory, model int
	err := s.db.QueryRow(`SELECT COALESCE(SUM(memory), 0), COALESCE(SUM(model), 0) FROM answers WHERE day >= ?`, from).Scan(&memory, &model)
	if err != nil {
		return 0, 0, fmt.Errorf("memory: read the answers: %w", err)
	}
	return memory, model, nil
}
