package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"proofreader/internal/agent"
	"proofreader/internal/antigravity"
	"proofreader/internal/backend"
	"proofreader/internal/codex"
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
	hostCodexModel    = "gpt-6-luna"
)

type hostStatus struct {
	Version   string         `json:"version"`
	Claude    string         `json:"claude,omitempty"`
	ConfigDir string         `json:"claude_config_dir,omitempty"`
	Login     *install.Login `json:"login,omitempty"`
	Backends  []backendState `json:"backends,omitempty"`
	Problem   string         `json:"problem,omitempty"`
}

type backendState struct {
	Name    string `json:"name"`
	Ready   bool   `json:"ready"`
	Problem string `json:"problem,omitempty"`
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
	h := &host.Host{Status: func() any { return statusOf(cfg, cfgErr) }, CheckTimeout: checkTimeout, Unavailable: "not_configured"}
	if cfgErr != nil {
		slog.Error("the native host has no configuration; run proofreader install", "error", cfgErr)
		return h.Serve(os.Stdin, os.Stdout)
	}
	if err := os.MkdirAll(layout.Work, 0o700); err != nil {
		return fmt.Errorf("host: create the working directory: %w", err)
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
	ctx, cancel := context.WithCancel(context.Background())
	made := &pipelines{ctx: ctx, made: map[string]host.Checker{}, options: func(name string) (runner.Options, bool) {
		return hostOptions(cfg, layout, name, remembered)
	}}
	h.For = func(name string) host.Checker {
		if name == "" {
			name = defaultBackend(cfg)
		}
		return made.service(name)
	}
	made.service(defaultBackend(cfg))
	err = h.Serve(os.Stdin, os.Stdout)
	cancel()
	stopped := make(chan struct{})
	go func() {
		made.wg.Wait()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(shutdownTimeout):
	}
	return err
}

// pipelines starts the pipeline of a backend the first time the extension asks for it and keeps it until the host stops.
type pipelines struct {
	ctx     context.Context
	options func(name string) (runner.Options, bool)
	mu      sync.Mutex
	made    map[string]host.Checker
	wg      sync.WaitGroup
}

func (p *pipelines) service(name string) host.Checker {
	p.mu.Lock()
	defer p.mu.Unlock()
	if service, found := p.made[name]; found {
		return service
	}
	options, found := p.options(name)
	if !found {
		return nil
	}
	pipeline, err := runner.New(options)
	if err != nil {
		slog.Error("could not prepare a backend", "backend", name, "error", err)
		return nil
	}
	p.made[name] = pipeline.Service
	p.wg.Add(1)
	safe.Go(name+" pool", func() {
		defer p.wg.Done()
		pipeline.Run(p.ctx)
	})
	return pipeline.Service
}

// hostOptions is what the backend named gets on this computer: the binary install found, its model, an empty working directory and the person's environment without what would bill another way.
func hostOptions(cfg install.Config, layout install.Layout, name string, remembered *memory.Store) (runner.Options, bool) {
	binary := cfg.Binary(name)
	if binary == "" {
		return runner.Options{}, false
	}
	options := runner.Options{Backend: name, Binary: binary, ChecksPerHour: hostChecksPerHour, Memory: remembered}
	switch name {
	case backend.Claude:
		options.Model, options.Dir, options.Warm = "haiku", layout.Work, hostWarmProcesses
		options.Env = agent.SessionEnv(os.Environ(), cfg.ConfigDir)
	case backend.Codex:
		options.Model, options.Dir = hostCodexModel, filepath.Join(layout.Work, name)
		options.Env = codex.SessionEnv(os.Environ())
	case backend.Antigravity:
		options.Dir, options.Warm = filepath.Join(layout.Work, name), hostWarmProcesses
		options.Env = antigravity.SessionEnv(os.Environ())
	default:
		return runner.Options{}, false
	}
	if err := os.MkdirAll(options.Dir, 0o700); err != nil {
		slog.Error("could not create the working directory of a backend", "backend", name, "error", err)
		return runner.Options{}, false
	}
	return options, true
}

// defaultBackend answers an extension that names no backend: Claude when install found it, else the first one it found.
func defaultBackend(cfg install.Config) string {
	for _, name := range backend.Names {
		if cfg.Binary(name) != "" {
			return name
		}
	}
	return backend.Claude
}

// statusOf tells the extension which backends this computer has and whether each one is signed in the way Proofreader allows.
func statusOf(cfg install.Config, cfgErr error) hostStatus {
	if cfgErr != nil {
		return hostStatus{Version: version, Problem: "not_configured"}
	}
	status := hostStatus{Version: version, Claude: cfg.Claude, ConfigDir: cfg.ConfigDir}
	for _, name := range backend.Names {
		binary := cfg.Binary(name)
		if binary == "" {
			continue
		}
		state := backendState{Name: name, Ready: true}
		switch name {
		case backend.Claude:
			login, err := install.CheckLogin(binary, cfg.ConfigDir)
			switch {
			case err != nil:
				state = backendState{Name: name, Problem: "unavailable"}
				status.Problem = "claude_unavailable"
			case !login.LoggedIn:
				state = backendState{Name: name, Problem: "signed_out"}
			case !login.Subscription():
				state = backendState{Name: name, Problem: "api_key"}
			}
			if err == nil {
				status.Login = &login
			}
		case backend.Codex:
			switch install.CodexLogin(binary) {
			case "api_key":
				state = backendState{Name: name, Problem: "api_key"}
			case "signed_out":
				state = backendState{Name: name, Problem: "signed_out"}
			}
		case backend.Antigravity:
		default:
			state = backendState{Name: name, Problem: "unsupported"}
		}
		status.Backends = append(status.Backends, state)
	}
	return status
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
