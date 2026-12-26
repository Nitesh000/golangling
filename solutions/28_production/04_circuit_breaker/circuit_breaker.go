// circuit_breaker: Stop hitting a dead server (one possible solution)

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

	mu       sync.Mutex
	failures int       // in a row
	openedAt time.Time // when failures reached the limit
	probing  bool      // the half-open try is running
}

func New(limit int, cooldown time.Duration) *Breaker {
	return &Breaker{limit: limit, cooldown: cooldown}
}

func (b *Breaker) Do(f func() error) error {
	if !b.enter() {
		return ErrOpen
	}
	err := f() // without the lock: calls may run at the same time
	b.record(err)
	return err
}

// enter decides whether a call may go through.
func (b *Breaker) enter() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.failures < b.limit {
		return true
	}
	if b.probing || time.Since(b.openedAt) < b.cooldown {
		return false
	}
	b.probing = true
	return true
}

func (b *Breaker) record(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.probing = false
	if err == nil {
		b.failures = 0
		return
	}
	b.failures++
	if b.failures >= b.limit {
		b.openedAt = time.Now()
	}
}
