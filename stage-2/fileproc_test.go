package fileproc

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func files(t *testing.T) []string {
	t.Helper()
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	if err := os.WriteFile(a, []byte("чай\tи кофе\n\n"+strings.Repeat("X", 100000)), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, nil, 0600); err != nil {
		t.Fatal(err)
	}
	return []string{b, filepath.Join(dir, "missing"), a, a}
}

func TestCountFile(t *testing.T) {
	paths := files(t)
	if v := countFile(context.Background(), paths[0]); v.Err != nil || v.Lines != 0 || v.Words != 0 {
		t.Fatal(v)
	}
	if v := countFile(context.Background(), paths[2]); v.Err != nil || v.Lines != 3 || v.Words != 4 {
		t.Fatal(v)
	}
	if v := countFile(context.Background(), t.TempDir()); v.Err == nil {
		t.Fatal("countFile(directory) returned no error")
	}
}

func TestProcess(t *testing.T) {
	paths := files(t)
	for _, n := range []int{1, 3, 8, 0, -1} {
		stats, err := Process(context.Background(), paths, n)
		if err != nil {
			t.Fatal(err)
		}
		if len(stats) != 4 || stats[0].Path != paths[2] || stats[1].Path != paths[2] || stats[2].Path != paths[0] || stats[3].Err == nil {
			t.Fatal(stats)
		}
		if lines, words, failed := Total(stats); lines != 6 || words != 8 || failed != 1 {
			t.Fatalf("lines=%d words=%d failed=%d, want 6, 8, 1", lines, words, failed)
		}
	}
}

func TestProcessEmptyPaths(t *testing.T) {
	if out, err := Process(context.Background(), nil, 0); err != nil || len(out) != 0 {
		t.Fatal("expected no results for empty paths")
	}
}

func TestTotal(t *testing.T) {
	lines, words, failed := Total([]Stat{{Lines: 3, Words: 10, Err: os.ErrNotExist}, {Lines: 1, Words: 2}})
	if lines != 1 || words != 2 || failed != 1 {
		t.Fatalf("lines=%d words=%d failed=%d, want 1, 2, 1", lines, words, failed)
	}
}

func TestProcessCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, paths := range [][]string{nil, {"missing"}} {
		if out, err := Process(ctx, paths, 2); !errors.Is(err, context.Canceled) || len(out) != 0 {
			t.Fatal(out, err)
		}
	}
	if !errors.Is(countFile(ctx, "abc").Err, context.Canceled) {
		t.Fatal("countFile did not return context.Canceled")
	}
}

func TestProcessTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 0)
	defer cancel()
	if _, err := Process(ctx, []string{"x"}, 1); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}

func TestProcessNoLeak(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{}, 3)
	done := make(chan error, 1)
	var live atomic.Int32
	go func() {
		_, err := process(ctx, make([]string, 1000), 3, func(ctx context.Context, p string) Stat {
			live.Add(1)
			defer live.Add(-1)
			started <- struct{}{}
			<-ctx.Done()
			return Stat{Path: p}
		})
		done <- err
	}()
	for range 3 {
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for workers to start")
		}
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) || live.Load() != 0 {
			t.Fatal(err, live.Load())
		}
	case <-time.After(time.Second):
		t.Fatal("Process did not return after cancellation")
	}
}

func TestProcessKeepsResultsBeforeCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out, err := process(ctx, []string{"first", "stop", "lost"}, 1, func(_ context.Context, p string) Stat {
		if p == "stop" {
			cancel()
		}
		return Stat{Path: p}
	})
	if !errors.Is(err, context.Canceled) || len(out) != 1 || out[0].Path != "first" {
		t.Fatal(out, err)
	}
}
