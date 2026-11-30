// Command fakeclaude stands in for claude in tests on every system, replaying captured output.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
)

func main() {
	if pids := os.Getenv("FAKE_CLAUDE_PIDS"); pids != "" {
		if file, err := os.OpenFile(pids, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
			fmt.Fprintln(file, strconv.Itoa(os.Getpid()))
			file.Close()
		}
	}
	args := os.Args[1:]
	switch {
	case len(args) > 0 && args[0] == "--version":
		fmt.Println("2.1.332 (Claude Code)")
	case len(args) > 1 && args[0] == "auth" && args[1] == "status":
		os.Exit(status())
	default:
		stream()
	}
}

func status() int {
	data, err := os.ReadFile(os.Getenv("FAKE_CLAUDE_STATUS"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "fakeclaude: FAKE_CLAUDE_STATUS:", err)
		return 2
	}
	os.Stdout.Write(data)
	var login struct {
		LoggedIn bool `json:"loggedIn"`
	}
	if json.Unmarshal(data, &login) != nil || !login.LoggedIn {
		return 1
	}
	return 0
}

func stream() {
	in := bufio.NewReader(os.Stdin)
	if _, err := in.ReadString('\n'); err != nil {
		return
	}
	data, err := os.ReadFile(os.Getenv("FAKE_CLAUDE_STREAM"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "fakeclaude: FAKE_CLAUDE_STREAM:", err)
		os.Exit(2)
	}
	os.Stdout.Write(data)
	_, _ = io.Copy(io.Discard, in)
}
