package lockfree

import (
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOrder(t *testing.T) {
	var s Stack[string]
	_, ok := s.Pop()
	assert.False(t, ok)
	s.Push("a")
	s.Push("b")
	v, _ := s.Pop()
	assert.Equal(t, "b", v)
	v, ok = s.Pop()
	assert.Equal(t, "a", v)
	assert.True(t, ok)
	_, ok = s.Pop()
	assert.False(t, ok)
}

func TestTogether(t *testing.T) {
	const workers, each = 8, 1000
	var s Stack[int]
	var wg sync.WaitGroup
	seen := make([]atomic.Int32, workers*each)
	for w := range workers {
		wg.Go(func() {
			for i := range each {
				s.Push(w*each + i)
				if v, ok := s.Pop(); ok {
					seen[v].Add(1)
				}
			}
		})
	}
	wg.Wait()
	for v, ok := s.Pop(); ok; v, ok = s.Pop() {
		seen[v].Add(1)
	}
	wrong := 0
	for i := range seen {
		if seen[i].Load() != 1 {
			wrong++
		}
	}
	assert.Zero(t, wrong, "values that were lost or came out twice")
}

func TestMax(t *testing.T) {
	for range 50 {
		var m atomic.Int64
		var wg sync.WaitGroup
		for v := range 50 {
			wg.Go(func() { Max(&m, int64(v)) })
		}
		wg.Wait()
		assert.EqualValues(t, 49, m.Load())
	}
}

func TestNoLocks(t *testing.T) {
	src, err := os.ReadFile("lock_free.go")
	if err != nil {
		t.Skip(err)
	}
	for _, line := range strings.Split(string(src), "\n") {
		if code, _, _ := strings.Cut(line, "//"); strings.Contains(code, "Mutex") {
			t.Errorf("no locks allowed: %s", line)
		}
	}
}
