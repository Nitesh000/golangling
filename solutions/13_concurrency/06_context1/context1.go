// context1: Knowing when to stop (one possible solution)

package context1

import (
	"context"
	"time"
)

// Sleep waits for d. If ctx ends earlier it returns ctx.Err() at once.
func Sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Ticker sends 1, 2, 3, ... with a pause of d before each number, until ctx
// ends. Then it closes the channel. Its goroutine must never leak, not even
// when nobody receives.
func Ticker(ctx context.Context, d time.Duration) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 1; ; i++ {
			if Sleep(ctx, d) != nil {
				return
			}
			select {
			case ch <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch
}

// WithBudget runs f with a context that ends after d.
func WithBudget(ctx context.Context, d time.Duration, f func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, d)
	defer cancel() // frees the timer when f is done early
	return f(ctx)
}
