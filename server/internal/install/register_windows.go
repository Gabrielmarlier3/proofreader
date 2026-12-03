//go:build windows

package install

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"golang.org/x/sys/windows/registry"
)

const (
	hostKey      = `Software\Google\Chrome\NativeMessagingHosts\` + HostName
	uninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\Quindim`
	oldUninstall = `Software\Microsoft\Windows\CurrentVersion\Uninstall\Proofreader`
	publisher    = "Gabriel Marliere de Souza"
)

var windowsBrowsers = []struct{ name, dir string }{
	{"Google Chrome", `Google\Chrome\User Data`},
	{"Microsoft Edge", `Microsoft\Edge\User Data`},
	{"Brave", `BraveSoftware\Brave-Browser\User Data`},
	{"Chromium", `Chromium\User Data`},
	{"Vivaldi", `Vivaldi\User Data`},
}

func manifestFile(layout Layout) string {
	return filepath.Join(filepath.Dir(layout.Binary), HostName+".json")
}

// installedBrowsers lists the Chromium browsers with a profile for this user; Chrome's key reaches all of them.
func installedBrowsers() []string {
	local, err := os.UserCacheDir()
	if err != nil {
		return nil
	}
	var found []string
	for _, browser := range windowsBrowsers {
		if info, err := os.Stat(filepath.Join(local, browser.dir)); err == nil && info.IsDir() {
			found = append(found, browser.name)
		}
	}
	return found
}

// register writes the manifest beside the binary, points Chrome's key at it and adds the entry of Installed apps.
func register(layout Layout, version string) ([]string, error) {
	_ = registry.DeleteKey(registry.CURRENT_USER, oldUninstall)
	if err := os.WriteFile(manifestFile(layout), Manifest(layout.Binary), 0o644); err != nil {
		return nil, fmt.Errorf("install: write %s: %w", manifestFile(layout), err)
	}
	key, _, err := registry.CreateKey(registry.CURRENT_USER, hostKey, registry.SET_VALUE)
	if err != nil {
		return nil, fmt.Errorf("install: create HKCU\\%s: %w", hostKey, err)
	}
	err = key.SetStringValue("", manifestFile(layout))
	key.Close()
	if err != nil {
		return nil, fmt.Errorf("install: set HKCU\\%s: %w", hostKey, err)
	}
	if err := writeUninstallEntry(layout, version); err != nil {
		return nil, err
	}
	return installedBrowsers(), nil
}

func writeUninstallEntry(layout Layout, version string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, uninstallKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("install: create HKCU\\%s: %w", uninstallKey, err)
	}
	defer key.Close()
	size := uint32(0)
	if info, err := os.Stat(layout.Binary); err == nil {
		size = uint32(info.Size() / 1024)
	}
	quoted := `"` + layout.Binary + `"`
	values := map[string]string{
		"DisplayName":          "Quindim",
		"DisplayVersion":       version,
		"Publisher":            publisher,
		"DisplayIcon":          layout.Binary + ",0",
		"InstallLocation":      filepath.Dir(layout.Binary),
		"InstallDate":          time.Now().Format("20060102"),
		"UninstallString":      quoted + " uninstall",
		"QuietUninstallString": quoted + " uninstall --quiet",
	}
	for name, value := range values {
		if err := key.SetStringValue(name, value); err != nil {
			return fmt.Errorf("install: set %s of the Installed apps entry: %w", name, err)
		}
	}
	for name, value := range map[string]uint32{"NoModify": 1, "NoRepair": 1, "EstimatedSize": size} {
		if err := key.SetDWordValue(name, value); err != nil {
			return fmt.Errorf("install: set %s of the Installed apps entry: %w", name, err)
		}
	}
	return nil
}

func unregister(layout Layout) error {
	_ = registry.DeleteKey(registry.CURRENT_USER, oldUninstall)
	for _, path := range []string{hostKey, uninstallKey} {
		if err := registry.DeleteKey(registry.CURRENT_USER, path); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return fmt.Errorf("install: delete HKCU\\%s: %w", path, err)
		}
	}
	if err := os.Remove(manifestFile(layout)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("install: remove %s: %w", manifestFile(layout), err)
	}
	return nil
}

func registered(layout Layout) []string {
	key, err := registry.OpenKey(registry.CURRENT_USER, hostKey, registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer key.Close()
	value, _, err := key.GetStringValue("")
	if err != nil || value != manifestFile(layout) {
		return nil
	}
	if data, err := os.ReadFile(value); err != nil || !bytes.Equal(data, Manifest(layout.Binary)) {
		return nil
	}
	return installedBrowsers()
}

func sandboxed(layout Layout) []string {
	return nil
}

// place copies the running binary into the programs folder; a copy that is running is renamed aside, which Windows allows.
func place(self, target string) error {
	if samePath(self, target) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("install: create %s: %w", filepath.Dir(target), err)
	}
	old := target + ".old"
	_ = os.Remove(old)
	if err := os.Rename(target, old); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("install: move the previous binary aside: %w", err)
	}
	if err := copyFile(self, target, 0o755); err != nil {
		_ = os.Rename(old, target)
		return fmt.Errorf("install: copy the binary to %s: %w", target, err)
	}
	_ = os.Remove(old)
	return nil
}

// removeBinary deletes the programs folder, after this process exits when it runs from there.
func removeBinary(layout Layout) error {
	dir := filepath.Dir(layout.Binary)
	if err := os.RemoveAll(dir); err == nil {
		return nil
	}
	script := `ping -n 3 127.0.0.1 >nul & rmdir /s /q "` + dir + `"`
	cmd := exec.Command("cmd.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd.exe /d /c "` + script + `"`, HideWindow: true, CreationFlags: 0x08000000}
	cmd.Dir = os.TempDir()
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("install: schedule the removal of %s: %w", dir, err)
	}
	return cmd.Process.Release()
}
