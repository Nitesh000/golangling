// pipelines: An assembly line
//
// A pipeline is an assembly line. Each stage takes things from a channel, does one
// job, and passes them on. All stages work at the same time, and slow ones slow
// down the ones before them, so nothing piles up.
//
//	urls := Source(ctx, list...)
//	pages := Merge(ctx, Map(ctx, urls, fetch), Map(ctx, urls, fetch)) // two workers
//
// YOUR TASK: write the stages. After ctx is done, every goroutine must end and
// every channel must be closed.
//
// Check it:  go run . check pipelines
// Stuck?     go run . hint pipelines

package pipelines

import (
	"context"
)

// Source sends the values and closes the channel.
func Source[T any](ctx context.Context, values ...T) <-chan T {
	// TODO
	return nil
}

// Map sends f(v) for each v from in.
func Map[A, B any](ctx context.Context, in <-chan A, f func(A) B) <-chan B {
	// TODO
	return nil
}

// Merge sends everything from all inputs, in any order. It closes the channel
// when all inputs are closed.
func Merge[T any](ctx context.Context, ins ...<-chan T) <-chan T {
	// TODO
	return nil
}
