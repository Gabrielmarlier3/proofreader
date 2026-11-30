package install

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"proofreader/internal/agent"
)

const probeTimeout = 15 * time.Second

var ErrClaudeNotFound = errors.New("install: Claude Code was not found")

// Login is what claude reports about its sign-in, read without spending usage.
type Login struct {
	LoggedIn         bool   `json:"loggedIn"`
	AuthMethod       string `json:"authMethod"`
	ConfigDirectory  string `json:"configDirectory"`
	SubscriptionType string `json:"subscriptionType"`
}

// Subscription says whether claude signs in with a Claude subscription, the only way the host runs it.
func (l Login) Subscription() bool {
	return l.LoggedIn && l.AuthMethod == "claude.ai"
}

// FindClaude returns the Claude Code binary to use: the one given, then PATH, then the places its installers use.
func FindClaude(given string, home string) (string, error) {
	candidates := []string{}
	if given != "" {
		candidates = append(candidates, given)
	} else {
		if found, err := exec.LookPath(claudeName); err == nil {
			candidates = append(candidates, found)
		}
		candidates = append(candidates, knownClaudePaths(home)...)
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err != nil || info.IsDir() {
			continue
		}
		if isClaudeCode(candidate) {
			return candidate, nil
		}
	}
	if given != "" {
		return "", fmt.Errorf("%w at %s", ErrClaudeNotFound, given)
	}
	return "", ErrClaudeNotFound
}

func isClaudeCode(path string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--version")
	hide(cmd)
	out, err := cmd.Output()
	return err == nil && strings.Contains(string(out), "(Claude Code)")
}

// CheckLogin asks claude which account it is signed in to, with the environment the host gives it.
func CheckLogin(claude, configDir string) (Login, error) {
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, claude, "auth", "status", "--json")
	cmd.Env = agent.SessionEnv(os.Environ(), configDir)
	hide(cmd)
	var out bytes.Buffer
	cmd.Stdout = &out
	runErr := cmd.Run()
	var login Login
	if err := json.Unmarshal(out.Bytes(), &login); err != nil {
		if runErr != nil {
			return Login{}, fmt.Errorf("install: claude auth status: %w", runErr)
		}
		return Login{}, fmt.Errorf("install: claude auth status printed no status: %w", err)
	}
	return login, nil
}
