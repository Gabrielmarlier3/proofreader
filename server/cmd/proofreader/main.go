package main

import (
	"fmt"
	"os"
	"strings"
)

var version = "dev"

const usage = `proofreader %s

Usage:
  proofreader serve        run the HTTP server configured by environment variables
  proofreader healthcheck  ask the local HTTP server for its health
  proofreader version      print the version

The browser starts proofreader itself as a native messaging host.
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "proofreader:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) > 0 && strings.HasPrefix(args[0], "chrome-extension://") {
		return runHost(args[0])
	}
	if len(args) == 0 {
		fmt.Printf(usage, version)
		return nil
	}
	switch args[0] {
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
