package retry

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
)

var errFlaky = errors.New("flaky")

func TestBackoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var pauses []time.Duration
		last := time.Now()
		err := Retry(t.Context(), 6, time.Second, 5*time.Second, func() error {
			pauses = append(pauses, time.Since(last))
			last = time.Now()
			return errFlaky
		})
		assert.ErrorIs(t, err, errFlaky)
		if !assert.Len(t, pauses, 6, "number of attempts") {
			return
		}
		assert.Zero(t, pauses[0], "the first attempt starts right away")
		for i, full := range []time.Duration{1, 2, 4, 5, 5} {
			full *= time.Second
			assert.GreaterOrEqual(t, pauses[i+1], full/2, "pause number %d", i+1)
			assert.LessOrEqual(t, pauses[i+1], full, "pause number %d", i+1)
		}
	})
}

func TestJitter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		seen := map[time.Duration]bool{}
		for range 20 {
			start := time.Now()
			Retry(t.Context(), 2, time.Second, time.Second, func() error { return errFlaky })
			seen[time.Since(start)] = true
		}
		assert.Greater(t, len(seen), 5, "the pauses are hardly random")
	})
}

func TestStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		assert.NoError(t, Retry(t.Context(), 5, time.Second, time.Second, func() error {
			if calls++; calls < 3 {
				return errFlaky
			}
			return nil
		}))
		assert.Equal(t, 3, calls, "calls until success")

		calls = 0
		err := Retry(t.Context(), 5, time.Second, time.Second, func() error { calls++; return Permanent(errFlaky) })
		assert.ErrorIs(t, err, errFlaky)
		assert.Equal(t, 1, calls, "permanent errors must not be tried again")

		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		start := time.Now()
		err = Retry(ctx, 5, time.Hour, time.Hour, func() error { return errFlaky })
		assert.ErrorIs(t, err, context.DeadlineExceeded)
		assert.ErrorIs(t, err, errFlaky, "the last real error got lost")
		assert.Equal(t, 10*time.Second, time.Since(start))
	})
}
