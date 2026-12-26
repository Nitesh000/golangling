// rwmutex1: Many readers, one writer (one possible solution)

package rwmutex1

import (
	"maps"
	"sync"
)

type Settings struct {
	mu sync.RWMutex
	m  map[string]int
}

func New() *Settings { return &Settings{m: map[string]int{}} }

func (s *Settings) Get(key string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.m[key]
}

// All returns all settings. Changing the result doesn't change the settings.
func (s *Settings) All() map[string]int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return maps.Clone(s.m)
}

// Update replaces a value by change(old value). No other update gets in
// between.
func (s *Settings) Update(key string, change func(old int) int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = change(s.m[key])
}

// Read calls f with the value. Several of these can run at the same time.
func (s *Settings) Read(key string, f func(int)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	f(s.m[key])
}
