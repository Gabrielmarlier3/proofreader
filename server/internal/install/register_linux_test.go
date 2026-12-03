//go:build linux

package install

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func linuxHome(t *testing.T) (Layout, string) {
	t.Helper()
	home := t.TempDir()
	for _, dir := range []string{".config/google-chrome", ".config/BraveSoftware/Brave-Browser", ".var/app/com.brave.Browser"} {
		if err := os.MkdirAll(filepath.Join(home, dir), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
	}
	t.Setenv("PATH", t.TempDir()+":/usr/bin:/bin")
	fakeClaude(t, filepath.Join(home, ".local", "bin"), "2.1.332 (Claude Code)", fixture(t, "claude-auth-status-subscription.json"), 0)
	self := filepath.Join(t.TempDir(), "quindim")
	if err := os.WriteFile(self, []byte("binary v1"), 0o755); err != nil {
		t.Fatalf("write self: %v", err)
	}
	return LinuxLayout(home, "", ""), self
}

func TestInstallRegistersTheHostForEachBrowserFolderThatExists(t *testing.T) {
	layout, self := linuxHome(t)
	report, err := Install(layout, self, Options{ConfigDir: "/home/someone/.claude-personal"})
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if !slices.Equal(report.Browsers, []string{"Google Chrome", "Brave"}) {
		t.Fatalf("registered in %v, want Chrome and Brave", report.Browsers)
	}
	if !slices.Equal(report.Sandboxed, []string{"Brave (Flatpak)"}) {
		t.Fatalf("sandboxed %v, want the Flatpak Brave", report.Sandboxed)
	}
	if report.Login == nil || !report.Login.Subscription() {
		t.Fatalf("login %+v, want the subscription", report.Login)
	}
	for _, dir := range []string{"google-chrome", "BraveSoftware/Brave-Browser"} {
		data, err := os.ReadFile(filepath.Join(layout.BrowserConfig, dir, "NativeMessagingHosts", HostName+".json"))
		if err != nil {
			t.Fatalf("manifest for %s: %v", dir, err)
		}
		var m manifest
		if err := json.Unmarshal(data, &m); err != nil || m.Path != layout.Binary || m.Type != "stdio" || m.Name != HostName || !slices.Equal(m.AllowedOrigins, []string{"chrome-extension://" + ExtensionIDs[0] + "/"}) {
			t.Fatalf("manifest for %s = %s", dir, data)
		}
	}
	if _, err := os.Stat(filepath.Join(layout.BrowserConfig, "chromium", "NativeMessagingHosts")); !os.IsNotExist(err) {
		t.Fatal("install created a folder for Chromium, which this user never ran")
	}
	if data, _ := os.ReadFile(layout.Binary); string(data) != "binary v1" {
		t.Fatalf("installed binary = %q", data)
	}
	if info, _ := os.Stat(layout.Binary); info.Mode().Perm() != 0o755 {
		t.Fatalf("binary mode %v, want 0755", info.Mode().Perm())
	}
	cfg, err := layout.LoadConfig()
	if err != nil || cfg.ConfigDir != "/home/someone/.claude-personal" || cfg.Claude != filepath.Join(layout.Home, ".local", "bin", "claude") {
		t.Fatalf("recorded %+v, %v", cfg, err)
	}
}

func TestInstallAgainReplacesTheBinaryAndStatusSeesIt(t *testing.T) {
	layout, self := linuxHome(t)
	if _, err := Install(layout, self, Options{}); err != nil {
		t.Fatalf("first Install: %v", err)
	}
	if err := os.WriteFile(self, []byte("binary v2"), 0o755); err != nil {
		t.Fatalf("write self: %v", err)
	}
	if _, err := Install(layout, self, Options{}); err != nil {
		t.Fatalf("second Install: %v", err)
	}
	if data, _ := os.ReadFile(layout.Binary); string(data) != "binary v2" {
		t.Fatalf("installed binary = %q, want the new one", data)
	}
	report, err := Status(layout)
	if err != nil || !slices.Equal(report.Browsers, []string{"Google Chrome", "Brave"}) || report.Login == nil {
		t.Fatalf("Status = %+v, %v", report, err)
	}
}

func TestUninstallLeavesNothingBehind(t *testing.T) {
	layout, self := linuxHome(t)
	if _, err := Install(layout, self, Options{}); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if err := os.MkdirAll(layout.Work, 0o700); err != nil {
		t.Fatalf("mkdir work: %v", err)
	}
	report, err := Uninstall(layout)
	if err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	if !slices.Equal(report.Browsers, []string{"Google Chrome", "Brave"}) {
		t.Fatalf("Uninstall reported %v", report.Browsers)
	}
	for _, path := range []string{layout.Binary, layout.Config, layout.Work, filepath.Join(layout.BrowserConfig, "google-chrome", "NativeMessagingHosts", HostName+".json")} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("%s is still there after Uninstall", path)
		}
	}
	if _, err := Status(layout); err != ErrNotInstalled {
		t.Fatalf("Status after Uninstall returned %v, want ErrNotInstalled", err)
	}
}

func noOtherTools(t *testing.T) {
	t.Helper()
	t.Setenv("PATH", t.TempDir())
	saved := toolPaths
	toolPaths = func(string, string) []string { return nil }
	t.Cleanup(func() { toolPaths = saved })
}

func TestInstallFailsWithoutClaudeCode(t *testing.T) {
	layout, self := linuxHome(t)
	noOtherTools(t)
	if err := os.Remove(filepath.Join(layout.Home, ".local", "bin", "claude")); err != nil {
		t.Fatalf("remove fake claude: %v", err)
	}
	if _, err := Install(layout, self, Options{}); err == nil || !os.IsNotExist(statErr(layout.Binary)) {
		t.Fatalf("Install returned %v and left a binary, want ErrClaudeNotFound and nothing installed", err)
	}
}

func statErr(path string) error {
	_, err := os.Stat(path)
	return err
}

func TestInstallRecordsAnotherAIWhenClaudeCodeIsMissing(t *testing.T) {
	layout, self := linuxHome(t)
	noOtherTools(t)
	if err := os.Remove(filepath.Join(layout.Home, ".local", "bin", "claude")); err != nil {
		t.Fatalf("remove fake claude: %v", err)
	}
	bin := t.TempDir()
	codex := filepath.Join(bin, "codex")
	if err := os.WriteFile(codex, []byte("#!/bin/sh\necho 'codex-cli 0.166.0'\n"), 0o755); err != nil {
		t.Fatalf("write fake codex: %v", err)
	}
	shim := filepath.Join(bin, "copilot")
	if err := os.WriteFile(shim, []byte("#!/bin/sh\necho 'GitHub Copilot CLI was not found.'\n"), 0o755); err != nil {
		t.Fatalf("write editor shim: %v", err)
	}
	t.Setenv("PATH", bin)
	report, err := Install(layout, self, Options{})
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	cfg, err := layout.LoadConfig()
	if err != nil || cfg.Codex != codex || cfg.Claude != "" || cfg.Copilot != "" || report.Others["codex"] != codex {
		t.Fatalf("config %+v (%v), report %+v", cfg, err, report)
	}
}

func TestInstallMovesAnInstallUnderTheOldNameAndKeepsThePersonsOtherFiles(t *testing.T) {
	layout, self := linuxHome(t)
	old := *layout.Previous
	for path, data := range map[string]string{
		old.Binary:          "old binary",
		old.Config:          `{"claude": "/usr/bin/claude"}`,
		old.Memory:          "remembered",
		old.Memory + "-wal": "wal",
		old.Log:             "log",
		filepath.Join(filepath.Dir(old.Config), "access-key"): "the person's own file",
	} {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}
	if _, err := Install(layout, self, Options{}); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if data, _ := os.ReadFile(layout.Memory); string(data) != "remembered" {
		t.Fatalf("memory at the new place = %q", data)
	}
	if data, _ := os.ReadFile(layout.Memory + "-wal"); string(data) != "wal" {
		t.Fatalf("memory journal at the new place = %q", data)
	}
	for _, gone := range []string{old.Binary, old.Config, old.Memory, old.Log} {
		if _, err := os.Stat(gone); !os.IsNotExist(err) {
			t.Errorf("%s is still there", gone)
		}
	}
	if data, _ := os.ReadFile(filepath.Join(filepath.Dir(old.Config), "access-key")); string(data) != "the person's own file" {
		t.Fatal("a file of the person in the old folder was removed")
	}
	if !strings.HasSuffix(layout.Binary, "/.local/bin/quindim") {
		t.Fatalf("binary at %s", layout.Binary)
	}
}
