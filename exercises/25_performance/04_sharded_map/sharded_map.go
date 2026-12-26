// sharded_map: Many locks beat one
//
// One mutex around one big map is right in most programs. With many cores and
// very many small operations, everybody ends up queueing for that one lock.
// Large systems split the map into shards with a lock each.
//
// YOUR TASK: rewrite Map with shards. The test uses f to look inside: updates
// of different keys must be able to run at the same time.
//
// Check it:  go run . check sharded_map
// Stuck?     go run . hint sharded_map

package shardedmap

import "sync"

type Map[K comparable, V any] struct {
	mu sync.Mutex
	m  map[K]V
}

func New[K comparable, V any]() *Map[K, V] {
	return &Map[K, V]{m: map[K]V{}}
}

func (m *Map[K, V]) Get(key K) (V, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.m[key]
	return v, ok
}

// Update replaces the value of key by f(old value), atomically. For a new key
// the old value is the zero value.
func (m *Map[K, V]) Update(key K, f func(V) V) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.m[key] = f(m.m[key])
}

func (m *Map[K, V]) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.m)
}
