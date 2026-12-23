package main

import (
	"context"
	"fileproc"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"time"
)

func main() {
	workers := flag.Int("workers", 4, "number of workers")
	timeout := flag.Duration("timeout", 5*time.Second, "overall timeout")
	flag.Parse()
	paths := flag.Args()
	if len(paths) == 0 {
		entries, err := os.ReadDir(".")
		if err != nil {
			log.Fatal(err)
		}
		for _, entry := range entries {
			if entry.Type().IsRegular() {
				paths = append(paths, entry.Name())
			}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	before := runtime.NumGoroutine()
	stats, err := fileproc.Process(ctx, paths, *workers)
	fmt.Printf("goroutines before=%d after=%d, cause=%v\n", before, runtime.NumGoroutine(), err)
	for _, s := range stats {
		fmt.Printf("%s lines=%d words=%d err=%v\n", s.Path, s.Lines, s.Words, s.Err)
	}
	l, w, f := fileproc.Total(stats)
	fmt.Printf("total lines=%d words=%d failed=%d\n", l, w, f)
}
