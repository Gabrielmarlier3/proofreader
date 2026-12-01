//go:build windows

package install

import (
	"os"
	"path/filepath"
)

// DefaultLayout keeps everything in the per-user programs folder, %LOCALAPPDATA%\Programs\Proofreader.
func DefaultLayout() (Layout, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Layout{}, err
	}
	local, err := os.UserCacheDir()
	if err != nil {
		return Layout{}, err
	}
	dir := filepath.Join(local, "Programs", "Proofreader")
	return Layout{
		Home:   home,
		Binary: filepath.Join(dir, "proofreader.exe"),
		Config: filepath.Join(dir, "config.json"),
		Log:    filepath.Join(dir, "host.log"),
		Work:   filepath.Join(dir, "work"),
		Memory: filepath.Join(dir, "memory.db"),
	}, nil
}
