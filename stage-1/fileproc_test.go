package fileproc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	if v := countFile(paths[0]); v.Err != nil || v.Lines != 0 || v.Words != 0 {
		t.Fatal(v)
	}
	if v := countFile(paths[2]); v.Err != nil || v.Lines != 3 || v.Words != 4 {
		t.Fatal(v)
	}
	if v := countFile(t.TempDir()); v.Err == nil {
		t.Fatal("countFile(directory) returned no error")
	}
}

func TestProcess(t *testing.T) {
	paths := files(t)
	for _, n := range []int{1, 3, 8, 0, -1} {
		stats := Process(paths, n)
		if len(stats) != 4 || stats[0].Path != paths[2] || stats[1].Path != paths[2] || stats[2].Path != paths[0] || stats[3].Err == nil {
			t.Fatal(stats)
		}
		if lines, words, failed := Total(stats); lines != 6 || words != 8 || failed != 1 {
			t.Fatalf("lines=%d words=%d failed=%d, want 6, 8, 1", lines, words, failed)
		}
	}
}

func TestProcessEmptyPaths(t *testing.T) {
	if len(Process(nil, 0)) != 0 {
		t.Fatal("expected no results for empty paths")
	}
}

func TestTotal(t *testing.T) {
	lines, words, failed := Total([]Stat{{Lines: 3, Words: 10, Err: os.ErrNotExist}, {Lines: 1, Words: 2}})
	if lines != 1 || words != 2 || failed != 1 {
		t.Fatalf("lines=%d words=%d failed=%d, want 1, 2, 1", lines, words, failed)
	}
}

func TestProcessMutexTotals(t *testing.T) {
	for _, n := range []int{0, 3, 8} {
		if lines, words, failed := ProcessMutex(files(t), n); lines != 6 || words != 8 || failed != 1 {
			t.Fatalf("lines=%d words=%d failed=%d, want 6, 8, 1", lines, words, failed)
		}
	}
}
