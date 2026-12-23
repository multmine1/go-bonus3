package fileproc

import (
	"sort"
	"sync"
)

type Stat struct {
	Path         string
	Lines, Words int
	Err          error
}

func Process(paths []string, workers int) []Stat {
	jobs := make(chan string)
	results := make(chan Stat)
	var wg sync.WaitGroup
	workers = max(1, workers)
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for path := range jobs {
				results <- countFile(path)
			}
		}()
	}
	go func() {
		for _, path := range paths {
			jobs <- path
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()
	out := make([]Stat, 0, len(paths))
	for stat := range results {
		out = append(out, stat)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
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
