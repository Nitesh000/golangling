// context1: Knowing when to stop
//
// When a user closes the browser tab, the server should stop working for them.
// A context.Context carries that message through all your functions. By
// convention it is the first parameter and is called ctx.
//
// YOUR TASK: write the three functions.
//
// Check it:  go run . check context1
// Stuck?     go run . hint context1

package context1

import (
	"context"
	"time"
)

// Sleep waits for d. If ctx ends earlier it returns ctx.Err() at once.
func Sleep(ctx context.Context, d time.Duration) error {
	// TODO
	time.Sleep(d)
	return nil
}

// Ticker sends 1, 2, 3, ... with a pause of d before each number, until ctx
// ends. Then it closes the channel. Its goroutine must never leak, not even
// when nobody receives.
func Ticker(ctx context.Context, d time.Duration) <-chan int {
	// TODO
	ch := make(chan int)
	close(ch)
	return ch
}

// WithBudget runs f with a context that ends after d.
func WithBudget(ctx context.Context, d time.Duration, f func(context.Context) error) error {
	// TODO
	return f(ctx)
}
