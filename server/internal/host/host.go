// Package host answers the browser extension over native messaging: checks, aborts and a status report.
package host

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"time"

	"proofreader/internal/check"
	"proofreader/internal/nativemsg"
	"proofreader/internal/safe"
)

type Checker interface {
	Check(ctx context.Context, paragraphs []string, locale string) ([]check.Paragraph, error)
	Forget(sentence, locale, original string) error
}

type Host struct {
	Service      Checker
	For          func(backend string) Checker
	Status       func() any
	CheckTimeout time.Duration
	Unavailable  string
}

type request struct {
	ID         string   `json:"id"`
	Type       string   `json:"type"`
	Paragraphs []string `json:"paragraphs"`
	Locale     string   `json:"locale"`
	Original   string   `json:"original"`
	Backend    string   `json:"backend"`
}

type reply struct {
	ID         string            `json:"id"`
	OK         bool              `json:"ok"`
	Paragraphs []check.Paragraph `json:"paragraphs,omitempty"`
	Status     any               `json:"status,omitempty"`
	Error      string            `json:"error,omitempty"`
	ResetsAt   *time.Time        `json:"resets_at,omitempty"`
}

// Serve answers the messages read from in until the browser closes it, then cancels and waits for the running checks.
func (h *Host) Serve(in io.Reader, out io.Writer) error {
	writer := nativemsg.NewWriter(out)
	send := func(r reply) {
		if err := writer.Write(r); err != nil {
			slog.Error("could not answer the extension", "id", r.ID, "error", err)
		}
	}
	base, cancelAll := context.WithCancel(context.Background())
	var mu sync.Mutex
	running := map[string]context.CancelFunc{}
	var wg sync.WaitGroup
	defer func() {
		cancelAll()
		wg.Wait()
	}()

	for {
		message, err := nativemsg.Read(in)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("host: read from the browser: %w", err)
		}
		var req request
		if err := json.Unmarshal(message, &req); err != nil || req.ID == "" {
			send(reply{ID: req.ID, Error: "invalid_request"})
			continue
		}
		switch req.Type {
		case "status":
			send(reply{ID: req.ID, OK: true, Status: h.Status()})
		case "forget":
			service := h.service(req.Backend)
			if service == nil {
				send(reply{ID: req.ID, Error: h.missing(req.Backend)})
				continue
			}
			locale, err := check.Validate(req.Paragraphs, req.Locale)
			if err != nil || len(req.Paragraphs) != 1 {
				send(reply{ID: req.ID, Error: "invalid_request"})
				continue
			}
			if err := service.Forget(req.Paragraphs[0], locale, req.Original); err != nil {
				send(reply{ID: req.ID, Error: check.Describe(err).Code})
				continue
			}
			send(reply{ID: req.ID, OK: true})
		case "abort":
			mu.Lock()
			if cancel, found := running[req.ID]; found {
				cancel()
			}
			mu.Unlock()
		case "check":
			service := h.service(req.Backend)
			if service == nil {
				send(reply{ID: req.ID, Error: h.missing(req.Backend)})
				continue
			}
			locale, err := check.Validate(req.Paragraphs, req.Locale)
			if err != nil {
				send(reply{ID: req.ID, Error: check.Describe(err).Code})
				continue
			}
			ctx, cancel := context.WithTimeout(base, h.CheckTimeout)
			mu.Lock()
			running[req.ID] = cancel
			mu.Unlock()
			wg.Add(1)
			safe.Go("native check", func() {
				defer wg.Done()
				defer func() {
					mu.Lock()
					delete(running, req.ID)
					mu.Unlock()
					cancel()
				}()
				result, err := service.Check(ctx, req.Paragraphs, locale)
				if err != nil {
					failure := check.Describe(err)
					send(reply{ID: req.ID, Error: failure.Code, ResetsAt: failure.ResetsAt})
					return
				}
				send(reply{ID: req.ID, OK: true, Paragraphs: result})
			})
		default:
			send(reply{ID: req.ID, Error: "invalid_request"})
		}
	}
}

// service is the checker of the backend a message names, or of the only one when the host has a single one.
func (h *Host) service(backend string) Checker {
	if h.For != nil {
		return h.For(backend)
	}
	return h.Service
}

func (h *Host) missing(backend string) string {
	if h.For != nil && backend != "" {
		return "backend_missing"
	}
	return h.Unavailable
}
