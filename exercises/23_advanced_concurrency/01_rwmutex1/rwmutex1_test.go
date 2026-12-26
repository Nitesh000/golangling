package rwmutex1

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTogether(t *testing.T) {
	s := New()
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { s.Update("limit", func(n int) int { return n + 1 }) })
		wg.Go(func() { s.Get("limit"); s.All()["limit"] = -1 })
	}
	wg.Wait()
	assert.Equal(t, 50, s.Get("limit"))
}

func TestReadersDontWaitForEachOther(t *testing.T) {
	s := New()
	both := make(chan struct{})
	var wg sync.WaitGroup
	meet := func(int) {
		select {
		case both <- struct{}{}:
		case <-both:
		case <-time.After(2 * time.Second):
			t.Error("two readers never were inside at the same time")
		}
	}
	wg.Go(func() { s.Read("limit", meet) })
	wg.Go(func() { s.Read("limit", meet) })
	wg.Wait()
}
