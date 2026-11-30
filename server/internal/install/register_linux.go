//go:build linux

package install

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var linuxBrowsers = []struct{ name, dir string }{
	{"Google Chrome", "google-chrome"},
	{"Google Chrome Beta", "google-chrome-beta"},
	{"Google Chrome Dev", "google-chrome-unstable"},
	{"Chromium", "chromium"},
	{"Brave", "BraveSoftware/Brave-Browser"},
	{"Brave Beta", "BraveSoftware/Brave-Browser-Beta"},
	{"Brave Nightly", "BraveSoftware/Brave-Browser-Nightly"},
	{"Microsoft Edge", "microsoft-edge"},
	{"Microsoft Edge Beta", "microsoft-edge-beta"},
	{"Microsoft Edge Dev", "microsoft-edge-dev"},
	{"Vivaldi", "vivaldi"},
}

var sandboxedBrowsers = []struct{ name, dir string }{
	{"Google Chrome (Flatpak)", ".var/app/com.google.Chrome"},
	{"Chromium (Flatpak)", ".var/app/org.chromium.Chromium"},
	{"Brave (Flatpak)", ".var/app/com.brave.Browser"},
	{"Microsoft Edge (Flatpak)", ".var/app/com.microsoft.Edge"},
	{"Vivaldi (Flatpak)", ".var/app/com.vivaldi.Vivaldi"},
	{"Chromium (Snap)", "snap/chromium"},
	{"Brave (Snap)", "snap/brave"},
}

func manifestPath(layout Layout, dir string) string {
	return filepath.Join(layout.BrowserConfig, dir, "NativeMessagingHosts", HostName+".json")
}

// register writes the host manifest for every browser this user has run, each in its own folder.
func register(layout Layout, version string) ([]string, error) {
	data := Manifest(layout.Binary)
	var done []string
	for _, browser := range linuxBrowsers {
		if info, err := os.Stat(filepath.Join(layout.BrowserConfig, browser.dir)); err != nil || !info.IsDir() {
			continue
		}
		path := manifestPath(layout, browser.dir)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return done, fmt.Errorf("install: create %s: %w", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return done, fmt.Errorf("install: write %s: %w", path, err)
		}
		done = append(done, browser.name)
	}
	return done, nil
}

func unregister(layout Layout) error {
	for _, browser := range linuxBrowsers {
		if err := os.Remove(manifestPath(layout, browser.dir)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("install: remove the manifest of %s: %w", browser.name, err)
		}
	}
	return nil
}

func registered(layout Layout) []string {
	want := Manifest(layout.Binary)
	var found []string
	for _, browser := range linuxBrowsers {
		if data, err := os.ReadFile(manifestPath(layout, browser.dir)); err == nil && bytes.Equal(data, want) {
			found = append(found, browser.name)
		}
	}
	return found
}

func sandboxed(layout Layout) []string {
	var found []string
	for _, browser := range sandboxedBrowsers {
		if info, err := os.Stat(filepath.Join(layout.Home, browser.dir)); err == nil && info.IsDir() {
			found = append(found, browser.name)
		}
	}
	return found
}

// place copies the running binary to its installed path, replacing an older one atomically.
func place(self, target string) error {
	if samePath(self, target) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("install: create %s: %w", filepath.Dir(target), err)
	}
	staged := target + ".new"
	if err := copyFile(self, staged, 0o755); err != nil {
		return fmt.Errorf("install: copy the binary to %s: %w", staged, err)
	}
	if err := os.Rename(staged, target); err != nil {
		return fmt.Errorf("install: put the binary at %s: %w", target, err)
	}
	return nil
}

func removeBinary(layout Layout) error {
	if err := os.Remove(layout.Binary); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("install: remove %s: %w", layout.Binary, err)
	}
	return nil
}
