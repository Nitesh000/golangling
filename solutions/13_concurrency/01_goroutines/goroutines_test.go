package goroutines

import (
	"slices"
	"testing"
	"time"
)

func TestParallelMap(t *testing.T) {
	start := time.Now()
	got := ParallelMap([]int{1, 2, 3, 4, 5}, func(n int) int {
		time.Sleep(time.Duration(6-n) * 40 * time.Millisecond)
		return n * n
	})
	if want := []int{1, 4, 9, 16, 25}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if d := time.Since(start); d > 450*time.Millisecond {
		t.Errorf("took %v. At the same time it would take about 0.2s", d.Round(10*time.Millisecond))
	}
}
