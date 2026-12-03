//go:build windows

package main

import (
	"bufio"
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

const codePageUTF8 = 65001

var getConsoleProcessList = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleProcessList")

// prepareConsole makes the console print UTF-8, so accents of the messages show right.
func prepareConsole() {
	_ = windows.SetConsoleOutputCP(codePageUTF8)
}

// ownsConsole is true when this process is alone in its console, as when it is opened from Explorer.
func ownsConsole() bool {
	var pids [2]uint32
	n, _, _ := getConsoleProcessList.Call(uintptr(unsafe.Pointer(&pids[0])), 2)
	return n == 1
}

// pauseIfOpenedAlone waits for Enter before the console window of a double-clicked run closes.
func pauseIfOpenedAlone(prompt string) {
	if !ownsConsole() {
		return
	}
	fmt.Printf("\n%s", prompt)
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}

// openedWithoutArguments installs, as a double click on the downloaded exe should.
func openedWithoutArguments() error {
	err := runInstall(nil)
	pauseIfOpenedAlone(texts[systemLanguage()].pressEnter)
	return err
}
