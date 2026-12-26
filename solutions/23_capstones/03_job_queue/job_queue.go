// job_queue: Background job queue (one possible solution)

package jobqueue

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var (
	ErrFull   = errors.New("queue is full")
	ErrClosed = errors.New("queue is closed")
)

type Job struct {
	Name string
	Run  func(ctx context.Context) error
}

type Options struct {
	Workers     int
	Size        int
	MaxAttempts int
	Backoff     time.Duration
	OnDead      func(name string, err error)
}

type Queue struct {
	o      Options
	ctx    context.Context // given to the jobs
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu     sync.Mutex // guards closed, and sending on and closing jobs
	closed bool
	jobs   chan Job
}

func New(o Options) *Queue {
	q := &Queue{o: o, jobs: make(chan Job, o.Size)}
	q.ctx, q.cancel = context.WithCancel(context.Background())
	for range o.Workers {
		q.wg.Go(func() {
			for j := range q.jobs {
				q.process(j)
			}
		})
	}
	return q
}

func (q *Queue) Enqueue(j Job) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return ErrClosed
	}
	select {
	case q.jobs <- j:
		return nil
	default:
		return ErrFull
	}
}

// process runs one job until it succeeds or its attempts are used up.
func (q *Queue) process(j Job) {
	var err error
	for attempt := 1; attempt <= q.o.MaxAttempts; attempt++ {
		if attempt > 1 {
			select {
			case <-time.After(q.o.Backoff):
			case <-q.ctx.Done():
				q.dead(j, errors.Join(q.ctx.Err(), err))
				return
			}
		}
		if err = safely(q.ctx, j.Run); err == nil {
			return
		}
	}
	q.dead(j, err)
}

func (q *Queue) dead(j Job, err error) {
	if q.o.OnDead != nil {
		q.o.OnDead(j.Name, err)
	}
}

func safely(ctx context.Context, f func(context.Context) error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return f(ctx)
}

func (q *Queue) Shutdown(ctx context.Context) error {
	q.mu.Lock()
	if !q.closed {
		q.closed = true
		close(q.jobs)
	}
	q.mu.Unlock()

	done := make(chan struct{})
	go func() {
		q.wg.Wait()
		close(done)
	}()
	defer q.cancel()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
