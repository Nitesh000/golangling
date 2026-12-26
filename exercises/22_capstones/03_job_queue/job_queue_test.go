package jobqueue

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sleeper(d time.Duration, n *atomic.Int32) Job {
	return Job{"sleep", func(context.Context) error { time.Sleep(d); n.Add(1); return nil }}
}

func TestRunsInParallelAndDrains(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := New(Options{Workers: 3, Size: 10, MaxAttempts: 1})
		var n atomic.Int32
		start := time.Now()
		for range 9 {
			require.NoError(t, q.Enqueue(sleeper(time.Second, &n)))
		}
		require.NoError(t, q.Shutdown(t.Context()))
		assert.EqualValues(t, 9, n.Load(), "jobs finished before Shutdown returned")
		assert.Equal(t, 3*time.Second, time.Since(start), "9 jobs of 1s with 3 workers")
		assert.ErrorIs(t, q.Enqueue(sleeper(0, &n)), ErrClosed)
		assert.NoError(t, q.Shutdown(t.Context()), "a second Shutdown")
	})
}

func TestFull(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := New(Options{Workers: 1, Size: 2, MaxAttempts: 1})
		var n atomic.Int32
		require.NoError(t, q.Enqueue(sleeper(time.Second, &n)))
		synctest.Wait() // the worker has picked up the first job
		require.NoError(t, q.Enqueue(sleeper(time.Second, &n)))
		require.NoError(t, q.Enqueue(sleeper(time.Second, &n)))
		assert.ErrorIs(t, q.Enqueue(sleeper(time.Second, &n)), ErrFull)
		require.NoError(t, q.Shutdown(t.Context()))
		assert.EqualValues(t, 3, n.Load())
	})
}

func TestRetries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		boom := errors.New("boom")
		dead := map[string]error{}
		q := New(Options{Workers: 1, Size: 10, MaxAttempts: 3, Backoff: time.Second, OnDead: func(name string, err error) { dead[name] = err }})
		start := time.Now()
		tries := 0
		q.Enqueue(Job{"flaky", func(context.Context) error {
			if tries++; tries < 3 {
				return boom
			}
			return nil
		}})
		q.Enqueue(Job{"hopeless", func(context.Context) error { return boom }})
		q.Enqueue(Job{"bomb", func(context.Context) error { panic("kaboom") }})
		require.NoError(t, q.Shutdown(t.Context()))
		assert.Equal(t, 3, tries)
		assert.Equal(t, 6*time.Second, time.Since(start), "2 pauses of 1s for each of the 3 jobs")
		assert.Len(t, dead, 2)
		assert.ErrorIs(t, dead["hopeless"], boom)
		assert.ErrorContains(t, dead["bomb"], "kaboom")
	})
}

func TestShutdownDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		q := New(Options{Workers: 1, Size: 1, MaxAttempts: 1})
		var cancelled atomic.Bool
		q.Enqueue(Job{"stubborn", func(ctx context.Context) error {
			select {
			case <-ctx.Done():
				cancelled.Store(true)
			case <-time.After(time.Hour):
			}
			return nil
		}})
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		start := time.Now()
		assert.ErrorIs(t, q.Shutdown(ctx), context.DeadlineExceeded)
		assert.Equal(t, 5*time.Second, time.Since(start))
		synctest.Wait()
		assert.True(t, cancelled.Load(), "the running job's context should have been cancelled")
		time.Sleep(2 * time.Hour)
	})
}
