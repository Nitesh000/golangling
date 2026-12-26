// backpressure: Say no before it's too late (one possible solution)

package backpressure

import (
	"context"
	"errors"
)

var ErrBusy = errors.New("too busy, try again later") // HTTP 429 or 503

type Gate struct {
	queue chan struct{} // everybody inside, waiting or running
	slots chan struct{} // everybody running
}

// NewGate returns a gate that runs at most running functions at the same time,
// while at most waiting others wait.
func NewGate(running, waiting int) *Gate {
	return &Gate{queue: make(chan struct{}, running+waiting), slots: make(chan struct{}, running)}
}

// Do runs f as soon as there is a free place, and returns its error. If the
// queue is full, it returns ErrBusy at once. If ctx is done while Do is waiting,
// it returns ctx.Err() without calling f.
func (g *Gate) Do(ctx context.Context, f func() error) error {
	select {
	case g.queue <- struct{}{}:
		defer func() { <-g.queue }()
	default:
		return ErrBusy
	}
	select {
	case g.slots <- struct{}{}:
		defer func() { <-g.slots }()
	case <-ctx.Done():
		return ctx.Err()
	}
	return f()
}
