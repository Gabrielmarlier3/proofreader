//go:build !windows

package main

import "fmt"

func prepareConsole() {}

func pauseIfOpenedAlone(prompt string) {}

// openedWithoutArguments prints the usage, since on Linux the person runs quindim install.
func openedWithoutArguments() error {
	fmt.Printf(usage, version)
	return nil
}
