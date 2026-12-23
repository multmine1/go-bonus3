package main

import (
	"fileproc"
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	workers := flag.Int("workers", 4, "number of workers")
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
	stats := fileproc.Process(paths, *workers)
	for _, s := range stats {
		fmt.Printf("%s lines=%d words=%d err=%v\n", s.Path, s.Lines, s.Words, s.Err)
	}
	l, w, f := fileproc.Total(stats)
	fmt.Printf("total lines=%d words=%d failed=%d\n", l, w, f)
}
