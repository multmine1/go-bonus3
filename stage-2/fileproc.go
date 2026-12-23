package fileproc

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"sort"
	"strings"
	"sync"
)

type Stat struct {
	Path         string
	Lines, Words int
	Err          error
}

func countFile(ctx context.Context, path string) Stat {
	if err := ctx.Err(); err != nil {
		return Stat{Path: path, Err: err}
	}
	f, err := os.Open(path)
	if err != nil {
		return Stat{Path: path, Err: err}
	}
	defer f.Close()
	r := bufio.NewReader(f)
	stat := Stat{Path: path}
	for {
		if err := ctx.Err(); err != nil {
			return Stat{Path: path, Err: err}
		}
		line, err := r.ReadString('\n')
		if line != "" {
			stat.Lines++
			stat.Words += len(strings.Fields(line))
		}
		if errors.Is(err, io.EOF) {
			return stat
		}
		if err != nil {
			return Stat{Path: path, Err: err}
		}
	}
}

func Process(ctx context.Context, paths []string, workers int) ([]Stat, error) {
	return process(ctx, paths, workers, countFile)
}
func process(ctx context.Context, paths []string, workers int, count func(context.Context, string) Stat) ([]Stat, error) {
	out := make([]Stat, 0, len(paths))
	if len(paths) == 0 || ctx.Err() != nil {
		return out, ctx.Err()
	}
	jobs := make(chan string)
	results := make(chan Stat)
	workers = max(1, workers)
	var wg sync.WaitGroup
	wg.Add(workers + 1)
	go func() {
		defer wg.Done()
		defer close(jobs)
		for _, p := range paths {
			select {
			case <-ctx.Done():
				return
			case jobs <- p:
			}
		}
	}()
	for range workers {
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case p, ok := <-jobs:
					if !ok || ctx.Err() != nil {
						return
					}
					v := count(ctx, p)
					if ctx.Err() != nil {
						return
					}
					select {
					case <-ctx.Done():
						return
					case results <- v:
					}
				}
			}
		}()
	}
	go func() { wg.Wait(); close(results) }()
	for v := range results {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, ctx.Err()
}
func Total(stats []Stat) (lines, words, failed int) {
	for _, s := range stats {
		if s.Err != nil {
			failed++
			continue
		}
		lines += s.Lines
		words += s.Words
	}
	return
}
