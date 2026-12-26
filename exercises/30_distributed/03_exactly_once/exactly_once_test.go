package exactlyonce

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRedelivery(t *testing.T) {
	charged := 0
	c := New(func(_ string, n int) error { charged += n; return nil })
	for range 3 {
		assert.NoError(t, c.Handle(Payment{"m1", "ada", 100}))
	}
	assert.NoError(t, c.Handle(Payment{"m2", "ada", 100}))
	assert.Equal(t, 200, charged, "two messages, one of them delivered three times")
}

func TestFailedAttempt(t *testing.T) {
	charged := 0
	fail := true
	c := New(func(_ string, n int) error {
		if fail {
			return errors.New("bank is closed")
		}
		charged += n
		return nil
	})
	assert.Error(t, c.Handle(Payment{"m1", "ada", 100}))
	fail = false
	assert.NoError(t, c.Handle(Payment{"m1", "ada", 100}))
	assert.Equal(t, 100, charged, "the first attempt failed, and the second one was ignored")
}

func TestCopiesAtTheSameTime(t *testing.T) {
	var mu sync.Mutex
	attempts, charged := 0, 0
	c := New(func(_ string, n int) error {
		mu.Lock()
		attempts++
		first := attempts == 1
		mu.Unlock()
		time.Sleep(10 * time.Millisecond)
		if first {
			return errors.New("timeout")
		}
		mu.Lock()
		charged += n
		mu.Unlock()
		return nil
	})
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() { c.Handle(Payment{"m1", "ada", 100}) })
	}
	wg.Wait()
	assert.Equal(t, 100, charged, "5 copies at the same time, and the first attempt fails")
}

func TestPricesOutOfOrder(t *testing.T) {
	c := New(nil)
	c.SetPrice(Price{"carrot", 12, 2})
	c.SetPrice(Price{"carrot", 10, 1})
	c.SetPrice(Price{"lamp", 900, 1})
	assert.Equal(t, 12, c.Price("carrot"), "version 1 arrived late and replaced version 2")
	assert.Equal(t, 900, c.Price("lamp"))
	c.SetPrice(Price{"carrot", 15, 3})
	assert.Equal(t, 15, c.Price("carrot"))
}
