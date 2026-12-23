package fileproc

import "sync"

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
				stat := countFile(path)
				mu.Lock()
				if stat.Err != nil {
					failed++
				} else {
					lines += stat.Lines
					words += stat.Words
				}
				mu.Unlock()
			}
		}()
	}
	for _, path := range paths {
		jobs <- path
	}
	close(jobs)
	wg.Wait()
	return
}
