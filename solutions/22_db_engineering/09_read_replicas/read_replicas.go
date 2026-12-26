// read_replicas: Checkpoint: one writes, many read (one possible solution)

package readreplicas

import (
	"sync"
	"sync/atomic"
	"time"
)

type DB struct {
	Name    string
	Healthy func() bool
}

type Router struct {
	Primary  *DB
	Replicas []*DB
	Lag      time.Duration // after this time a change has reached the replicas
	Now      func() time.Time

	next      atomic.Uint64
	mu        sync.Mutex
	lastWrite map[string]time.Time
	cleaned   time.Time
}

// Writer returns the database for a write of this user.
func (r *Router) Writer(user string) *DB {
	now := r.Now()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.lastWrite == nil {
		r.lastWrite = map[string]time.Time{}
	}
	if now.Sub(r.cleaned) >= r.Lag { // now and then, forget old writes
		for u, t := range r.lastWrite {
			if now.Sub(t) >= r.Lag {
				delete(r.lastWrite, u)
			}
		}
		r.cleaned = now
	}
	r.lastWrite[user] = now
	return r.Primary
}

// Reader returns the database for a read of this user: the healthy replicas in
// turn, or the primary if the user has written less than Lag ago, or if no
// replica is healthy.
func (r *Router) Reader(user string) *DB {
	r.mu.Lock()
	t, wrote := r.lastWrite[user]
	r.mu.Unlock()
	if wrote && r.Now().Sub(t) < r.Lag {
		return r.Primary
	}
	if len(r.Replicas) == 0 {
		return r.Primary
	}
	start := r.next.Add(1) - 1
	for i := range r.Replicas {
		db := r.Replicas[(start+uint64(i))%uint64(len(r.Replicas))]
		if db.Healthy() {
			return db
		}
	}
	return r.Primary
}
