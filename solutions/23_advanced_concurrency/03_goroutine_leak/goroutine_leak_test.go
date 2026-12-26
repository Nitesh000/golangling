package goroutineleak

import (
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// noLeaks runs f and then waits until all goroutines it started are gone.
func noLeaks(t *testing.T, f func()) {
	t.Helper()
	before := runtime.NumGoroutine()
	f()
	for range 100 {
		if runtime.NumGoroutine() <= before {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Errorf("%d goroutines are still there a second later", runtime.NumGoroutine()-before)
}

func TestFastest(t *testing.T) {
	quick := func(context.Context) (string, error) { return "quick", nil }
	slow := func(ctx context.Context) (string, error) {
		select {
		case <-time.After(time.Minute):
			return "slow", nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	noLeaks(t, func() {
		for range 5 {
			got, err := Fastest(t.Context(), []Server{slow, quick, slow})
			require.NoError(t, err)
			assert.Equal(t, "quick", got)
		}
	})
}

func TestTicks(t *testing.T) {
	noLeaks(t, func() {
		ctx, cancel := context.WithCancel(t.Context())
		ch := Ticks(ctx, time.Millisecond)
		assert.Equal(t, 1, <-ch)
		assert.Equal(t, 2, <-ch)
		time.Sleep(20 * time.Millisecond) // the next tick waits for a reader
		cancel()                          // but we have lost interest
	})
}
