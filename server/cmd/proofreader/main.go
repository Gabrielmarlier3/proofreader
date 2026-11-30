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

	"proofreader"
	"proofreader/internal/agent"
	"proofreader/internal/check"
	"proofreader/internal/config"
	"proofreader/internal/pool"
	"proofreader/internal/safe"
	"proofreader/internal/web"
)

const (
	healthcheckArg     = "healthcheck"
	healthcheckTimeout = 3 * time.Second
	shutdownTimeout    = 15 * time.Second
	checkTimeout       = 30 * time.Second
	maxActive          = 2
	maxIdle            = 30 * time.Minute
	sweepEvery         = time.Minute
	minAccessKey       = 32
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("proofreader stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if len(os.Args) > 1 && os.Args[1] == healthcheckArg {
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

	token, err := readSecret(cfg.ClaudeTokenFile, "the subscription token")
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
	workDir := filepath.Join(cfg.ClaudeHome, "work")
	if err := os.MkdirAll(workDir, 0o700); err != nil {
		return fmt.Errorf("main: create the working directory of claude: %w", err)
	}
	claude := agent.Config{
		Binary:       cfg.ClaudeBinary,
		Model:        cfg.ClaudeModel,
		SystemPrompt: proofreader.SystemPrompt,
		Schema:       proofreader.EditsSchema,
		Dir:          workDir,
		Env: []string{
			"PATH=/usr/local/bin:/usr/bin:/bin",
			"HOME=" + cfg.ClaudeHome,
			"SHELL=/bin/sh",
			"CLAUDE_CONFIG_DIR=" + filepath.Join(cfg.ClaudeHome, ".claude"),
			"CLAUDE_CODE_OAUTH_TOKEN=" + token,
			"DISABLE_AUTOUPDATER=1",
			"CLAUDE_CODE_DISABLE_AUTO_MEMORY=1",
			"CLAUDE_CODE_DISABLE_CLAUDE_MDS=1",
			"CLAUDE_CODE_MAX_RETRIES=2",
		},
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	processes := &pool.Pool{
		Start: func() (pool.Process, error) {
			process, err := agent.Start(claude)
			if err != nil {
				return nil, err
			}
			return process, nil
		},
		Warm:       cfg.WarmProcesses,
		MaxActive:  maxActive,
		MaxIdle:    maxIdle,
		SweepEvery: sweepEvery,
		Now:        time.Now,
	}
	server := &web.Server{
		AccessKey:    accessKey,
		Service:      &check.Service{Checker: processes, ChecksPerHour: cfg.ChecksPerHour, Now: time.Now},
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
		processes.Run(poolCtx)
	})
	slog.Info("proofreader is ready", "port", cfg.Port, "model", cfg.ClaudeModel, "warm_processes", cfg.WarmProcesses)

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
