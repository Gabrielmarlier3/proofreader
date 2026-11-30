//go:build unix

package install

import (
	"os/exec"
	"path/filepath"
)

const claudeName = "claude"

func knownClaudePaths(home string) []string {
	return []string{
		filepath.Join(home, ".local", "bin", "claude"),
		filepath.Join(home, ".claude", "local", "claude"),
		filepath.Join(home, ".npm-global", "bin", "claude"),
		filepath.Join(home, "node_modules", ".bin", "claude"),
		filepath.Join(home, ".yarn", "bin", "claude"),
		"/usr/local/bin/claude",
		"/usr/bin/claude",
	}
}

func hide(cmd *exec.Cmd) {}
