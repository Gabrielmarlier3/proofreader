// Package runner wires a backend, the pool that runs its checks and the check service, for the server and the native host.
package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"proofreader"
	"proofreader/internal/agent"
	"proofreader/internal/antigravity"
	"proofreader/internal/backend"
	"proofreader/internal/check"
	"proofreader/internal/codex"
	"proofreader/internal/memory"
	"proofreader/internal/pool"
)

const (
	maxActive  = 6
	maxIdle    = 30 * time.Minute
	sweepEvery = time.Minute
)

type Options struct {
	Backend       string
	Binary        string
	Model         string
	Dir           string
	Env           []string
	ChecksPerHour int
	Warm          int
	Memory        *memory.Store
}

type Runner struct {
	Service *check.Service
	pool    *pool.Pool
	stop    func() error
}

// shared runs every check of the pool on one long-running backend process, which outlives the checks.
type shared struct {
	check func(ctx context.Context, input string) (json.RawMessage, error)
}

func (s shared) Check(ctx context.Context, input string) (json.RawMessage, error) {
	return s.check(ctx, input)
}
func (s shared) Close() error { return nil }
func (s shared) Kill() error  { return nil }

// New prepares the pipeline of the backend named in o, Claude when none is; Run starts its waiting processes.
func New(o Options) (*Runner, error) {
	setup := backend.Setup{
		Binary:       o.Binary,
		Model:        o.Model,
		SystemPrompt: proofreader.SystemPrompt,
		Schema:       proofreader.EditsSchema,
		Dir:          o.Dir,
		Env:          o.Env,
	}
	name := o.Backend
	if name == "" {
		name = backend.Claude
	}
	start := func() (pool.Process, error) {
		process, err := agent.Start(agent.Config(setup))
		if err != nil {
			return nil, err
		}
		return process, nil
	}
	warm := o.Warm
	stop := func() error { return nil }
	version := check.Version(o.Model, proofreader.SystemPrompt, proofreader.EditsSchema)
	list := ""
	switch name {
	case backend.Claude:
	case backend.Antigravity:
		start = func() (pool.Process, error) {
			process, err := antigravity.Start(setup)
			if err != nil {
				return nil, err
			}
			return process, nil
		}
	case backend.Codex:
		server, err := codex.New(setup)
		if err != nil {
			return nil, err
		}
		start = func() (pool.Process, error) { return shared{check: server.Check}, nil }
		warm = 0
		stop = server.Close
	default:
		return nil, fmt.Errorf("runner: unknown backend %q", name)
	}
	if name != backend.Claude {
		model := o.Model
		if model == "" {
			model = "default"
		}
		version = check.Version(name+"/"+model, proofreader.SystemPrompt, proofreader.EditsSchema)
		list = name + "/" + version
	}
	processes := &pool.Pool{
		Start:      start,
		Warm:       warm,
		MaxActive:  maxActive,
		MaxIdle:    maxIdle,
		SweepEvery: sweepEvery,
		Now:        time.Now,
	}
	return &Runner{
		Service: &check.Service{
			Checker:       processes,
			ChecksPerHour: o.ChecksPerHour,
			Now:           time.Now,
			Memory:        o.Memory,
			Version:       version,
			WordList:      list,
		},
		pool: processes,
		stop: stop,
	}, nil
}

// Run keeps the backend's processes waiting until ctx ends, then ends all of them.
func (r *Runner) Run(ctx context.Context) {
	r.pool.Run(ctx)
	_ = r.stop()
}
