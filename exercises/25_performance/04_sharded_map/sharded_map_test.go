package shardedmap

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCorrect(t *testing.T) {
	m := New[int, int]()
	var wg sync.WaitGroup
	for g := range 20 {
		wg.Go(func() {
			for i := range 200 {
				m.Update(i, func(n int) int { return n + 1 })
				m.Get(g + i)
			}
		})
	}
	wg.Wait()
	assert.Equal(t, 200, m.Len())
	for i := range 200 {
		v, ok := m.Get(i)
		if !ok || v != 20 {
			t.Fatalf("key %d = %d, %t, want 20, true: updates got lost", i, v, ok)
		}
	}
	_, ok := m.Get(-1)
	assert.False(t, ok)
}

func TestDifferentKeysDontWait(t *testing.T) {
	m := New[int, int]()
	var running, most atomic.Int32
	var wg sync.WaitGroup
	for i := range 64 {
		wg.Go(func() {
			m.Update(i, func(int) int {
				n := running.Add(1)
				for old := most.Load(); n > old && !most.CompareAndSwap(old, n); old = most.Load() {
				}
				time.Sleep(5 * time.Millisecond)
				running.Add(-1)
				return 1
			})
		})
	}
	wg.Wait()
	if n := most.Load(); n < 4 {
		t.Errorf("at most %d updates of different keys ran at the same time, want several", n)
	}
}
