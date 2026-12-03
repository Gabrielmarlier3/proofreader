//go:build windows

package install

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows/registry"
)

func registryLayout(t *testing.T) (Layout, string, string) {
	t.Helper()
	if os.Getenv("PROOFREADER_REGISTRY_TEST") != "1" {
		t.Skip("writes to HKCU; set PROOFREADER_REGISTRY_TEST=1 to run it, as CI does")
	}
	root := t.TempDir()
	dir := filepath.Join(root, "Programs", "Quindim")
	layout := Layout{
		Home:   root,
		Binary: filepath.Join(dir, "quindim.exe"),
		Config: filepath.Join(dir, "config.json"),
		Log:    filepath.Join(dir, "host.log"),
		Work:   filepath.Join(dir, "work"),
	}
	claude := filepath.Join(root, "claude.exe")
	build := exec.Command("go", "build", "-o", claude, "proofreader/internal/fakeclaude")
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		t.Fatalf("build the fake claude: %v", err)
	}
	status, err := filepath.Abs("../../testdata/claude-auth-status-subscription.json")
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	t.Setenv("FAKE_CLAUDE_STATUS", status)
	self := filepath.Join(root, "download", "quindim.exe")
	if err := os.MkdirAll(filepath.Dir(self), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(self, []byte("binary v1"), 0o755); err != nil {
		t.Fatalf("write self: %v", err)
	}
	t.Cleanup(func() { _ = unregister(layout) })
	return layout, self, claude
}

func readKey(t *testing.T, path, name string) (string, error) {
	t.Helper()
	key, err := registry.OpenKey(registry.CURRENT_USER, path, registry.QUERY_VALUE)
	if err != nil {
		return "", err
	}
	defer key.Close()
	value, _, err := key.GetStringValue(name)
	return value, err
}

func TestInstallRegistersTheHostAndTheInstalledAppsEntry(t *testing.T) {
	layout, self, claude := registryLayout(t)
	old, _, err := registry.CreateKey(registry.CURRENT_USER, oldUninstall, registry.SET_VALUE)
	if err != nil {
		t.Fatalf("create the entry of the old name: %v", err)
	}
	old.Close()
	report, err := Install(layout, self, Options{Claude: claude, Version: "0.1.0-test"})
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	if report.Login == nil || !report.Login.Subscription() {
		t.Fatalf("login %+v, want the subscription", report.Login)
	}
	if value, err := readKey(t, hostKey, ""); err != nil || value != manifestFile(layout) {
		t.Fatalf("HKCU\\%s = %q, %v; want %s", hostKey, value, err, manifestFile(layout))
	}
	if data, err := os.ReadFile(manifestFile(layout)); err != nil || !bytes.Equal(data, Manifest(layout.Binary)) {
		t.Fatalf("manifest = %s, %v", data, err)
	}
	for name, want := range map[string]string{
		"DisplayName":     "Quindim",
		"DisplayVersion":  "0.1.0-test",
		"UninstallString": `"` + layout.Binary + `" uninstall`,
		"InstallLocation": filepath.Dir(layout.Binary),
	} {
		if got, err := readKey(t, uninstallKey, name); err != nil || got != want {
			t.Errorf("Installed apps %s = %q, %v; want %q", name, got, err, want)
		}
	}
	if _, err := registry.OpenKey(registry.CURRENT_USER, oldUninstall, registry.QUERY_VALUE); !errors.Is(err, registry.ErrNotExist) {
		t.Errorf("the Installed apps entry of the old name is still there: %v", err)
	}
	if data, _ := os.ReadFile(layout.Binary); string(data) != "binary v1" {
		t.Fatalf("installed binary = %q", data)
	}
	if cfg, err := layout.LoadConfig(); err != nil || cfg.Claude != claude {
		t.Fatalf("recorded %+v, %v", cfg, err)
	}
}

func TestInstallAgainReplacesTheBinaryAndUninstallRemovesEverything(t *testing.T) {
	layout, self, claude := registryLayout(t)
	if _, err := Install(layout, self, Options{Claude: claude, Version: "0.1.0-test"}); err != nil {
		t.Fatalf("first Install: %v", err)
	}
	if err := os.WriteFile(self, []byte("binary v2"), 0o755); err != nil {
		t.Fatalf("write self: %v", err)
	}
	if _, err := Install(layout, self, Options{Claude: claude, Version: "0.1.0-test"}); err != nil {
		t.Fatalf("second Install: %v", err)
	}
	if data, _ := os.ReadFile(layout.Binary); string(data) != "binary v2" {
		t.Fatalf("installed binary = %q, want the new one", data)
	}
	if _, err := os.Stat(layout.Binary + ".old"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the previous binary was left beside the new one")
	}
	if _, err := Status(layout); err != nil {
		t.Fatalf("Status: %v", err)
	}
	if _, err := Uninstall(layout); err != nil {
		t.Fatalf("Uninstall: %v", err)
	}
	for _, path := range []string{hostKey, uninstallKey} {
		if _, err := readKey(t, path, ""); !errors.Is(err, registry.ErrNotExist) {
			t.Errorf("HKCU\\%s is still there: %v", path, err)
		}
	}
	if _, err := os.Stat(filepath.Dir(layout.Binary)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the programs folder is still there after Uninstall: %v", err)
	}
}
