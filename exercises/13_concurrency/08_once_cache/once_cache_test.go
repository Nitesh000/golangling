package oncecache

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLoadsOnce(t *testing.T) {
	var loads atomic.Int32
	c := New(func(key string) string {
		loads.Add(1)
		time.Sleep(20 * time.Millisecond)
		return key + "!"
	})
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if got := c.Get("a"); got != "a!" {
				t.Errorf("Get(a) = %q, want %q", got, "a!")
			}
		})
	}
	wg.Wait()
	if n := loads.Load(); n != 1 {
		t.Errorf("loaded %d times, want once", n)
	}
}

func TestKeysAreIndependent(t *testing.T) {
	// Every load waits until all three have started. If keys wait for each
	// other, that never happens.
	var started sync.WaitGroup
	started.Add(3)
	c := New(func(key string) string {
		started.Done()
		started.Wait()
		return key
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		var wg sync.WaitGroup
		for _, k := range []string{"a", "b", "c"} {
			wg.Go(func() { c.Get(k) })
		}
		wg.Wait()
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Error("loading one key keeps the others waiting")
	}
}
