// mutex1: Bug hunt: lost votes (one possible solution)

package mutex1

import (
	"maps"
	"sync"
)

type Ballot struct {
	mu    sync.Mutex // guards votes
	votes map[string]int
}

func New() *Ballot { return &Ballot{votes: map[string]int{}} }

func (b *Ballot) Vote(name string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.votes[name]++
}

func (b *Ballot) Count(name string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.votes[name]
}

// Results returns all counts. The caller may keep and change the map.
func (b *Ballot) Results() map[string]int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return maps.Clone(b.votes)
}
