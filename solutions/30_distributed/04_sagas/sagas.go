// sagas: Undo across services (one possible solution)

package sagas

import (
	"context"
	"errors"
	"fmt"
	"slices"
)

type Step struct {
	Name string
	Do   func(ctx context.Context) error
	Undo func(ctx context.Context) error // may be nil if there is nothing to undo
}

const undoAttempts = 3

// Run executes the steps in order. If one fails, or ctx is done before it starts,
// the completed steps are undone in reverse order, even if ctx is cancelled. Each
// Undo has up to 3 attempts. The error contains the name of the failed step, its
// error, and the names and errors of steps that couldn't be undone.
func Run(ctx context.Context, steps []Step) error {
	for i, s := range steps {
		err := ctx.Err()
		if err == nil {
			err = s.Do(ctx)
		}
		if err != nil {
			return errors.Join(fmt.Errorf("%s: %w", s.Name, err), undo(context.WithoutCancel(ctx), steps[:i]))
		}
	}
	return nil
}

func undo(ctx context.Context, done []Step) error {
	var errs []error
	for _, s := range slices.Backward(done) {
		if s.Undo == nil {
			continue
		}
		var err error
		for range undoAttempts {
			if err = s.Undo(ctx); err == nil {
				break
			}
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("undo %s: %w", s.Name, err))
		}
	}
	return errors.Join(errs...)
}
