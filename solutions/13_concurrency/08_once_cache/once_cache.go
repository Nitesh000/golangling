// once_cache: Compute once, share with all (one possible solution)

package oncecache

import "sync"

type Cache struct {
	load    func(key string) string
	mu      sync.Mutex // guards entries, never held while loading
	entries map[string]func() string
}

func New(load func(string) string) *Cache {
	return &Cache{load: load, entries: map[string]func() string{}}
}

func (c *Cache) Get(key string) string {
	c.mu.Lock()
	get, ok := c.entries[key]
	if !ok {
		get = sync.OnceValue(func() string { return c.load(key) })
		c.entries[key] = get
	}
	c.mu.Unlock()
	return get()
}
