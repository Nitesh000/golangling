// read_replicas: Checkpoint: one writes, many read
//
// Most programs read far more than they write. So the primary database copies
// its changes to replicas, and those answer the reads. The copies arrive a
// little later. A user who saves a new name and then sees the old one thinks that
// your program is broken.
//
// The usual promise is "read your own writes": after a write, this user reads
// from the primary for a while. Everybody else may see the change a bit later,
// which is called eventual consistency.
//
// YOUR TASK: write the router.
//
// Check it:  go run . check read_replicas
// Stuck?     go run . hint read_replicas

package readreplicas

import (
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

	// TODO
}

// Writer returns the database for a write of this user.
func (r *Router) Writer(user string) *DB {
	// TODO
	return nil
}

// Reader returns the database for a read of this user: the healthy replicas in
// turn, or the primary if the user has written less than Lag ago, or if no
// replica is healthy.
func (r *Router) Reader(user string) *DB {
	// TODO
	return nil
}
