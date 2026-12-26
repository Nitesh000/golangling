// conn_pool: Checkpoint: your own connection pool (one possible solution)

package connpool

import (
	"context"
	"errors"
	"net"
	"sync"
)

var ErrClosed = errors.New("pool is closed")

type Pool struct {
	dial  func(ctx context.Context) (net.Conn, error)
	slots chan struct{} // one element per connection in use
	idle  chan net.Conn

	mu     sync.Mutex
	closed bool
}

// New returns a pool with at most max connections in use at the same time.
func New(max int, dial func(ctx context.Context) (net.Conn, error)) *Pool {
	return &Pool{dial: dial, slots: make(chan struct{}, max), idle: make(chan net.Conn, max)}
}

// Get returns a free connection, or opens a new one. If max are in use, it waits
// until one comes back or ctx is done.
func (p *Pool) Get(ctx context.Context) (net.Conn, error) {
	if p.isClosed() {
		return nil, ErrClosed
	}
	select {
	case p.slots <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if p.isClosed() {
		<-p.slots
		return nil, ErrClosed
	}
	select {
	case c := <-p.idle:
		return c, nil
	default:
	}
	c, err := p.dial(ctx)
	if err != nil {
		<-p.slots
		return nil, err
	}
	return c, nil
}

// Put gives a connection back. Call it once for each successful Get. With
// broken = true the connection is closed instead of used again.
func (p *Pool) Put(c net.Conn, broken bool) {
	p.mu.Lock()
	if broken || p.closed {
		c.Close()
	} else {
		select {
		case p.idle <- c:
		default:
			c.Close()
		}
	}
	p.mu.Unlock()
	<-p.slots
}

// Close closes all idle connections now, and the others when they come back.
func (p *Pool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
	for {
		select {
		case c := <-p.idle:
			c.Close()
		default:
			return
		}
	}
}

func (p *Pool) isClosed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.closed
}
