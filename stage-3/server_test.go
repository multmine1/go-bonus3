package workerpool

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMux(t *testing.T) {
	p := New(1, 0)
	mux := NewMux(p)
	check := func(path string, code int) {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != code || path == "/" && w.Body.String() != "ok" {
			t.Fatal(w.Code, w.Body)
		}
	}
	check("/", 200)
	check("/enqueue", 200)
	stop(t, p)
	check("/enqueue", 503)
}

type listener struct {
	net.Listener
	closed chan struct{}
}

func (l listener) Close() error {
	err := l.Listener.Close()
	close(l.closed)
	return err
}

func TestGracefulShutdown(t *testing.T) {
	for _, force := range []bool{false, true} {
		raw, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		l := listener{raw, make(chan struct{})}
		ctx, cancel := context.WithCancel(context.Background())
		started, release := make(chan struct{}), make(chan struct{})
		srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			close(started)
			select {
			case <-release:
				_, _ = io.WriteString(w, "complete")
			case <-r.Context().Done():
			}
		})}
		drain := 2 * time.Second
		if force {
			drain = 80 * time.Millisecond
		}
		done := make(chan error, 1)
		go func() { done <- Run(ctx, srv, l, drain) }()
		client := &http.Client{Timeout: 3 * time.Second}
		result := make(chan string, 1)
		go func() {
			resp, err := client.Get("http://" + l.Addr().String() + "/")
			if err != nil {
				result <- ""
				return
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			result <- string(body)
		}()
		wait(t, started, "request handler to start")
		cancel()
		wait(t, l.closed, "listener to close")
		if conn, err := net.DialTimeout("tcp", l.Addr().String(), 300*time.Millisecond); err == nil {
			conn.Close()
			t.Fatal("server accepted a connection after shutdown")
		}
		if !force {
			close(release)
		}
		select {
		case err := <-done:
			if force != errors.Is(err, context.DeadlineExceeded) || !force && err != nil {
				t.Fatal(err)
			}
		case <-time.After(4 * time.Second):
			t.Fatal("Run did not return after shutdown")
		}
		if got := <-result; (got == "complete") == force {
			t.Fatal("response", got)
		}
	}
}

func TestRunReturnsClosedListenerError(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := Run(ctx, &http.Server{}, ln, time.Second); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("Run() error = %v, want net.ErrClosed", err)
	}
}
