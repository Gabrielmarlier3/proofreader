package check

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"proofreader/internal/backend"
)

const (
	MaxParagraphs     = 20
	MaxParagraphChars = 2000
	DefaultLocale     = "pt-BR"
)

var ErrInvalidRequest = errors.New("check: the request is outside the limits")

// Validate checks a request against the limits and returns its locale, pt-BR when none is given.
func Validate(paragraphs []string, locale string) (string, error) {
	if locale == "" {
		locale = DefaultLocale
	}
	if _, known := Languages[locale]; !known || len(paragraphs) == 0 || len(paragraphs) > MaxParagraphs {
		return "", ErrInvalidRequest
	}
	for _, paragraph := range paragraphs {
		if strings.TrimSpace(paragraph) == "" || utf8.RuneCountInString(paragraph) > MaxParagraphChars {
			return "", ErrInvalidRequest
		}
	}
	return locale, nil
}

// Failure is what a client is told about a check that did not finish.
type Failure struct {
	Code     string     `json:"error"`
	ResetsAt *time.Time `json:"resets_at,omitempty"`
}

// Describe names the error of Check for a client and logs the ones the operator must see.
func Describe(err error) Failure {
	var limit *backend.LimitError
	switch {
	case errors.Is(err, context.Canceled):
		return Failure{Code: "aborted"}
	case errors.Is(err, ErrInvalidRequest):
		return Failure{Code: "invalid_request"}
	case errors.Is(err, ErrRateLimited):
		return Failure{Code: "rate_limited"}
	case errors.As(err, &limit):
		slog.Error("the subscription refused a check", "error", err)
		return Failure{Code: "subscription_limit", ResetsAt: limit.ResetsAt}
	case errors.Is(err, ErrBlocked):
		slog.Error("check refused by the billing guard", "error", err)
		return Failure{Code: "billing_guard"}
	default:
		slog.Error("check failed", "error", err)
		return Failure{Code: "check_failed"}
	}
}
