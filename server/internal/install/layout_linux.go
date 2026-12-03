//go:build linux

package install

import (
	"os"
	"path/filepath"
)

// DefaultLayout follows the XDG directories of this user.
func DefaultLayout() (Layout, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Layout{}, err
	}
	return LinuxLayout(home, os.Getenv("XDG_CONFIG_HOME"), os.Getenv("XDG_STATE_HOME")), nil
}

// LinuxLayout builds the layout for a home directory and the XDG overrides, empty when unset, with where the install under the old name lived.
func LinuxLayout(home, configHome, stateHome string) Layout {
	if configHome == "" {
		configHome = filepath.Join(home, ".config")
	}
	if stateHome == "" {
		stateHome = filepath.Join(home, ".local", "state")
	}
	layout := linuxLayout(name, home, configHome, stateHome)
	previous := linuxLayout(oldName, home, configHome, stateHome)
	layout.Previous = &previous
	return layout
}

func linuxLayout(name, home, configHome, stateHome string) Layout {
	state := filepath.Join(stateHome, name)
	return Layout{
		Home:          home,
		BrowserConfig: configHome,
		Binary:        filepath.Join(home, ".local", "bin", name),
		Config:        filepath.Join(configHome, name, "config.json"),
		Log:           filepath.Join(state, "host.log"),
		Work:          filepath.Join(state, "work"),
		Memory:        filepath.Join(state, "memory.db"),
	}
}
