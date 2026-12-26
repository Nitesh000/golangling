package connpool

import (
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type conn struct {
	net.Conn
	closed atomic.Bool
}

func (c *conn) Close() error { c.closed.Store(true); return nil }

type dialer struct{ dials atomic.Int32 }

func (d *dialer) dial(context.Context) (net.Conn, error) {
	d.dials.Add(1)
	return &conn{}, nil
}

func TestReuse(t *testing.T) {
	var d dialer
	p := New(2, d.dial)
	a, err := p.Get(t.Context())
	require.NoError(t, err)
	require.NotNil(t, a)
	p.Put(a, false)
	b, err := p.Get(t.Context())
	require.NoError(t, err)
	assert.Same(t, a, b, "the free connection should be used again")
	p.Put(b, true)
	assert.True(t, b.(*conn).closed.Load(), "a broken connection must be closed")
	c, err := p.Get(t.Context())
	require.NoError(t, err)
	assert.NotSame(t, b, c, "a broken connection was handed out again")
	assert.EqualValues(t, 2, d.dials.Load())
}

func TestLimit(t *testing.T) {
	var d dialer
	p := New(1, d.dial)
	a, err := p.Get(t.Context())
	require.NoError(t, err)
	require.NotNil(t, a)

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
	defer cancel()
	_, err = p.Get(ctx)
	assert.ErrorIs(t, err, context.DeadlineExceeded)

	time.AfterFunc(30*time.Millisecond, func() { p.Put(a, false) })
	ctx, cancel = context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	b, err := p.Get(ctx)
	require.NoError(t, err, "Get should wait until the connection comes back")
	assert.Same(t, a, b)
}

func TestFailedDialsDontUseUpThePool(t *testing.T) {
	down := errors.New("connection refused")
	p := New(1, func(context.Context) (net.Conn, error) { return nil, down })
	for range 3 {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		_, err := p.Get(ctx)
		cancel()
		assert.ErrorIs(t, err, down)
	}
}

func TestClose(t *testing.T) {
	var d dialer
	p := New(2, d.dial)
	a, _ := p.Get(t.Context())
	b, _ := p.Get(t.Context())
	require.NotNil(t, a)
	p.Put(a, false)
	p.Close()
	assert.True(t, a.(*conn).closed.Load(), "idle connections are closed at once")
	assert.False(t, b.(*conn).closed.Load(), "somebody is still using this one")
	p.Put(b, false)
	assert.True(t, b.(*conn).closed.Load(), "after Close, returned connections are closed")
	_, err := p.Get(t.Context())
	assert.ErrorIs(t, err, ErrClosed)
}

func TestCrowd(t *testing.T) {
	var d dialer
	p := New(3, d.dial)
	var inUse, most atomic.Int32
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			c, err := p.Get(t.Context())
			if !assert.NoError(t, err) {
				return
			}
			n := inUse.Add(1)
			for m := most.Load(); n > m && !most.CompareAndSwap(m, n); m = most.Load() {
			}
			time.Sleep(time.Millisecond)
			inUse.Add(-1)
			p.Put(c, false)
		})
	}
	wg.Wait()
	assert.LessOrEqual(t, most.Load(), int32(3))
	assert.LessOrEqual(t, d.dials.Load(), int32(3), "50 users, 3 connections")
}
