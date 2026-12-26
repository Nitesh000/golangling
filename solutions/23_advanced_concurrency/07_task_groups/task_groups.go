// task_groups: No child left behind (one possible solution)

package taskgroups

import (
	"context"
	"fmt"
	"sync"
)

// Run starts all tasks at the same time and waits for ALL of them. When one
// fails, the context of the others is cancelled, and Run returns the first
// error. A task that panics counts as failed, with an error that contains the
// value of the panic. If nothing has failed, but ctx was cancelled, Run returns
// ctx.Err().
func Run(ctx context.Context, tasks ...func(ctx context.Context) error) error {
	group, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var wg sync.WaitGroup
	for _, task := range tasks {
		wg.Go(func() {
			if err := safely(group, task); err != nil {
				cancel(err) // only the first call counts
			}
		})
	}
	wg.Wait()
	if group.Err() != nil {
		return context.Cause(group)
	}
	return nil
}

func safely(ctx context.Context, task func(context.Context) error) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("task panicked: %v", p)
		}
	}()
	return task(ctx)
}
