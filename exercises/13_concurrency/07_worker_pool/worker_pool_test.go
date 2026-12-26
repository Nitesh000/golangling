package workerpool

import (
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestProcess(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		jobs := make([]int, 20)
		want := make([]string, 20)
		for i := range jobs {
			jobs[i] = i
			want[i] = fmt.Sprint("job ", i)
		}
		var running, most atomic.Int32
		start := time.Now()
		got := Process(jobs, 4, func(n int) string {
			now := running.Add(1)
			for {
				m := most.Load()
				if now <= m || most.CompareAndSwap(m, now) {
					break
				}
			}
			time.Sleep(time.Second)
			running.Add(-1)
			return fmt.Sprint("job ", n)
		})
		if !slices.Equal(got, want) {
			t.Errorf("got  %q\nwant %q", got, want)
		}
		if m := most.Load(); m > 4 {
			t.Errorf("%d jobs ran at the same time, the limit is 4", m)
		}
		if d := time.Since(start); d != 5*time.Second {
			t.Errorf("20 jobs of 1s with 4 workers took %v, want 5s", d)
		}
	})
}

func TestNoJobs(t *testing.T) {
	if got := Process([]int{}, 3, func(int) int { return 1 }); len(got) != 0 {
		t.Errorf("no jobs gave %v", got)
	}
}
