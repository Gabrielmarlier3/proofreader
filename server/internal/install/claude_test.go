//go:build unix

package install

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func fakeClaude(t *testing.T, dir, version, status string, statusExit int) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	path := filepath.Join(dir, "claude")
	script := "#!/bin/sh\nif [ \"$1\" = --version ]; then echo '" + version + "'; exit 0; fi\n" +
		"if [ \"$1\" = auth ]; then echo \"CONFIG=$CLAUDE_CONFIG_DIR KEY=$ANTHROPIC_API_KEY\" >> \"" + filepath.Join(dir, "seen") + "\"; cat '" + status + "'; exit " + string(rune('0'+statusExit)) + "; fi\nexit 2\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake claude: %v", err)
	}
	return path
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	path, err := filepath.Abs(filepath.Join("../../testdata", name))
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	return path
}

func TestFindClaudeTakesTheGivenPathThenPATHThenTheInstallerPlaces(t *testing.T) {
	home := t.TempDir()
	status := fixture(t, "claude-auth-status-subscription.json")
	given := fakeClaude(t, filepath.Join(home, "custom"), "2.1.332 (Claude Code)", status, 0)
	if got, err := FindClaude(given, home); err != nil || got != given {
		t.Fatalf("FindClaude(given) = %q, %v", got, err)
	}
	onPath := fakeClaude(t, filepath.Join(home, "path"), "2.1.332 (Claude Code)", status, 0)
	t.Setenv("PATH", filepath.Dir(onPath))
	if got, err := FindClaude("", home); err != nil || got != onPath {
		t.Fatalf("FindClaude from PATH = %q, %v", got, err)
	}
	t.Setenv("PATH", t.TempDir())
	native := fakeClaude(t, filepath.Join(home, ".local", "bin"), "2.1.332 (Claude Code)", status, 0)
	if got, err := FindClaude("", home); err != nil || got != native {
		t.Fatalf("FindClaude from the native installer place = %q, %v", got, err)
	}
}

func TestFindClaudeSkipsABinaryThatIsNotClaudeCode(t *testing.T) {
	home := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	fakeClaude(t, filepath.Join(home, ".local", "bin"), "Claude 1.0.0", fixture(t, "claude-auth-status-subscription.json"), 0)
	if _, err := FindClaude("", home); !errors.Is(err, ErrClaudeNotFound) {
		t.Fatalf("FindClaude returned %v, want ErrClaudeNotFound for the desktop app", err)
	}
}

func TestCheckLoginReadsTheSubscriptionWithTheHostEnvironment(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-must-not-reach")
	claude := fakeClaude(t, dir, "2.1.332 (Claude Code)", fixture(t, "claude-auth-status-subscription.json"), 0)
	login, err := CheckLogin(claude, "/home/someone/.claude-personal")
	if err != nil {
		t.Fatalf("CheckLogin: %v", err)
	}
	if !login.Subscription() || login.SubscriptionType != "max" {
		t.Fatalf("login = %+v, want a max subscription", login)
	}
	seen, _ := os.ReadFile(filepath.Join(dir, "seen"))
	if string(seen) != "CONFIG=/home/someone/.claude-personal KEY=\n" {
		t.Fatalf("claude ran with %q, want the given config directory and no API key", seen)
	}
}

func TestCheckLoginReportsASignedOutClaude(t *testing.T) {
	claude := fakeClaude(t, t.TempDir(), "2.1.332 (Claude Code)", fixture(t, "claude-auth-status-logged-out.json"), 1)
	login, err := CheckLogin(claude, "")
	if err != nil {
		t.Fatalf("CheckLogin: %v", err)
	}
	if login.LoggedIn || login.Subscription() {
		t.Fatalf("login = %+v, want signed out", login)
	}
}

func TestConfigRoundTripsAndReportsAMissingInstall(t *testing.T) {
	layout := LinuxLayout(t.TempDir(), "", "")
	if _, err := layout.LoadConfig(); !errors.Is(err, ErrNotInstalled) {
		t.Fatalf("LoadConfig before install returned %v, want ErrNotInstalled", err)
	}
	want := Config{Claude: "/home/someone/.local/bin/claude", ConfigDir: "/home/someone/.claude-personal"}
	if err := layout.SaveConfig(want); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	got, err := layout.LoadConfig()
	if err != nil || got != want {
		t.Fatalf("LoadConfig = %+v, %v; want %+v", got, err, want)
	}
	info, _ := os.Stat(layout.Config)
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("config mode %v, want 0600", info.Mode().Perm())
	}
}
