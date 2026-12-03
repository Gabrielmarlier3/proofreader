// Package backend holds what every command-line AI that answers a check shares: their names, how one is set up, and the errors that stop checking.
package backend

import (
	"errors"
	"time"
)

const (
	Claude      = "claude"
	Codex       = "codex"
	Copilot     = "copilot"
	Antigravity = "antigravity"
)

// Names lists the backends in the order the helper offers them.
var Names = []string{Claude, Codex, Copilot, Antigravity}

// ErrBilling says a check would spend something other than the person's subscription.
var ErrBilling = errors.New("backend: the check would not run on the subscription alone")

// LimitError says the subscription refused the check. ResetsAt is nil when the tool gave no time.
type LimitError struct {
	ResetsAt *time.Time
}

func (e *LimitError) Error() string {
	return "backend: the subscription usage limit was reached"
}

// Setup is what one backend needs to answer checks: its binary and model, the instructions and schema of a check, an empty working directory and the exact environment.
type Setup struct {
	Binary       string
	Model        string
	SystemPrompt string
	Schema       string
	Dir          string
	Env          []string
}

// Known says whether name is one of the backends.
func Known(name string) bool {
	for _, n := range Names {
		if n == name {
			return true
		}
	}
	return false
}
