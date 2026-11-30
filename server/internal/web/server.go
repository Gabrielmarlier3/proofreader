// Package web serves the check route to the browser extension.
package web

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"proofreader/internal/agent"
	"proofreader/internal/check"
)

const (
	maxBody           = 64 << 10
	maxParagraphs     = 20
	maxParagraphChars = 2000
	defaultLocale     = "pt-BR"
)

type Checker interface {
	Check(ctx context.Context, paragraphs []string, locale string) ([]check.Paragraph, error)
}

type Server struct {
	AccessKey    string
	Service      Checker
	CheckTimeout time.Duration
}

type failure struct {
	Error    string     `json:"error"`
	ResetsAt *time.Time `json:"resets_at,omitempty"`
}

// Handler routes the health check and the check of paragraphs.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("POST /v1/check", s.check)
	return mux
}

func (s *Server) check(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r.Header.Get("Authorization")) {
		reply(w, http.StatusUnauthorized, failure{Error: "unauthorized"})
		return
	}
	var request struct {
		Paragraphs []string `json:"paragraphs"`
		Locale     string   `json:"locale"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			reply(w, http.StatusRequestEntityTooLarge, failure{Error: "too_large"})
			return
		}
		reply(w, http.StatusBadRequest, failure{Error: "invalid_request"})
		return
	}
	if request.Locale == "" {
		request.Locale = defaultLocale
	}
	if _, known := check.Languages[request.Locale]; !known || len(request.Paragraphs) == 0 || len(request.Paragraphs) > maxParagraphs {
		reply(w, http.StatusBadRequest, failure{Error: "invalid_request"})
		return
	}
	for _, paragraph := range request.Paragraphs {
		if strings.TrimSpace(paragraph) == "" || utf8.RuneCountInString(paragraph) > maxParagraphChars {
			reply(w, http.StatusBadRequest, failure{Error: "invalid_request"})
			return
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), s.CheckTimeout)
	defer cancel()
	result, err := s.Service.Check(ctx, request.Paragraphs, request.Locale)
	var limit *agent.LimitError
	switch {
	case err == nil:
		reply(w, http.StatusOK, map[string][]check.Paragraph{"paragraphs": result})
	case r.Context().Err() != nil:
	case errors.Is(err, check.ErrRateLimited):
		reply(w, http.StatusTooManyRequests, failure{Error: "rate_limited"})
	case errors.As(err, &limit):
		slog.Error("the subscription refused a check", "error", err)
		reply(w, http.StatusTooManyRequests, failure{Error: "subscription_limit", ResetsAt: limit.ResetsAt})
	case errors.Is(err, check.ErrBlocked):
		slog.Error("check refused by the billing guard", "error", err)
		reply(w, http.StatusServiceUnavailable, failure{Error: "billing_guard"})
	default:
		slog.Error("check failed", "error", err)
		reply(w, http.StatusBadGateway, failure{Error: "check_failed"})
	}
}

func (s *Server) authorized(header string) bool {
	given, found := strings.CutPrefix(header, "Bearer ")
	if !found {
		return false
	}
	want := sha256.Sum256([]byte(s.AccessKey))
	got := sha256.Sum256([]byte(given))
	return subtle.ConstantTimeCompare(want[:], got[:]) == 1
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(body)
}
