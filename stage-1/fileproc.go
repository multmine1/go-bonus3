package fileproc

import (
	"bufio"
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

func countFile(path string) Stat {
	f, err := os.Open(path)
	if err != nil {
		return Stat{Path: path, Err: err}
	}
	defer f.Close()
	r := bufio.NewReader(f)
	stat := Stat{Path: path}
	for {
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
	for v := range results {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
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

func ProcessMutex(paths []string, workers int) (lines, words, failed int) {
	var mu sync.Mutex
	var wg sync.WaitGroup
	jobs := make(chan string)
	workers = max(1, workers)
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			for path := range jobs {
				v := countFile(path)
				mu.Lock()
				if v.Err != nil {
					failed++
				} else {
					lines += v.Lines
					words += v.Words
				}
				mu.Unlock()
			}
		}()
	}
	for _, p := range paths {
		jobs <- p
	}
	close(jobs)
	wg.Wait()
	return
}
