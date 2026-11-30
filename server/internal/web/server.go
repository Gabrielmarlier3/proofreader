// Package web serves the check route to the browser extension.
package web

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"proofreader/internal/check"
)

const maxBody = 64 << 10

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
	locale, err := check.Validate(request.Paragraphs, request.Locale)
	if err != nil {
		reply(w, http.StatusBadRequest, failure{Error: "invalid_request"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), s.CheckTimeout)
	defer cancel()
	result, err := s.Service.Check(ctx, request.Paragraphs, locale)
	if err == nil {
		reply(w, http.StatusOK, map[string][]check.Paragraph{"paragraphs": result})
		return
	}
	if r.Context().Err() != nil {
		return
	}
	described := check.Describe(err)
	reply(w, statuses[described.Code], failure{Error: described.Code, ResetsAt: described.ResetsAt})
}

var statuses = map[string]int{
	"rate_limited":       http.StatusTooManyRequests,
	"subscription_limit": http.StatusTooManyRequests,
	"billing_guard":      http.StatusServiceUnavailable,
	"check_failed":       http.StatusBadGateway,
	"aborted":            http.StatusGatewayTimeout,
	"invalid_request":    http.StatusBadRequest,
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
