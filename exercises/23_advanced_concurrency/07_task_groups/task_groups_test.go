package taskgroups

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
)

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestAllAtTheSameTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		task := func(ctx context.Context) error { return sleep(ctx, time.Second) }
		assert.NoError(t, Run(t.Context(), task, task, task))
		assert.Equal(t, time.Second, time.Since(start))
		assert.NoError(t, Run(t.Context()), "no tasks, no problem")
	})
}

func TestFirstErrorWins(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first := errors.New("first")
		var cleaned atomic.Bool
		start := time.Now()
		err := Run(t.Context(),
			func(ctx context.Context) error { sleep(ctx, time.Second); return first },
			func(ctx context.Context) error {
				err := sleep(ctx, time.Hour)
				time.Sleep(time.Second) // tidying up takes a moment
				cleaned.Store(true)
				return err
			})
		assert.ErrorIs(t, err, first)
		assert.True(t, cleaned.Load(), "Run returned while a task was still tidying up")
		assert.Equal(t, 2*time.Second, time.Since(start), "the other task should have been cancelled")
	})
}

func TestPanic(t *testing.T) {
	err := Run(t.Context(), func(context.Context) error { panic("division by carrot") })
	assert.ErrorContains(t, err, "division by carrot")
}

func TestParentCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	assert.ErrorIs(t, Run(ctx, func(context.Context) error { return nil }), context.Canceled)
}
