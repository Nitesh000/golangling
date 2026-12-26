package makechannel

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func within(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatalf("%s: waiting for ever", what)
	}
}

func TestOrderAndClose(t *testing.T) {
	c := Make[string](3)
	within(t, "3 values fit in", func() { c.Send("a"); c.Send("b"); c.Send("c") })
	c.Close()
	within(t, "reading the rest", func() {
		for _, want := range []string{"a", "b", "c"} {
			v, ok := c.Recv()
			assert.Equal(t, want, v)
			assert.True(t, ok, "what was sent before Close must arrive")
		}
		_, ok := c.Recv()
		assert.False(t, ok)
	})
	assert.Panics(t, func() { c.Send("d") })
	assert.Panics(t, func() { c.Close() })
}

func TestFullChannelBlocks(t *testing.T) {
	c := Make[int](1)
	c.Send(1)
	var sent atomic.Bool
	go func() { c.Send(2); sent.Store(true) }()
	time.Sleep(30 * time.Millisecond)
	assert.False(t, sent.Load(), "Send must wait while the channel is full")
	within(t, "two values", func() {
		a, _ := c.Recv()
		b, _ := c.Recv()
		assert.Equal(t, []int{1, 2}, []int{a, b})
	})
}

func TestCloseWakesEverybody(t *testing.T) {
	c := Make[int](1)
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() { c.Recv() })
	}
	time.Sleep(20 * time.Millisecond)
	c.Close()
	within(t, "5 receivers after Close", wg.Wait)
}

func TestCrowd(t *testing.T) {
	c := Make[int](4)
	var sum atomic.Int64
	var senders, receivers sync.WaitGroup
	for range 4 {
		receivers.Go(func() {
			for v, ok := c.Recv(); ok; v, ok = c.Recv() {
				sum.Add(int64(v))
			}
		})
		senders.Go(func() {
			for i := range 500 {
				c.Send(i)
			}
		})
	}
	within(t, "2000 values", func() { senders.Wait(); c.Close(); receivers.Wait() })
	assert.EqualValues(t, 4*499*500/2, sum.Load())
}
