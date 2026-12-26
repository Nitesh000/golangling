// goroutine_leak: Bug hunt: goroutines that never go home (one possible solution)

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
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ch := make(chan result, len(servers)) // nobody has to wait for a reader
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
				select {
				case ch <- i:
				case <-ctx.Done():
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch
}
