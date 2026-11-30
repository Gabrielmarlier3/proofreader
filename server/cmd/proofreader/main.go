package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"proofreader/internal/install"
)

var version = "dev"

// shownError is an error a command already explained to the person.
type shownError struct{ error }

func (e shownError) Unwrap() error { return e.error }

const usage = `proofreader %s

Usage:
  proofreader install      install the helper for this user and register it in the browsers
      --claude PATH              Claude Code binary to use (default: found automatically)
      --claude-config-dir DIR    CLAUDE_CONFIG_DIR of the login to use (default: $CLAUDE_CONFIG_DIR)
      --quiet                    print errors only
  proofreader uninstall    remove everything install wrote (--quiet: print errors only)
  proofreader status       show what is installed and which Claude login the helper uses
  proofreader serve        run the HTTP server configured by environment variables
  proofreader healthcheck  ask the local HTTP server for its health
  proofreader version      print the version

The browser starts proofreader itself as a native messaging host.
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		var shown shownError
		if !errors.As(err, &shown) {
			fmt.Fprintln(os.Stderr, "proofreader:", err)
		}
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) > 0 && strings.HasPrefix(args[0], "chrome-extension://") {
		return runHost(args[0])
	}
	if len(args) == 0 {
		prepareConsole()
		return openedWithoutArguments()
	}
	switch args[0] {
	case "install":
		prepareConsole()
		return runInstall(args[1:])
	case "uninstall":
		prepareConsole()
		err := runUninstall(args[1:])
		if !slices.Contains(args[1:], "--quiet") {
			pauseIfOpenedAlone(texts[systemLanguage()].pressEnter)
		}
		return err
	case "status":
		prepareConsole()
		return runStatus()
	case "serve":
		return serve()
	case "healthcheck":
		return healthcheck()
	case "version":
		fmt.Println(version)
		return nil
	case "help", "-h", "--help":
		fmt.Printf(usage, version)
		return nil
	}
	fmt.Fprintf(os.Stderr, usage, version)
	return fmt.Errorf("unknown command %q", args[0])
}

func systemLanguage() string {
	return install.SystemLanguage()
}
