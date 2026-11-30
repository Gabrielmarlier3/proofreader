package pool

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"
)

type fake struct {
	id      int
	release chan struct{}
	fail    bool
	mu      sync.Mutex
	ended   string
}

func (f *fake) Check(ctx context.Context, input string) (json.RawMessage, error) {
	if f.release != nil {
		select {
		case <-f.release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if f.fail {
		return nil, errors.New("claude failed")
	}
	return json.RawMessage(`{"process":` + strconv.Itoa(f.id) + `}`), nil
}

func (f *fake) Close() error { f.end("closed"); return nil }
func (f *fake) Kill() error  { f.end("killed"); return nil }

func (f *fake) end(how string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ended = how
}

func (f *fake) how() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ended
}

type factory struct {
	mu      sync.Mutex
	started []*fake
	shape   func(*fake)
}

func (f *factory) start() (Process, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	process := &fake{id: len(f.started) + 1}
	if f.shape != nil {
		f.shape(process)
	}
	f.started = append(f.started, process)
	return process, nil
}

func (f *factory) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.started)
}

func (f *factory) get(i int) *fake {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.started[i]
}

type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func newPool(f *factory, warm int, c *clock) *Pool {
	return &Pool{Start: f.start, Warm: warm, MaxActive: 2, MaxIdle: 30 * time.Minute, SweepEvery: time.Hour, Now: c.Now}
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestCheckUsesTheWaitingProcessOnceAndStartsTheNextOne(t *testing.T) {
	f := &factory{}
	p := newPool(f, 1, &clock{})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { p.Run(ctx); close(done) }()
	eventually(t, "the first waiting process", func() bool { return f.count() == 1 })

	for want := 1; want <= 2; want++ {
		output, err := p.Check(context.Background(), "text")
		if err != nil {
			t.Fatalf("Check %d: %v", want, err)
		}
		if string(output) != `{"process":`+strconv.Itoa(want)+`}` {
			t.Fatalf("check %d ran on %s, want process %d", want, output, want)
		}
		eventually(t, "the used process to close", func() bool { return f.get(want-1).how() == "closed" })
	}
	if f.count() != 3 {
		t.Fatalf("started %d processes, want one waiting after each of the two checks", f.count())
	}
	cancel()
	<-done
	if f.get(2).how() != "closed" {
		t.Fatalf("the waiting process ended as %q after shutdown, want closed", f.get(2).how())
	}
}

func TestCheckStartsAProcessOnDemandWhenNoneIsWaiting(t *testing.T) {
	f := &factory{}
	p := newPool(f, 0, &clock{})
	if _, err := p.Check(context.Background(), "text"); err != nil {
		t.Fatalf("Check: %v", err)
	}
	if f.count() != 1 {
		t.Fatalf("started %d processes, want exactly the one used", f.count())
	}
}

func TestCheckKillsTheProcessOfAFailedCheck(t *testing.T) {
	f := &factory{shape: func(p *fake) { p.fail = true }}
	p := newPool(f, 0, &clock{})
	if _, err := p.Check(context.Background(), "text"); err == nil {
		t.Fatal("Check returned nil, want the failure of the process")
	}
	eventually(t, "the failed process to be killed", func() bool { return f.get(0).how() == "killed" })
}

func TestCheckKillsTheProcessWhenTheCallerGivesUp(t *testing.T) {
	f := &factory{shape: func(p *fake) { p.release = make(chan struct{}) }}
	p := newPool(f, 0, &clock{})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := p.Check(ctx, "text"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Check returned %v, want context.DeadlineExceeded", err)
	}
	eventually(t, "the abandoned process to be killed", func() bool { return f.get(0).how() == "killed" })
}

func TestCheckWaitsForAFreeSlotAndGivesUpWithTheCaller(t *testing.T) {
	release := make(chan struct{})
	f := &factory{shape: func(p *fake) { p.release = release }}
	p := newPool(f, 0, &clock{})
	p.MaxActive = 1
	first := make(chan error, 1)
	go func() {
		_, err := p.Check(context.Background(), "first")
		first <- err
	}()
	eventually(t, "the first check to start", func() bool { return f.count() == 1 })
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := p.Check(ctx, "second"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("second Check returned %v, want context.DeadlineExceeded while the only slot is busy", err)
	}
	if f.count() != 1 {
		t.Fatalf("started %d processes, want none for the check that waited", f.count())
	}
	close(release)
	if err := <-first; err != nil {
		t.Fatalf("first Check: %v", err)
	}
}

func TestSweepReplacesAProcessWaitingForTooLong(t *testing.T) {
	f := &factory{}
	c := &clock{}
	p := newPool(f, 1, c)
	p.init()
	p.refill()
	c.advance(31 * time.Minute)
	p.sweep()
	eventually(t, "the stale process to close", func() bool { return f.get(0).how() == "closed" })
	if f.count() != 2 {
		t.Fatalf("started %d processes, want a fresh one in place of the stale one", f.count())
	}
	c.advance(time.Minute)
	p.sweep()
	if f.count() != 2 || f.get(1).how() != "" {
		t.Fatal("the sweep replaced a process that was waiting for a short time")
	}
}

func TestCheckFailsAfterShutdown(t *testing.T) {
	f := &factory{}
	p := newPool(f, 1, &clock{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	p.Run(ctx)
	if _, err := p.Check(context.Background(), "text"); !errors.Is(err, ErrClosed) {
		t.Fatalf("Check returned %v, want ErrClosed", err)
	}
}
