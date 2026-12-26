package miniredis

import (
	"context"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func start(t *testing.T) (ctx context.Context, rdb *redis.Client, addr string, clock *atomic.Int64) {
	t.Helper()
	s := New()
	clock = &atomic.Int64{}
	s.Now = func() time.Time { return time.UnixMilli(1_000_000 + clock.Load()) }
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	done := make(chan error, 1)
	go func() { done <- s.Serve(ln) }()
	rdb = redis.NewClient(&redis.Options{Addr: ln.Addr().String(), Protocol: 2, DisableIdentity: true,
		MaxRetries: -1, ReadTimeout: 2 * time.Second, DialTimeout: 2 * time.Second})
	t.Cleanup(func() {
		rdb.Close()
		ln.Close()
		select {
		case err := <-done:
			assert.NoError(t, err)
		case <-time.After(2 * time.Second):
			t.Error("Serve doesn't end when the listener is closed")
		}
	})
	return t.Context(), rdb, ln.Addr().String(), clock
}

func TestSetAndGet(t *testing.T) {
	ctx, rdb, _, _ := start(t)
	assert.Equal(t, "PONG", rdb.Ping(ctx).Val())
	assert.ErrorIs(t, rdb.Get(ctx, "nothing").Err(), redis.Nil)
	for _, v := range []string{"hello", "", "two\r\nlines", strings.Repeat("x", 100_000)} {
		require.NoError(t, rdb.Set(ctx, "k", v, 0).Err())
		got, err := rdb.Get(ctx, "k").Result()
		require.NoError(t, err)
		assert.True(t, v == got, "a value of %d bytes came back wrong", len(v))
	}
	rdb.Set(ctx, "k2", "v", 0)
	assert.EqualValues(t, 2, rdb.Del(ctx, "k", "k2", "k3").Val())
	assert.ErrorIs(t, rdb.Get(ctx, "k").Err(), redis.Nil)
}

func TestExpiry(t *testing.T) {
	ctx, rdb, _, clock := start(t)
	require.NoError(t, rdb.Set(ctx, "n", "5", 500*time.Millisecond).Err())
	clock.Store(499)
	assert.EqualValues(t, 6, rdb.Incr(ctx, "n").Val())
	clock.Store(500)
	assert.ErrorIs(t, rdb.Get(ctx, "n").Err(), redis.Nil, "INCR must keep the expiry time")
	assert.EqualValues(t, 0, rdb.Del(ctx, "n").Val())
	assert.EqualValues(t, 1, rdb.Incr(ctx, "n").Val())
	rdb.Set(ctx, "k", "a", 100*time.Millisecond)
	rdb.Set(ctx, "k", "b", 0)
	clock.Store(10_000)
	assert.Equal(t, "b", rdb.Get(ctx, "k").Val(), "a SET without a time removes the old one")
}

func TestCrowd(t *testing.T) {
	ctx, rdb, _, _ := start(t)
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			for range 50 {
				rdb.Incr(ctx, "hits")
			}
		})
	}
	wg.Wait()
	assert.Equal(t, "500", rdb.Get(ctx, "hits").Val())
}

func TestPipeline(t *testing.T) {
	ctx, rdb, _, _ := start(t)
	pipe := rdb.Pipeline()
	for i := range 200 {
		pipe.Set(ctx, fmt.Sprint("k", i), i, 0)
	}
	last := pipe.Get(ctx, "k199")
	_, err := pipe.Exec(ctx)
	require.NoError(t, err)
	assert.Equal(t, "199", last.Val())
}

func TestErrors(t *testing.T) {
	ctx, rdb, _, _ := start(t)
	rdb.Set(ctx, "text", "abc", 0)
	assert.ErrorContains(t, rdb.Incr(ctx, "text").Err(), "ERR")
	assert.ErrorContains(t, rdb.Do(ctx, "FLY", "away").Err(), "ERR")
	assert.ErrorContains(t, rdb.Do(ctx, "GET").Err(), "ERR")
	assert.Equal(t, "abc", rdb.Do(ctx, "get", "text").Val(), "lower case is fine")
}

func TestGarbage(t *testing.T) {
	_, _, addr, _ := start(t)
	for _, junk := range []string{"hello\r\n", "*1\r\n$999999999999\r\n", "*-5\r\n", "*1\r\n$3\r\nPINGPONG\r\n"} {
		conn, err := net.Dial("tcp", addr)
		require.NoError(t, err)
		conn.SetDeadline(time.Now().Add(2 * time.Second))
		io.WriteString(conn, junk)
		_, err = io.ReadAll(conn)
		if err != nil {
			assert.NotContains(t, err.Error(), "timeout", "the connection stays open after %q", junk)
		}
		conn.Close()
	}
}
