package install

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type Options struct {
	Claude    string
	ConfigDir string
	Version   string
}

// Report tells the person what install, uninstall or status found and did.
type Report struct {
	Binary    string
	Claude    string
	ConfigDir string
	Login     *Login
	Browsers  []string
	Sandboxed []string
}

type manifest struct {
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Path           string   `json:"path"`
	Type           string   `json:"type"`
	AllowedOrigins []string `json:"allowed_origins"`
}

// Manifest is the native messaging host manifest pointing the browsers at binary.
func Manifest(binary string) []byte {
	origins := make([]string, 0, len(ExtensionIDs))
	for _, id := range ExtensionIDs {
		origins = append(origins, "chrome-extension://"+id+"/")
	}
	data, _ := json.MarshalIndent(manifest{
		Name:           HostName,
		Description:    "Proofreader: grammar checks with Claude Code",
		Path:           binary,
		Type:           "stdio",
		AllowedOrigins: origins,
	}, "", "  ")
	return append(data, '\n')
}

// Install copies self into the layout, records claude and registers the host in the browsers of this user.
func Install(layout Layout, self string, opts Options) (Report, error) {
	claude, err := FindClaude(opts.Claude, layout.Home)
	if err != nil {
		return Report{}, err
	}
	report := Report{Binary: layout.Binary, Claude: claude, ConfigDir: opts.ConfigDir}
	if login, err := CheckLogin(claude, opts.ConfigDir); err == nil {
		report.Login = &login
	}
	if err := place(self, layout.Binary); err != nil {
		return report, err
	}
	if err := layout.SaveConfig(Config{Claude: claude, ConfigDir: opts.ConfigDir}); err != nil {
		return report, err
	}
	browsers, err := register(layout, opts.Version)
	if err != nil {
		return report, err
	}
	report.Browsers = browsers
	report.Sandboxed = sandboxed(layout)
	return report, nil
}

// Uninstall removes the registrations, the recorded configuration, the log and the binary.
func Uninstall(layout Layout) (Report, error) {
	report := Report{Binary: layout.Binary, Browsers: registered(layout)}
	if err := unregister(layout); err != nil {
		return report, err
	}
	for _, path := range []string{layout.Config, layout.Log, layout.Log + ".old"} {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return report, fmt.Errorf("install: remove %s: %w", path, err)
		}
	}
	if err := os.RemoveAll(layout.Work); err != nil {
		return report, fmt.Errorf("install: remove %s: %w", layout.Work, err)
	}
	if err := removeBinary(layout); err != nil {
		return report, err
	}
	for _, dir := range []string{filepath.Dir(layout.Config), filepath.Dir(layout.Log)} {
		_ = os.Remove(dir)
	}
	return report, nil
}

// Status reports what is installed, without changing anything.
func Status(layout Layout) (Report, error) {
	cfg, err := layout.LoadConfig()
	report := Report{Binary: layout.Binary, Browsers: registered(layout), Sandboxed: sandboxed(layout)}
	if err != nil {
		return report, err
	}
	report.Claude, report.ConfigDir = cfg.Claude, cfg.ConfigDir
	login, err := CheckLogin(cfg.Claude, cfg.ConfigDir)
	if err != nil {
		return report, err
	}
	report.Login = &login
	return report, nil
}

func copyFile(from, to string, mode os.FileMode) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func samePath(a, b string) bool {
	resolvedA, errA := filepath.EvalSymlinks(a)
	resolvedB, errB := filepath.EvalSymlinks(b)
	return errA == nil && errB == nil && resolvedA == resolvedB
}
