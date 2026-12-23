package workerpool

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func wait(t *testing.T, ch <-chan struct{}, event string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for %s", event)
	}
}

func stop(t *testing.T, p *Pool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := p.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestPoolProcessesAll(t *testing.T) {
	p := New(4, 5)
	counts := make([]atomic.Int32, 100)
	for i := range counts {
		if err := p.Submit(func() { counts[i].Add(1) }); err != nil {
			t.Fatal(err)
		}
	}
	stop(t, p)
	for i := range counts {
		if counts[i].Load() != 1 {
			t.Fatalf("task %d ran %d times, want 1", i, counts[i].Load())
		}
	}
}

func TestPoolBoundedConcurrency(t *testing.T) {
	p := New(3, 10)
	started, release := make(chan struct{}, 10), make(chan struct{})
	var active atomic.Int32
	for range 10 {
		if err := p.Submit(func() {
			if active.Add(1) > 3 {
				t.Error("too many workers")
			}
			started <- struct{}{}
			<-release
			active.Add(-1)
		}); err != nil {
			t.Fatal(err)
		}
	}
	for range 3 {
		wait(t, started, "task to start")
	}
	if active.Load() != 3 {
		t.Fatalf("active workers = %d, want 3", active.Load())
	}
	close(release)
	stop(t, p)
	if active.Load() != 0 {
		t.Fatalf("workers still running after shutdown: %d", active.Load())
	}
}

func TestPoolBackpressure(t *testing.T) {
	p := New(1, 1)
	release, started := make(chan struct{}), make(chan struct{})
	if err := p.Submit(func() { close(started); <-release }); err != nil {
		t.Fatal(err)
	}
	wait(t, started, "task to start")
	var ran atomic.Bool
	if err := p.Submit(func() { ran.Store(true) }); err != nil {
		t.Fatal(err)
	}
	blocked := make(chan error, 1)
	go func() { blocked <- p.Submit(func() { t.Error("unexpected task") }) }()
	select {
	case <-blocked:
		t.Fatal("full queue did not block")
	case <-time.After(25 * time.Millisecond):
	}
	done := make(chan error, 1)
	go func() { done <- p.Shutdown(context.Background()) }()
	select {
	case err := <-blocked:
		if !errors.Is(err, ErrPoolClosed) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("submit blocked")
	}
	close(release)
	select {
	case err := <-done:
		if err != nil || !ran.Load() {
			t.Fatal("failed to drain", err)
		}
	case <-time.After(time.Second):
		t.Fatal("did not drain")
	}
}

func TestPoolShutdown(t *testing.T) {
	p := New(3, 2)
	var accepted, ran atomic.Int32
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			err := p.Submit(func() { ran.Add(1) })
			if err == nil {
				accepted.Add(1)
			} else if !errors.Is(err, ErrPoolClosed) {
				t.Error(err)
			}
		}()
	}
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if err := p.Shutdown(context.Background()); err != nil {
				t.Error(err)
			}
		}()
	}
	close(start)
	wg.Wait()
	stop(t, p)
	if ran.Load() != accepted.Load() {
		t.Fatal("lost task")
	}
	if !errors.Is(p.Submit(func() {}), ErrPoolClosed) {
		t.Fatal("admitted after shutdown")
	}
}

func TestPoolShutdownTimeout(t *testing.T) {
	p := New(0, -2)
	release := make(chan struct{})
	if err := p.Submit(func() { <-release }); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	if err := p.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	close(release)
	stop(t, p)
}

func TestPoolNoLeak(t *testing.T) {
	for range 20 {
		p := New(2, 0)
		stop(t, p)
		wait(t, p.done, "pool shutdown")
	}
}
