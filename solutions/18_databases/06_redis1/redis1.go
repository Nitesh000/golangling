// redis1: Redis: remember the answer (one possible solution)

package redis1

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cached returns the value for key from Redis. If it isn't there, or Redis
// doesn't work, it calls load. Loaded values are stored for ttl; errors from
// load are returned and not stored.
func Cached(ctx context.Context, rdb *redis.Client, key string, ttl time.Duration, load func() (string, error)) (string, error) {
	v, err := rdb.Get(ctx, key).Result()
	if err == nil {
		return v, nil
	}
	cacheWorks := errors.Is(err, redis.Nil)
	v, err = load()
	if err != nil {
		return "", err
	}
	if cacheWorks {
		// Failing to store is not the caller's problem.
		_ = rdb.Set(ctx, key, v, ttl).Err()
	}
	return v, nil
}

// Allow permits limit actions per user and window. The first action starts the
// window.
func Allow(ctx context.Context, rdb *redis.Client, user string, limit int64, window time.Duration) (bool, error) {
	key := "rate:" + user
	n, err := rdb.Incr(ctx, key).Result()
	if err != nil {
		return false, err
	}
	if n == 1 {
		if err := rdb.Expire(ctx, key, window).Err(); err != nil {
			return false, err
		}
	}
	return n <= limit, nil
}
