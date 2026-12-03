package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"proofreader/internal/install"
)

type printer struct {
	out   io.Writer
	text  messages
	quiet bool
}

func newPrinter(quiet bool) printer {
	return printer{out: os.Stdout, text: texts[systemLanguage()], quiet: quiet}
}

func (p printer) line(mark, text string) {
	if !p.quiet || mark == "x" {
		fmt.Fprintf(p.out, "  [%s] %s\n", mark, text)
	}
}

func (p printer) linef(mark, format string, args ...any) {
	p.line(mark, fmt.Sprintf(format, args...))
}

func (p printer) note(format string, args ...any) {
	if !p.quiet {
		fmt.Fprintf(p.out, "\n%s\n", fmt.Sprintf(format, args...))
	}
}

func (p printer) login(login *install.Login) {
	switch {
	case login == nil || !login.LoggedIn:
		p.line("!", p.text.noLogin)
	case !login.Subscription():
		p.linef("!", p.text.apiLogin, login.AuthMethod)
	default:
		p.linef("ok", p.text.subscription, login.SubscriptionType)
	}
}

// found lists the AIs install recorded, with the sign-in of Claude Code when it is one of them.
func (p printer) found(report install.Report) {
	if report.Claude != "" {
		p.linef("ok", p.text.claude, report.Claude)
		p.login(report.Login)
	}
	for _, name := range []string{"codex", "copilot", "antigravity"} {
		if binary := report.Others[name]; binary != "" {
			p.linef("ok", p.text.other, toolNames[name], binary)
		}
	}
}

var toolNames = map[string]string{"codex": "Codex (ChatGPT)", "copilot": "Copilot CLI", "antigravity": "Antigravity CLI (Gemini)"}

func (p printer) browsers(report install.Report) {
	if len(report.Browsers) == 0 {
		p.line("!", p.text.noBrowsers)
	} else {
		p.linef("ok", p.text.browsers, strings.Join(report.Browsers, ", "))
	}
	if len(report.Sandboxed) > 0 {
		p.linef("!", p.text.sandboxed, strings.Join(report.Sandboxed, ", "))
	}
}

func selfPath() (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(self)
}

// runInstall copies this binary into place, records claude and registers the native host.
func runInstall(args []string) error {
	flags := flag.NewFlagSet("install", flag.ContinueOnError)
	claude := flags.String("claude", "", "path of the Claude Code binary")
	configDir := flags.String("claude-config-dir", os.Getenv("CLAUDE_CONFIG_DIR"), "CLAUDE_CONFIG_DIR of the Claude Code login to use")
	quiet := flags.Bool("quiet", false, "print errors only")
	if err := flags.Parse(args); err != nil {
		return err
	}
	p := newPrinter(*quiet)
	layout, err := install.DefaultLayout()
	if err != nil {
		return err
	}
	self, err := selfPath()
	if err != nil {
		return err
	}
	p.note(p.text.title, version)
	report, err := install.Install(layout, self, install.Options{Claude: *claude, ConfigDir: *configDir, Version: version})
	if errors.Is(err, install.ErrClaudeNotFound) {
		if *claude != "" {
			p.line("x", p.text.noClaude)
		} else {
			p.line("x", p.text.noTool)
		}
		return shownError{err}
	}
	if err != nil {
		p.linef("x", p.text.failed, err)
		return shownError{err}
	}
	p.found(report)
	p.linef("ok", p.text.placed, report.Binary)
	p.browsers(report)
	p.note("%s\n%s", p.text.next, p.text.reload)
	return nil
}

// runUninstall removes everything install wrote.
func runUninstall(args []string) error {
	flags := flag.NewFlagSet("uninstall", flag.ContinueOnError)
	quiet := flags.Bool("quiet", false, "print errors only")
	if err := flags.Parse(args); err != nil {
		return err
	}
	p := newPrinter(*quiet)
	layout, err := install.DefaultLayout()
	if err != nil {
		return err
	}
	report, err := install.Uninstall(layout)
	if err != nil {
		p.linef("x", p.text.failed, err)
		return shownError{err}
	}
	if len(report.Browsers) == 0 {
		p.line("ok", p.text.nothing)
		return nil
	}
	p.linef("ok", p.text.removedFrom, strings.Join(report.Browsers, ", "))
	p.line("ok", p.text.removed)
	return nil
}

// runStatus reports the installation without changing it.
func runStatus() error {
	p := newPrinter(false)
	layout, err := install.DefaultLayout()
	if err != nil {
		return err
	}
	p.note(p.text.title, version)
	report, err := install.Status(layout)
	if errors.Is(err, install.ErrNotInstalled) {
		p.line("x", p.text.notInstalled)
		return shownError{err}
	}
	p.linef("ok", p.text.statusInstalled, report.Binary)
	if err != nil {
		p.linef("x", p.text.failed, err)
		return shownError{err}
	}
	p.found(report)
	p.browsers(report)
	return nil
}
