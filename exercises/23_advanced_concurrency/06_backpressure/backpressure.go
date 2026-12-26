// backpressure: Say no before it's too late
//
// When more work arrives than you can handle, something has to give. An endless
// queue is the worst choice: everybody waits, the callers give up, and you do
// work that nobody wants any more. It is better to say no at once. The caller can
// then slow down (backpressure), or try another server.
//
// YOUR TASK: write a gate with a limited number of workers and a limited queue.
//
// Check it:  go run . check backpressure
// Stuck?     go run . hint backpressure

package backpressure

import (
	"context"
	"errors"
)

var ErrBusy = errors.New("too busy, try again later") // HTTP 429 or 503

type Gate struct {
	// TODO
}

// NewGate returns a gate that runs at most running functions at the same time,
// while at most waiting others wait.
func NewGate(running, waiting int) *Gate {
	// TODO
	return &Gate{}
}

// Do runs f as soon as there is a free place, and returns its error. If the
// queue is full, it returns ErrBusy at once. If ctx is done while Do is waiting,
// it returns ctx.Err() without calling f.
func (g *Gate) Do(ctx context.Context, f func() error) error {
	// TODO
	return f()
}
