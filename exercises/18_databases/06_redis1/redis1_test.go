package redis1

import (
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func start(t *testing.T) (*miniredis.Miniredis, *redis.Client) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr(), MaxRetries: -1})
	t.Cleanup(func() { rdb.Close() })
	return mr, rdb
}

func TestCached(t *testing.T) {
	mr, rdb := start(t)
	loads := 0
	get := func() string {
		v, err := Cached(t.Context(), rdb, "k", time.Minute, func() (string, error) { loads++; return "value", nil })
		require.NoError(t, err)
		return v
	}
	assert.Equal(t, "value", get())
	assert.Equal(t, "value", get())
	assert.Equal(t, 1, loads, "the second call should come from Redis")
	mr.FastForward(61 * time.Second)
	get()
	assert.Equal(t, 2, loads, "after the ttl the value must be loaded again")

	mr.Close()
	assert.Equal(t, "value", get(), "with Redis down, load should still be used")
}

func TestLoadError(t *testing.T) {
	mr, rdb := start(t)
	_, err := Cached(t.Context(), rdb, "k", time.Minute, func() (string, error) { return "", errors.New("db down") })
	assert.EqualError(t, err, "db down")
	assert.False(t, mr.Exists("k"), "errors must not be cached")
}

func TestAllow(t *testing.T) {
	mr, rdb := start(t)
	allow := func(user string) bool {
		ok, err := Allow(t.Context(), rdb, user, 2, time.Minute)
		require.NoError(t, err)
		return ok
	}
	assert.Equal(t, []bool{true, true, false}, []bool{allow("ada"), allow("ada"), allow("ada")})
	assert.True(t, allow("bob"), "every user has their own limit")
	mr.FastForward(40 * time.Second)
	assert.False(t, allow("ada"))
	mr.FastForward(21 * time.Second)
	assert.True(t, allow("ada"), "a minute after the first action a new window starts (do later actions extend it?)")
}
