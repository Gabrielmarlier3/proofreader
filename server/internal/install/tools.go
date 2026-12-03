package install

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"proofreader/internal/backend"
	"proofreader/internal/codex"
)

// ErrToolNotFound says the command-line tool of a backend was not found.
var ErrToolNotFound = errors.New("install: the tool was not found")

type tool struct {
	command string
	version *regexp.Regexp
}

// tools tells how each backend other than Claude is recognized: its command and what its --version prints.
var tools = map[string]tool{
	backend.Codex:       {"codex", regexp.MustCompile(`^codex-cli \d+\.\d+`)},
	backend.Copilot:     {"copilot", regexp.MustCompile(`^GitHub Copilot CLI \d+\.\d+`)},
	backend.Antigravity: {"agy", regexp.MustCompile(`^\d+\.\d+\.\d+\s*$`)},
}

// FindTool returns the binary of a backend other than Claude: PATH first, then the places its installers use; a look-alike such as an editor's shim is skipped.
func FindTool(name, home string) (string, error) {
	t, known := tools[name]
	if !known {
		return "", ErrToolNotFound
	}
	candidates := []string{}
	if found, err := exec.LookPath(t.command); err == nil {
		candidates = append(candidates, found)
	}
	candidates = append(candidates, toolPaths(t.command, home)...)
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err != nil || info.IsDir() {
			continue
		}
		if t.is(candidate) {
			return candidate, nil
		}
	}
	return "", ErrToolNotFound
}

func (t tool) is(path string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--version")
	cmd.Env = append(os.Environ(), "AGY_CLI_DISABLE_AUTO_UPDATE=true")
	hide(cmd)
	out, err := cmd.Output()
	return err == nil && t.version.MatchString(strings.TrimSpace(string(out)))
}

// toolPaths lists where the installers of the tools put them; tests replace it.
var toolPaths = knownToolPaths

func knownToolPaths(command, home string) []string {
	exe := command
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	paths := []string{
		filepath.Join(home, ".local", "bin", exe),
		filepath.Join(home, ".npm-global", "bin", exe),
		filepath.Join(home, ".asdf", "shims", exe),
		"/home/linuxbrew/.linuxbrew/bin/" + exe,
		"/opt/homebrew/bin/" + exe,
		"/usr/local/bin/" + exe,
		"/usr/bin/" + exe,
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		paths = append(paths, filepath.Join(local, command, "bin", exe), filepath.Join(local, "Programs", command, exe))
	}
	if appData := os.Getenv("APPDATA"); appData != "" {
		paths = append(paths, filepath.Join(appData, "npm", command+".cmd"))
	}
	return paths
}

// CodexLogin reads how codex is signed in, without spending usage: "chatgpt", "api_key" or "signed_out".
func CodexLogin(binary string) string {
	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "login", "status")
	cmd.Env = codex.SessionEnv(os.Environ())
	hide(cmd)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	_ = cmd.Run()
	text := out.String()
	switch {
	case strings.Contains(text, "Logged in using ChatGPT"):
		return "chatgpt"
	case strings.Contains(text, "API key"):
		return "api_key"
	}
	return "signed_out"
}
