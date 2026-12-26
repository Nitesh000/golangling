// retry_backoff: Try again, but politely
//
// Networks have hiccups, so good clients try again. Bad clients try again
// immediately and forever, and knock over the server that was just recovering.
//
// YOUR TASK: write Retry. It calls f up to attempts times until it returns nil.
//
//   - the pauses are base, 2*base, 4*base, ..., at most max
//   - jitter: each pause is chosen at random from 50% to 100% of that
//   - an error marked with Permanent ends it at once
//   - when ctx ends during a pause, it returns an error that wraps both
//     ctx.Err() and the last error of f
//
// Check it:  go run . check retry_backoff
// Stuck?     go run . hint retry_backoff

package retry

import (
	"context"
	"time"
)

// Permanent marks an error that trying again won't fix. errors.Is still has to
// find err inside.
func Permanent(err error) error {
	// TODO
	return err
}

func Retry(ctx context.Context, attempts int, base, max time.Duration, f func() error) error {
	// TODO
	return f()
}
