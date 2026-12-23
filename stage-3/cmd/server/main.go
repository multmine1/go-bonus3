package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"workerpool"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	addr := flag.String("addr", ":8080", "listen address")
	workers := flag.Int("workers", 4, "number of workers")
	queue := flag.Int("queue", 64, "queue capacity")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	l, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	p := workerpool.New(*workers, *queue)
	srv := &http.Server{Handler: workerpool.NewMux(p), ReadHeaderTimeout: 4 * time.Second}
	log.Printf("listening=%s pid=%d", l.Addr(), os.Getpid())
	err = workerpool.Run(ctx, srv, l, 10*time.Second)
	log.Printf("HTTP stopped: %v", err)
	drain, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	poolErr := p.Shutdown(drain)
	log.Printf("pool stopped: %v", poolErr)
	return errors.Join(err, poolErr)
}
