// Package install places the native host on this computer, finds claude and records what the host needs.
package install

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// HostName is the native messaging name the extension connects to.
const HostName = "dev.marliere.proofreader"

// ExtensionIDs lists the extension builds the host answers: the one loaded from the release zip, pinned by its manifest key.
var ExtensionIDs = []string{"eienmdepmcdainljclahkdmdlabghgim"}

// Layout says where everything the installer writes lives on this computer.
type Layout struct {
	Home          string
	BrowserConfig string
	Binary        string
	Config        string
	Log           string
	Work          string
	Memory        string
}

// Config is what install records for the native host to start claude.
type Config struct {
	Claude    string `json:"claude"`
	ConfigDir string `json:"claude_config_dir,omitempty"`
}

var ErrNotInstalled = errors.New("install: the native host is not installed")

// LoadConfig reads what install recorded.
func (l Layout) LoadConfig() (Config, error) {
	data, err := os.ReadFile(l.Config)
	if errors.Is(err, os.ErrNotExist) {
		return Config{}, ErrNotInstalled
	}
	if err != nil {
		return Config{}, fmt.Errorf("install: read %s: %w", l.Config, err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil || cfg.Claude == "" {
		return Config{}, fmt.Errorf("install: %s is not a valid configuration", l.Config)
	}
	return cfg, nil
}

// SaveConfig records cfg, readable only by this user.
func (l Layout) SaveConfig(cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(l.Config), 0o700); err != nil {
		return fmt.Errorf("install: create %s: %w", filepath.Dir(l.Config), err)
	}
	data, _ := json.MarshalIndent(cfg, "", "  ")
	if err := os.WriteFile(l.Config, append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("install: write %s: %w", l.Config, err)
	}
	return nil
}
