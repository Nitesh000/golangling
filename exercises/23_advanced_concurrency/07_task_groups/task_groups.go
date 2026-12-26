// task_groups: No child left behind
//
// `go f()` is like throwing a ball over your shoulder. Structured concurrency
// says: a function that starts goroutines waits for them, and passes on their
// errors and panics. When it returns, nothing is running any more, so you can
// think about it like about any other function.
//
// YOUR TASK: write Run.
//
// Check it:  go run . check task_groups
// Stuck?     go run . hint task_groups

package taskgroups

import (
	"context"
)

// Run starts all tasks at the same time and waits for ALL of them. When one
// fails, the context of the others is cancelled, and Run returns the first
// error. A task that panics counts as failed, with an error that contains the
// value of the panic. If nothing has failed, but ctx was cancelled, Run returns
// ctx.Err().
func Run(ctx context.Context, tasks ...func(ctx context.Context) error) error {
	// TODO
	return nil
}
