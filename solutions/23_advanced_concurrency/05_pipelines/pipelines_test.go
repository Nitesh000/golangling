package pipelines

import (
	"context"
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func collect[T any](t *testing.T, ch <-chan T) (out []T) {
	t.Helper()
	require.NotNil(t, ch)
	timeout := time.After(3 * time.Second)
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				return out
			}
			out = append(out, v)
		case <-timeout:
			t.Fatal("the channel was never closed")
		}
	}
}

func TestStages(t *testing.T) {
	got := collect(t, Map(t.Context(), Source(t.Context(), 1, 2, 3), func(n int) string { return fmt.Sprint(n * n) }))
	assert.Equal(t, []string{"1", "4", "9"}, got)
}

func TestTwoWorkersAreFaster(t *testing.T) {
	ctx := t.Context()
	src := Source(ctx, 1, 2, 3, 4)
	require.NotNil(t, src)
	slow := func(n int) int { time.Sleep(50 * time.Millisecond); return n * 10 }
	start := time.Now()
	got := collect(t, Merge(ctx, Map(ctx, src, slow), Map(ctx, src, slow), Map(ctx, src, slow), Map(ctx, src, slow)))
	slices.Sort(got)
	assert.Equal(t, []int{10, 20, 30, 40}, got)
	assert.Less(t, time.Since(start), 180*time.Millisecond, "the workers don't work at the same time")
}

func TestCancel(t *testing.T) {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(t.Context())
	src := Source(ctx, make([]int, 1000)...)
	require.NotNil(t, src)
	id := func(n int) int { return n }
	out := Merge(ctx, Map(ctx, src, id), Map(ctx, src, id))
	<-out
	cancel()
	assert.Eventually(t, func() bool { return runtime.NumGoroutine() <= before+1 }, 2*time.Second, 10*time.Millisecond,
		"some stages are still running after the cancellation")
}
