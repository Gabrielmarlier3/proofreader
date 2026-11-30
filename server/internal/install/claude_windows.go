//go:build windows

package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows/registry"
)

const claudeName = "claude.exe"

func knownClaudePaths(home string) []string {
	appData := os.Getenv("APPDATA")
	local := os.Getenv("LOCALAPPDATA")
	paths := []string{
		filepath.Join(home, ".local", "bin", "claude.exe"),
		filepath.Join(home, ".claude", "local", "claude.exe"),
		filepath.Join(local, "Microsoft", "WinGet", "Links", "claude.exe"),
		filepath.Join(appData, "npm", "node_modules", "@anthropic-ai", "claude-code", "bin", "claude.exe"),
	}
	return append(paths, userPathEntries()...)
}

// userPathEntries reads the user's PATH from the registry, which a browser started before a change does not see.
func userPathEntries() []string {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Environment`, registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer key.Close()
	value, _, err := key.GetStringValue("Path")
	if err != nil {
		return nil
	}
	expanded, err := registry.ExpandString(value)
	if err != nil {
		expanded = value
	}
	var paths []string
	for _, dir := range strings.Split(expanded, ";") {
		if dir = strings.TrimSpace(dir); dir != "" {
			paths = append(paths, filepath.Join(dir, "claude.exe"))
		}
	}
	return paths
}

func hide(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
