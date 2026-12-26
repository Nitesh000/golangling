// leader_lease: There can be only one
//
// Three copies of your service are running, but only one of them may send the
// invoices. They elect a leader: whoever gets the lease first, for ten seconds, and
// has to extend it in time.
//
// Now the leader pauses for 15 seconds (garbage collector, a sleeping laptop). When
// it wakes up, it still believes that it is the leader, and there is already a new
// one. No clock can prevent that. But the storage can: each lease has a number that
// grows, the fencing token, and old numbers are refused.
//
// YOUR TASK: write the lease and the storage that checks the tokens.
//
// Check it:  go run . check leader_lease
// Stuck?     go run . hint leader_lease

package leaderlease

import (
	"errors"
	"time"
)

var (
	ErrTaken = errors.New("somebody else is the leader")
	ErrStale = errors.New("this leader has been replaced")
)

type Lease struct {
	TTL time.Duration
	Now func() time.Time

	// TODO
}

// Acquire makes node the leader for TTL, if nobody else is. If node is the leader
// already, the lease starts again and the token stays the same. Each new term as a
// leader has a higher token than all terms before, starting with 1. At the exact end
// of TTL the lease has expired.
func (l *Lease) Acquire(node string) (token int, err error) {
	// TODO
	return 0, nil
}

// Release gives up the lease early, for example at a shutdown. If node isn't the
// leader, nothing happens.
func (l *Lease) Release(node string) {
	// TODO
}

type Store struct {
	// TODO
	Data []string
}

// Write appends text. It returns ErrStale if a leader with a higher token has written
// before.
func (s *Store) Write(token int, text string) error {
	// TODO
	s.Data = append(s.Data, text)
	return nil
}
