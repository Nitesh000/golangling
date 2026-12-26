package context1

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestSleep(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if err := Sleep(t.Context(), time.Second); err != nil {
			t.Errorf("undisturbed sleep returned %v", err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		time.AfterFunc(2*time.Second, cancel)
		start := time.Now()
		err := Sleep(ctx, time.Hour)
		if !errors.Is(err, context.Canceled) || time.Since(start) != 2*time.Second {
			t.Errorf("returned %v after %v, want context.Canceled after 2s", err, time.Since(start))
		}
	})
}

func TestTicker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		ch := Ticker(ctx, time.Second)
		for want := 1; want <= 3; want++ {
			if got := <-ch; got != want {
				t.Fatalf("got %d, want %d", got, want)
			}
		}
		time.Sleep(10 * time.Second) // the ticker now waits for a receiver
		cancel()
		synctest.Wait()
		// If the goroutine leaked, the test reports a deadlock here.
	})
}

func TestWithBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		err := WithBudget(t.Context(), time.Second, func(ctx context.Context) error {
			if _, ok := ctx.Deadline(); !ok {
				t.Fatal("f got a context without a deadline")
			}
			return Sleep(ctx, time.Minute)
		})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("err = %v, want context.DeadlineExceeded", err)
		}
	})
}
