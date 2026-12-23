package workerpool

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"time"
)

func NewMux(pool *Pool) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "ok") })
	mux.HandleFunc("/enqueue", func(w http.ResponseWriter, _ *http.Request) {
		if err := pool.Submit(func() { time.Sleep(50 * time.Millisecond) }); err != nil {
			http.Error(w, "pool closed", 503)
			return
		}
		_, _ = io.WriteString(w, "accepted")
	})
	return mux
}
func Run(ctx context.Context, srv *http.Server, ln net.Listener, drain time.Duration) error {
	done := make(chan error, 1)
	go func() {
		err := srv.Serve(ln)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		done <- err
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), drain)
	defer cancel()
	err := srv.Shutdown(shutdown)
	if err != nil {
		err = errors.Join(err, srv.Close())
	}
	return errors.Join(err, <-done)
}
