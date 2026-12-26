// make_channel: Channels without channels (one possible solution)

package makechannel

import "sync"

type Chan[T any] struct {
	mu       sync.Mutex
	notEmpty *sync.Cond
	notFull  *sync.Cond
	buf      []T
	cap      int
	closed   bool
}

// Make returns a channel with room for capacity values, at least 1.
func Make[T any](capacity int) *Chan[T] {
	c := &Chan[T]{cap: max(1, capacity)}
	c.notEmpty = sync.NewCond(&c.mu)
	c.notFull = sync.NewCond(&c.mu)
	return c
}

// Send waits while the channel is full. On a closed channel it panics.
func (c *Chan[T]) Send(v T) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for len(c.buf) == c.cap && !c.closed {
		c.notFull.Wait()
	}
	if c.closed {
		panic("send on closed channel")
	}
	c.buf = append(c.buf, v)
	c.notEmpty.Signal()
}

// Recv waits for a value. When the channel is closed and empty, it returns the
// zero value and false.
func (c *Chan[T]) Recv() (v T, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for len(c.buf) == 0 && !c.closed {
		c.notEmpty.Wait()
	}
	if len(c.buf) == 0 {
		return v, false
	}
	v = c.buf[0]
	var zero T
	c.buf[0] = zero // don't keep the value alive
	c.buf = c.buf[1:]
	c.notFull.Signal()
	return v, true
}

// Close ends the channel. Closing it twice panics.
func (c *Chan[T]) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		panic("close of closed channel")
	}
	c.closed = true
	c.notEmpty.Broadcast()
	c.notFull.Broadcast()
}
