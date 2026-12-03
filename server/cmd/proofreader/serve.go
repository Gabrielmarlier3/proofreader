package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"proofreader/internal/agent"
	"proofreader/internal/backend"
	"proofreader/internal/config"
	"proofreader/internal/memory"
	"proofreader/internal/runner"
	"proofreader/internal/safe"
	"proofreader/internal/web"
)

const (
	healthcheckTimeout = 3 * time.Second
	shutdownTimeout    = 15 * time.Second
	checkTimeout       = 30 * time.Second
	minAccessKey       = 32
)

// healthcheck asks the local server for its health route, for the container's healthcheck.
func healthcheck() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	client := http.Client{Timeout: healthcheckTimeout}
	res, err := client.Get("http://127.0.0.1:" + cfg.Port + "/health")
	if err != nil {
		return fmt.Errorf("healthcheck: local health route did not answer: %w", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck: service answered with status %d", res.StatusCode)
	}
	return nil
}

// serve runs the HTTP server configured by environment variables, as the container does.
func serve() (err error) {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	defer func() {
		if err != nil {
			slog.Error("proofreader stopped", "error", err)
		}
	}()
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	accessKey, err := readSecret(cfg.AccessKeyFile, "the access key")
	if err != nil {
		return err
	}
	if len(accessKey) < minAccessKey {
		return fmt.Errorf("main: the access key must have at least %d characters", minAccessKey)
	}
	options, err := serverOptions(cfg)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var remembered *memory.Store
	if cfg.DataDir != "" {
		if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
			return fmt.Errorf("main: create the data directory: %w", err)
		}
		remembered, err = memory.Open(filepath.Join(cfg.DataDir, "memory.db"), time.Now)
		if err != nil {
			return err
		}
		defer remembered.Close()
	}

	options.ChecksPerHour = cfg.ChecksPerHour
	options.Warm = cfg.WarmProcesses
	options.Memory = remembered
	pipeline, err := runner.New(options)
	if err != nil {
		return err
	}
	server := &web.Server{
		AccessKey:    accessKey,
		Service:      pipeline.Service,
		CheckTimeout: checkTimeout,
	}
	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      checkTimeout + 10*time.Second,
		IdleTimeout:       90 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}

	serverStopped := make(chan error, 1)
	safe.Go("http server", func() {
		err := errors.New("http server goroutine panicked")
		defer func() { serverStopped <- err }()
		err = httpServer.ListenAndServe()
	})
	poolStopped := make(chan struct{})
	poolCtx, stopPool := context.WithCancel(context.Background())
	defer stopPool()
	safe.Go("claude pool", func() {
		defer close(poolStopped)
		pipeline.Run(poolCtx)
	})
	slog.Info("proofreader is ready", "port", cfg.Port, "backend", options.Backend, "model", options.Model, "warm_processes", cfg.WarmProcesses, "memory", remembered != nil)

	select {
	case err := <-serverStopped:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		return err
	}
	stopPool()
	select {
	case <-poolStopped:
	case <-shutdownCtx.Done():
		return errors.New("the claude processes did not end in time")
	}
	slog.Info("proofreader stopped after finishing the running checks")
	return nil
}

// serverOptions lists, by hand, everything the backend of the server gets: its binary, model, an empty working directory and the environment.
func serverOptions(cfg config.Config) (runner.Options, error) {
	home := cfg.ClaudeHome
	if cfg.Backend == backend.Codex {
		home = cfg.CodexHome
	}
	workDir := filepath.Join(home, "work")
	if err := os.MkdirAll(workDir, 0o700); err != nil {
		return runner.Options{}, fmt.Errorf("main: create the working directory of %s: %w", cfg.Backend, err)
	}
	if cfg.Backend == backend.Codex {
		return runner.Options{
			Backend: backend.Codex,
			Binary:  cfg.CodexBinary,
			Model:   cfg.CodexModel,
			Dir:     workDir,
			Env:     []string{"PATH=/usr/local/bin:/usr/bin:/bin", "HOME=" + cfg.CodexHome, "SHELL=/bin/sh", "CODEX_HOME=" + cfg.CodexHome},
		}, nil
	}
	token, err := readSecret(cfg.ClaudeTokenFile, "the subscription token")
	if err != nil {
		return runner.Options{}, err
	}
	return runner.Options{
		Backend: backend.Claude,
		Binary:  cfg.ClaudeBinary,
		Model:   cfg.ClaudeModel,
		Dir:     workDir,
		Env: append([]string{
			"PATH=/usr/local/bin:/usr/bin:/bin",
			"HOME=" + cfg.ClaudeHome,
			"SHELL=/bin/sh",
			"CLAUDE_CONFIG_DIR=" + filepath.Join(cfg.ClaudeHome, ".claude"),
			"CLAUDE_CODE_OAUTH_TOKEN=" + token,
		}, agent.Quiet...),
	}, nil
}

func readSecret(path, what string) (string, error) {
	secret, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("main: read %s: %w", what, err)
	}
	value := strings.TrimSpace(string(secret))
	if value == "" {
		return "", fmt.Errorf("main: the file of %s is empty", what)
	}
	return value, nil
}
