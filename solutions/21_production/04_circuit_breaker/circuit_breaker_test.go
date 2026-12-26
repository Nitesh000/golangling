package breaker

import (
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
)

var errDown = errors.New("down")

func fail() error { return errDown }
func ok() error   { return nil }

func TestStates(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New(3, 10*time.Second)
		b.Do(fail)
		b.Do(fail)
		assert.NoError(t, b.Do(ok), "a success resets the count")
		for range 3 {
			assert.ErrorIs(t, b.Do(fail), errDown)
		}
		called := false
		assert.ErrorIs(t, b.Do(func() error { called = true; return nil }), ErrOpen, "after 3 failures in a row")
		assert.False(t, called, "f was called although the breaker is open")

		time.Sleep(10 * time.Second)
		assert.ErrorIs(t, b.Do(fail), errDown, "after the cooldown one call may try")
		assert.ErrorIs(t, b.Do(ok), ErrOpen, "the try failed, so it opens again")

		time.Sleep(10 * time.Second)
		assert.NoError(t, b.Do(ok))
		b.Do(fail)
		assert.NoError(t, b.Do(ok), "after a good try the breaker is closed and starts counting from zero")
	})
}

func TestOnlyOneProbe(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New(1, time.Second)
		b.Do(fail)
		time.Sleep(time.Second)
		done := make(chan error)
		go func() { done <- b.Do(func() error { time.Sleep(5 * time.Second); return nil }) }()
		synctest.Wait()
		assert.ErrorIs(t, b.Do(ok), ErrOpen, "while the try is running, others must wait")
		assert.NoError(t, <-done)
		assert.NoError(t, b.Do(ok))
	})
}

func TestCallsRunAtTheSameTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := New(3, time.Second)
		start := time.Now()
		var wg sync.WaitGroup
		for range 5 {
			wg.Go(func() { b.Do(func() error { time.Sleep(time.Second); return nil }) })
		}
		wg.Wait()
		assert.Equal(t, time.Second, time.Since(start), "the calls wait for each other")
	})
}
