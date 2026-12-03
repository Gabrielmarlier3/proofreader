//go:build windows

package install

import (
	"os"
	"path/filepath"
)

// DefaultLayout keeps everything in the per-user programs folder, %LOCALAPPDATA%\Programs\Quindim, with where the install under the old name lived.
func DefaultLayout() (Layout, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Layout{}, err
	}
	local, err := os.UserCacheDir()
	if err != nil {
		return Layout{}, err
	}
	layout := windowsLayout(home, filepath.Join(local, "Programs", "Quindim"), name)
	previous := windowsLayout(home, filepath.Join(local, "Programs", "Proofreader"), oldName)
	layout.Previous = &previous
	return layout, nil
}

func windowsLayout(home, dir, name string) Layout {
	return Layout{
		Home:   home,
		Binary: filepath.Join(dir, name+".exe"),
		Config: filepath.Join(dir, "config.json"),
		Log:    filepath.Join(dir, "host.log"),
		Work:   filepath.Join(dir, "work"),
		Memory: filepath.Join(dir, "memory.db"),
	}
}
