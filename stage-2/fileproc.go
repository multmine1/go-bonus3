package fileproc

import (
	"context"
	"sort"
	"sync"
)

type Stat struct {
	Path         string
	Lines, Words int
	Err          error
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
		for _, path := range paths {
			select {
			case <-ctx.Done():
				return
			case jobs <- path:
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
				case path, ok := <-jobs:
					if !ok || ctx.Err() != nil {
						return
					}
					stat := count(ctx, path)
					if ctx.Err() != nil {
						return
					}
					select {
					case <-ctx.Done():
						return
					case results <- stat:
					}
				}
			}
		}()
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	for stat := range results {
		out = append(out, stat)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, ctx.Err()
}

func Total(stats []Stat) (lines, words, failed int) {
	for _, stat := range stats {
		if stat.Err != nil {
			failed++
			continue
		}
		lines += stat.Lines
		words += stat.Words
	}
	return
}
