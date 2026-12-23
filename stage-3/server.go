package workerpool

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"workerpool/app/routers"
)

func NewMux(pool *Pool) *http.ServeMux {
	return routers.NewMux(pool)
}

func Run(ctx context.Context, srv *http.Server, ln net.Listener, drain time.Duration) error {
	serveDone := make(chan error, 1)
	go func() {
		err := srv.Serve(ln)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		serveDone <- err
	}()
	select {
	case err := <-serveDone:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), drain)
	defer cancel()
	err := srv.Shutdown(shutdownCtx)
	if err != nil {
		err = fmt.Errorf("shutdown HTTP server: %w", errors.Join(err, srv.Close()))
	}
	return errors.Join(err, <-serveDone)
}
