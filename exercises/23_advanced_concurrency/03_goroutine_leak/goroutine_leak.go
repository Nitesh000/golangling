// goroutine_leak: Bug hunt: goroutines that never go home
//
// A goroutine ends when its function returns, and only then. Nobody can stop it
// from outside, and the garbage collector doesn't touch it. One that waits for
// ever is a leak. This service leaks a few with each request, and its memory
// grows until it is killed, every night.
//
// Before you write `go`, always know how that goroutine will end. In a running
// program /debug/pprof/goroutine shows where they all are.
//
// YOUR TASK: plug the two leaks.
//
// Check it:  go run . check goroutine_leak
// Stuck?     go run . hint goroutine_leak

package goroutineleak

import (
	"context"
	"time"
)

type Server func(ctx context.Context) (string, error)

type result struct {
	text string
	err  error
}

// Fastest asks all servers at the same time and returns the first result. The
// others should stop working then.
func Fastest(ctx context.Context, servers []Server) (string, error) {
	ch := make(chan result)
	for _, s := range servers {
		go func() {
			text, err := s(ctx)
			ch <- result{text, err}
		}()
	}
	select {
	case r := <-ch:
		return r.text, r.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// Ticks sends 1, 2, 3 and so on until ctx is done. Then it closes the channel.
func Ticks(ctx context.Context, every time.Duration) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 1; ; i++ {
			select {
			case <-time.After(every):
				ch <- i
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch
}
