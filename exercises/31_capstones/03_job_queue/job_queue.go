// job_queue: Background job queue
//
// Capstone 3: sending mails or resizing pictures shouldn't keep users waiting.
// Put the work in a queue and let workers do it in the background, like the
// packages asynq and river do.
//
// YOUR TASK: build the queue.
//
//	Enqueue   returns ErrFull when Size jobs are waiting, ErrClosed after
//	          Shutdown has begun. It never blocks.
//	workers   Workers jobs run at the same time. A failing or panicking job is
//	          tried up to MaxAttempts times, with a pause of Backoff in between.
//	          After that OnDead gets the job's name and its last error.
//	Shutdown  accepts no more jobs, finishes the waiting ones, and returns nil.
//	          If ctx ends first, it cancels the context of the running jobs and
//	          returns ctx.Err(). Calling it twice is fine.
//
// Check it:  go run . check job_queue
// Stuck?     go run . hint job_queue

package jobqueue

import (
	"context"
	"errors"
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
	// TODO
}

func New(o Options) *Queue {
	// TODO
	return &Queue{}
}

func (q *Queue) Enqueue(j Job) error {
	// TODO
	return nil
}

func (q *Queue) Shutdown(ctx context.Context) error {
	// TODO
	return nil
}
