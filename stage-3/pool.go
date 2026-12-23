package workerpool

import (
	"context"
	"errors"
	"sync"
)

var ErrPoolClosed = errors.New("workerpool: pool closed")

type Pool struct {
	mu                  sync.Mutex
	closed              bool
	jobs                chan func()
	stopping, done      chan struct{}
	submitters, workers sync.WaitGroup
}

func New(workers, queue int) *Pool {
	p := &Pool{
		jobs:     make(chan func(), max(0, queue)),
		stopping: make(chan struct{}),
		done:     make(chan struct{}),
	}
	workers = max(1, workers)
	p.workers.Add(workers)
	for range workers {
		go func() {
			defer p.workers.Done()
			for task := range p.jobs {
				task()
			}
		}()
	}
	return p
}

func (p *Pool) Submit(task func()) error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return ErrPoolClosed
	}
	p.submitters.Add(1)
	p.mu.Unlock()
	defer p.submitters.Done()
	select {
	case <-p.stopping:
		return ErrPoolClosed
	case p.jobs <- task:
		return nil
	}
}

func (p *Pool) Shutdown(ctx context.Context) error {
	p.mu.Lock()
	if !p.closed {
		p.closed = true
		close(p.stopping)
		go func() {
			p.submitters.Wait()
			close(p.jobs)
			p.workers.Wait()
			close(p.done)
		}()
	}
	p.mu.Unlock()
	select {
	case <-p.done:
		return nil
	default:
	}
	select {
	case <-p.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
