package backpressure

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { // time runs only while everybody waits
		g := NewGate(2, 3)
		var running, most, done, refused atomic.Int32
		for range 10 {
			go func() {
				err := g.Do(t.Context(), func() error {
					n := running.Add(1)
					for m := most.Load(); n > m && !most.CompareAndSwap(m, n); m = most.Load() {
					}
					time.Sleep(time.Second)
					running.Add(-1)
					return nil
				})
				if errors.Is(err, ErrBusy) {
					refused.Add(1)
				} else if err == nil {
					done.Add(1)
				}
			}()
		}
		synctest.Wait()
		assert.EqualValues(t, 5, refused.Load(), "2 run, 3 wait, and 5 must be refused at once")
		time.Sleep(3 * time.Second)
		synctest.Wait()
		assert.EqualValues(t, 5, done.Load())
		assert.EqualValues(t, 2, most.Load(), "running at the same time")
	})
}

func TestGivingUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := NewGate(1, 1)
		go g.Do(t.Context(), func() error { time.Sleep(time.Hour); return nil })
		synctest.Wait()
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		err := g.Do(ctx, func() error { t.Error("f was called for somebody who gave up"); return nil })
		assert.ErrorIs(t, err, context.DeadlineExceeded)
		time.Sleep(2 * time.Hour)
		synctest.Wait()
		broken := errors.New("broken")
		assert.ErrorIs(t, g.Do(t.Context(), func() error { return broken }), broken)
		assert.NoError(t, g.Do(t.Context(), func() error { return nil }), "after an error the place must be free again")
	})
}
