//go:build unix && !linux

package agent

import (
	"errors"
	"os/exec"
	"syscall"
)

// tree is the process group of one claude process.
type tree struct{}

func prepare(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func attach(cmd *exec.Cmd) (tree, error) {
	return tree{}, nil
}

func (tree) kill(cmd *exec.Cmd) error {
	if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
		return err
	}
	return nil
}

func (tree) release() {}
