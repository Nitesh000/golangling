// redis1: Redis: remember the answer
//
// Redis is a fast in-memory store that several servers can share. The tests use
// miniredis, a Redis written in Go, so you don't need to install anything.
//
// YOUR TASK: write a cache and a rate limiter, two classics.
//
// Check it:  go run . check redis1
// Stuck?     go run . hint redis1

package redis1

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cached returns the value for key from Redis. If it isn't there, or Redis
// doesn't work, it calls load. Loaded values are stored for ttl; errors from
// load are returned and not stored.
func Cached(ctx context.Context, rdb *redis.Client, key string, ttl time.Duration, load func() (string, error)) (string, error) {
	// TODO
	return load()
}

// Allow permits limit actions per user and window. The first action starts the
// window.
func Allow(ctx context.Context, rdb *redis.Client, user string, limit int64, window time.Duration) (bool, error) {
	// TODO
	return true, nil
}
