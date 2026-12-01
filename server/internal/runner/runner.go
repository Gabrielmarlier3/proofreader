// Package runner wires claude, the pool of claude processes and the check service, for the server and the native host.
package runner

import (
	"context"
	"time"

	"proofreader"
	"proofreader/internal/agent"
	"proofreader/internal/check"
	"proofreader/internal/memory"
	"proofreader/internal/pool"
)

const (
	maxActive  = 6
	maxIdle    = 30 * time.Minute
	sweepEvery = time.Minute
)

type Options struct {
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
}

// New prepares the pipeline; Run starts its waiting processes.
func New(o Options) *Runner {
	claude := agent.Config{
		Binary:       o.Binary,
		Model:        o.Model,
		SystemPrompt: proofreader.SystemPrompt,
		Schema:       proofreader.EditsSchema,
		Dir:          o.Dir,
		Env:          o.Env,
	}
	processes := &pool.Pool{
		Start: func() (pool.Process, error) {
			process, err := agent.Start(claude)
			if err != nil {
				return nil, err
			}
			return process, nil
		},
		Warm:       o.Warm,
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
			Version:       check.Version(o.Model, proofreader.SystemPrompt, proofreader.EditsSchema),
		},
		pool: processes,
	}
}

// Run keeps claude processes waiting until ctx ends, then ends all of them.
func (r *Runner) Run(ctx context.Context) {
	r.pool.Run(ctx)
}
