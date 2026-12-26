package errgroups

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestFetchAll(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var running, tooMany atomic.Int32
		start := time.Now()
		got, err := FetchAll(t.Context(), []string{"a", "b", "c", "d"}, 2, func(_ context.Context, u string) (string, error) {
			if running.Add(1) > 2 {
				tooMany.Add(1)
			}
			defer running.Add(-1)
			time.Sleep(time.Second)
			return "<" + u + ">", nil
		})
		if want := []string{"<a>", "<b>", "<c>", "<d>"}; err != nil || !slices.Equal(got, want) {
			t.Errorf("got %v, %v, want %v", got, err, want)
		}
		if tooMany.Load() > 0 {
			t.Error("more than 2 requests ran at the same time")
		}
		if d := time.Since(start); d != 2*time.Second {
			t.Errorf("took %v, want 2s", d)
		}
	})
}

func TestFirstErrorCancels(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		boom := errors.New("boom")
		start := time.Now()
		got, err := FetchAll(t.Context(), []string{"slow", "bad"}, 5, func(ctx context.Context, u string) (string, error) {
			if u == "bad" {
				time.Sleep(time.Second)
				return "", boom
			}
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(time.Hour):
				return u, nil
			}
		})
		if !errors.Is(err, boom) || got != nil {
			t.Errorf("got %v, %v, want nil, boom", got, err)
		}
		if d := time.Since(start); d != time.Second {
			t.Errorf("returned after %v, want 1s: the slow request should be cancelled", d)
		}
	})
}
