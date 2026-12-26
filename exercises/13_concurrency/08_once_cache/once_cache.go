// once_cache: Compute once, share with all
//
// 100 requests want the same expensive value at the same moment. Computing it
// 100 times is a waste (and in real life takes the database down: a "cache
// stampede").
//
// YOUR TASK: write Get. For each key load runs only once, everybody waits for
// that one result, and different keys never wait for each other.
//
// Check it:  go run . check once_cache
// Stuck?     go run . hint once_cache

package oncecache

import "sync"

type Cache struct {
	load func(key string) string
	mu   sync.Mutex
	// TODO
}

func New(load func(string) string) *Cache { return &Cache{load: load} }

func (c *Cache) Get(key string) string {
	// TODO
	return c.load(key)
}
