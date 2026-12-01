package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"proofreader/internal/agent"
	"proofreader/internal/host"
	"proofreader/internal/install"
	"proofreader/internal/memory"
	"proofreader/internal/runner"
	"proofreader/internal/safe"
)

const (
	hostChecksPerHour = 300
	hostWarmProcesses = 1
	maxLog            = 1 << 20
)

type hostStatus struct {
	Version   string         `json:"version"`
	Claude    string         `json:"claude,omitempty"`
	ConfigDir string         `json:"claude_config_dir,omitempty"`
	Login     *install.Login `json:"login,omitempty"`
	Problem   string         `json:"problem,omitempty"`
}

// runHost answers the extension that started this process, until the browser closes its pipe.
func runHost(origin string) (err error) {
	layout, err := install.DefaultLayout()
	if err != nil {
		return err
	}
	closeLog := logTo(layout.Log)
	defer closeLog()
	slog.Info("native host started", "version", version, "origin", origin)
	defer func() {
		if err != nil {
			slog.Error("native host stopped", "error", err)
			return
		}
		slog.Info("native host stopped")
	}()

	cfg, cfgErr := layout.LoadConfig()
	status := func() any {
		if cfgErr != nil {
			return hostStatus{Version: version, Problem: "not_configured"}
		}
		login, err := install.CheckLogin(cfg.Claude, cfg.ConfigDir)
		if err != nil {
			return hostStatus{Version: version, Claude: cfg.Claude, ConfigDir: cfg.ConfigDir, Problem: "claude_unavailable"}
		}
		return hostStatus{Version: version, Claude: cfg.Claude, ConfigDir: cfg.ConfigDir, Login: &login}
	}
	h := &host.Host{Status: status, CheckTimeout: checkTimeout, Unavailable: "not_configured"}
	if cfgErr != nil {
		slog.Error("the native host has no configuration; run proofreader install", "error", cfgErr)
		return h.Serve(os.Stdin, os.Stdout)
	}
	if err := os.MkdirAll(layout.Work, 0o700); err != nil {
		return fmt.Errorf("host: create the working directory of claude: %w", err)
	}
	var remembered *memory.Store
	if err := os.MkdirAll(filepath.Dir(layout.Memory), 0o700); err == nil {
		if remembered, err = memory.Open(layout.Memory, time.Now); err != nil {
			slog.Error("the native host runs without memory", "error", err)
			remembered = nil
		} else {
			defer remembered.Close()
		}
	}
	pipeline := runner.New(runner.Options{
		Binary:        cfg.Claude,
		Model:         "haiku",
		Dir:           layout.Work,
		Env:           agent.SessionEnv(os.Environ(), cfg.ConfigDir),
		ChecksPerHour: hostChecksPerHour,
		Warm:          hostWarmProcesses,
		Memory:        remembered,
	})
	h.Service = pipeline.Service
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	safe.Go("claude pool", func() {
		defer close(stopped)
		pipeline.Run(ctx)
	})
	err = h.Serve(os.Stdin, os.Stdout)
	cancel()
	select {
	case <-stopped:
	case <-time.After(shutdownTimeout):
	}
	return err
}

// logTo sends the logs to a file of at most about 1 MB, since a browser may give the host no stderr.
func logTo(path string) func() {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return func() {}
	}
	if info, err := os.Stat(path); err == nil && info.Size() > maxLog {
		_ = os.Rename(path, path+".old")
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return func() {}
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(file, nil)))
	return func() { file.Close() }
}
