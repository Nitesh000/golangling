// lru_cache: Checkpoint: a cache that forgets
//
// Checkpoint, and a favourite of interviewers. A cache with limited room
// throws out the entry that was used least recently.
//
// YOUR TASK: complete the cache. Get and Put should both be fast, whatever the
// size: no searching through all entries.
//
// Check it:  go run . check lru_cache
// Stuck?     go run . hint lru_cache

package lru

type Cache[K comparable, V any] struct {
	size int
	// TODO: more fields
}

// New returns a cache with room for size entries (at least 1).
func New[K comparable, V any](size int) *Cache[K, V] {
	return &Cache[K, V]{size: size}
}

// Get returns the value for key. This counts as using it.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	// TODO
	var zero V // the zero value of whatever V is
	return zero, false
}

// Put stores a value, throwing out the least recently used one if needed.
func (c *Cache[K, V]) Put(key K, value V) {
	// TODO
}

func (c *Cache[K, V]) Len() int {
	// TODO
	return 0
}
