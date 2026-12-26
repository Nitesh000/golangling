// circuit_breaker: Stop hitting a dead server
//
// If a service is down, waiting for every single timeout makes yours slow as
// well, and the failure spreads. A circuit breaker works like the fuse in your
// home: after too many failures it cuts the connection for a while.
//
// YOUR TASK: write Do.
//
//	closed     f runs. After `limit` failures in a row the breaker opens.
//	           A success sets the count back to zero.
//	open       Do returns ErrOpen without calling f, for the duration cooldown.
//	half-open  after the cooldown one call may try. If it succeeds the breaker
//	           closes, if it fails it opens again. While the try is running,
//	           all other calls get ErrOpen.
//
// If f panics, it doesn't have to be handled.
//
// Check it:  go run . check circuit_breaker
// Stuck?     go run . hint circuit_breaker

package breaker

import (
	"errors"
	"sync"
	"time"
)

var ErrOpen = errors.New("circuit breaker is open")

type Breaker struct {
	limit    int
	cooldown time.Duration

	mu sync.Mutex
	// TODO
}

func New(limit int, cooldown time.Duration) *Breaker {
	return &Breaker{limit: limit, cooldown: cooldown}
}

func (b *Breaker) Do(f func() error) error {
	// TODO
	return f()
}
