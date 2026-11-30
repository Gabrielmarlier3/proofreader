// Package pool keeps claude processes started ahead of time and uses each one for a single check.
package pool

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"proofreader/internal/safe"
)

// ErrClosed says the pool was shut down.
var ErrClosed = errors.New("pool: the pool is shut down")

type Process interface {
	Check(ctx context.Context, input string) (json.RawMessage, error)
	Close() error
	Kill() error
}

type Pool struct {
	Start      func() (Process, error)
	Warm       int
	MaxActive  int
	MaxIdle    time.Duration
	SweepEvery time.Duration
	Now        func() time.Time

	once     sync.Once
	slots    chan struct{}
	mu       sync.Mutex
	ready    []waiting
	closed   bool
	retiring sync.WaitGroup
}

type waiting struct {
	process Process
	since   time.Time
}

func (p *Pool) init() {
	p.once.Do(func() { p.slots = make(chan struct{}, p.MaxActive) })
}

// Check runs one check on a process started ahead of time, or on a new one when none is waiting.
func (p *Pool) Check(ctx context.Context, input string) (json.RawMessage, error) {
	p.init()
	select {
	case p.slots <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-p.slots }()
	process, err := p.take()
	if err != nil {
		return nil, err
	}
	p.refill()
	output, err := process.Check(ctx, input)
	p.retire(process, err == nil)
	return output, err
}

// Run starts the waiting processes, replaces the ones idle for too long and shuts everything down when ctx ends.
func (p *Pool) Run(ctx context.Context) {
	p.init()
	p.refill()
	ticker := time.NewTicker(p.SweepEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			p.shutdown()
			return
		case <-ticker.C:
			p.sweep()
		}
	}
}

func (p *Pool) take() (Process, error) {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil, ErrClosed
	}
	if len(p.ready) > 0 {
		next := p.ready[0]
		p.ready = p.ready[1:]
		p.mu.Unlock()
		return next.process, nil
	}
	p.mu.Unlock()
	return p.Start()
}

func (p *Pool) refill() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for !p.closed && len(p.ready) < p.Warm {
		process, err := p.Start()
		if err != nil {
			slog.Error("could not start a waiting claude process", "error", err)
			return
		}
		p.ready = append(p.ready, waiting{process: process, since: p.Now()})
	}
}

func (p *Pool) sweep() {
	p.mu.Lock()
	kept := p.ready[:0]
	var stale []Process
	for _, w := range p.ready {
		if p.Now().Sub(w.since) > p.MaxIdle {
			stale = append(stale, w.process)
			continue
		}
		kept = append(kept, w)
	}
	p.ready = kept
	p.mu.Unlock()
	for _, process := range stale {
		p.retire(process, true)
	}
	p.refill()
}

func (p *Pool) shutdown() {
	p.mu.Lock()
	p.closed = true
	idle := p.ready
	p.ready = nil
	p.mu.Unlock()
	for _, w := range idle {
		p.retire(w.process, true)
	}
	p.retiring.Wait()
}

func (p *Pool) retire(process Process, clean bool) {
	p.retiring.Add(1)
	safe.Go("retire claude process", func() {
		defer p.retiring.Done()
		stop := process.Kill
		if clean {
			stop = process.Close
		}
		if err := stop(); err != nil {
			slog.Error("claude process did not end cleanly", "error", err)
		}
	})
}
