package routers

import (
	"io"
	"net/http"
	"time"
)

type Submitter interface {
	Submit(func()) error
}

func NewMux(pool Submitter) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "ok")
	})
	mux.HandleFunc("/enqueue", func(w http.ResponseWriter, _ *http.Request) {
		if err := pool.Submit(func() { time.Sleep(50 * time.Millisecond) }); err != nil {
			http.Error(w, "pool closed", http.StatusServiceUnavailable)
			return
		}
		_, _ = io.WriteString(w, "accepted")
	})
	return mux
}
