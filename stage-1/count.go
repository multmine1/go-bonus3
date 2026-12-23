package fileproc

import (
	"bufio"
	"errors"
	"io"
	"os"
	"strings"
)

func countFile(path string) Stat {
	f, err := os.Open(path)
	if err != nil {
		return Stat{Path: path, Err: err}
	}
	defer f.Close()
	reader := bufio.NewReader(f)
	stat := Stat{Path: path}
	for {
		line, err := reader.ReadString('\n')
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
