// conn_pool: Checkpoint: your own connection pool
//
// Opening a connection takes several round trips, and with TLS even more. So
// http.Transport and database/sql keep connections and use them again. They
// also limit how many there are, because a database that accepts 100 connections
// falls over with 5000.
//
// YOUR TASK: write the pool.
//
// Check it:  go run . check conn_pool
// Stuck?     go run . hint conn_pool

package connpool

import (
	"context"
	"errors"
	"net"
)

var ErrClosed = errors.New("pool is closed")

type Pool struct {
	dial func(ctx context.Context) (net.Conn, error)
	// TODO
}

// New returns a pool with at most max connections in use at the same time.
func New(max int, dial func(ctx context.Context) (net.Conn, error)) *Pool {
	return &Pool{dial: dial}
}

// Get returns a free connection, or opens a new one. If max are in use, it waits
// until one comes back or ctx is done.
func (p *Pool) Get(ctx context.Context) (net.Conn, error) {
	// TODO
	return nil, nil
}

// Put gives a connection back. Call it once for each successful Get. With
// broken = true the connection is closed instead of used again.
func (p *Pool) Put(c net.Conn, broken bool) {
	// TODO
}

// Close closes all idle connections now, and the others when they come back.
func (p *Pool) Close() {
	// TODO
}
