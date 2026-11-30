//go:build linux

package agent

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestHelperParentThatStartsClaude(t *testing.T) {
	stub := os.Getenv("AGENT_HELPER_STUB")
	if stub == "" {
		t.Skip("only runs as the parent process of TestClaudeDiesWhenItsParentIsKilled")
	}
	process, err := Start(Config{Binary: stub, Model: "haiku", Dir: filepath.Dir(stub), Env: []string{"PATH=/usr/bin:/bin"}})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	fmt.Println(process.cmd.Process.Pid)
	select {}
}

func TestClaudeDiesWhenItsParentIsKilled(t *testing.T) {
	dir := t.TempDir()
	stub := filepath.Join(dir, "claude")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\nexec sleep 60\n"), 0o755); err != nil {
		t.Fatalf("write stub: %v", err)
	}
	parent := exec.Command(os.Args[0], "-test.run=^TestHelperParentThatStartsClaude$")
	parent.Env = append(os.Environ(), "AGENT_HELPER_STUB="+stub)
	out, err := parent.StdoutPipe()
	if err != nil {
		t.Fatalf("parent stdout: %v", err)
	}
	if err := parent.Start(); err != nil {
		t.Fatalf("start parent: %v", err)
	}
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatalf("read the pid of claude: %v", err)
	}
	claude, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil {
		t.Fatalf("pid line %q: %v", line, err)
	}
	if err := parent.Process.Kill(); err != nil {
		t.Fatalf("kill parent: %v", err)
	}
	_ = parent.Wait()
	for deadline := time.Now().Add(3 * time.Second); alive(claude); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("claude (pid %d) survived the SIGKILL of its parent", claude)
		}
	}
}
