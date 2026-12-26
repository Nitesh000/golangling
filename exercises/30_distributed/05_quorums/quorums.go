// quorums: Ask more than one
//
// One copy of the data gets lost, so you keep three. But what is true if they
// disagree? Dynamo and Cassandra let the majority decide: a write counts once W
// copies have it, and a read asks R of them. If W + R > N, they always overlap.
//
// You can't have everything. When the network splits, a system either refuses to
// answer (consistent), or it answers with something old (available). That is the
// CAP theorem. This store refuses.
//
// YOUR TASK: write Put and Get.
//
// Check it:  go run . check quorums
// Stuck?     go run . hint quorums

package quorums

import (
	"errors"
)

var ErrNoQuorum = errors.New("not enough replicas answer")

type Value struct {
	Data    string
	Version int // higher is newer, 0 means that there is no value
}

// Replica is one copy on another machine. Both calls can fail. Write ignores values
// that aren't newer than what it has.
type Replica interface {
	Write(key string, v Value) error
	Read(key string) (Value, error)
}

type Store struct {
	Replicas []Replica
	W, R     int
}

// Put writes to all replicas at the same time. It returns ErrNoQuorum if fewer than
// W succeed.
func (s *Store) Put(key string, v Value) error {
	// TODO
	return nil
}

// Get asks all replicas at the same time and returns the newest value. It returns
// ErrNoQuorum if fewer than R answer. Replicas that answered with an older value
// get the newest one (read repair).
func (s *Store) Get(key string) (Value, error) {
	// TODO
	return Value{}, nil
}
