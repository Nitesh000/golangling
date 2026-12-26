// leader_lease: There can be only one (one possible solution)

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

	holder  string
	token   int
	expires time.Time
}

// Acquire makes node the leader for TTL, if nobody else is. If node is the leader
// already, the lease starts again and the token stays the same. Each new term as a
// leader has a higher token than all terms before, starting with 1. At the exact end
// of TTL the lease has expired.
func (l *Lease) Acquire(node string) (token int, err error) {
	now := l.Now()
	valid := l.holder != "" && now.Before(l.expires)
	if valid && l.holder != node {
		return 0, ErrTaken
	}
	if !valid {
		l.token++
	}
	l.holder, l.expires = node, now.Add(l.TTL)
	return l.token, nil
}

// Release gives up the lease early, for example at a shutdown. If node isn't the
// leader, nothing happens.
func (l *Lease) Release(node string) {
	if l.holder == node {
		l.holder = ""
	}
}

type Store struct {
	highest int
	Data    []string
}

// Write appends text. It returns ErrStale if a leader with a higher token has written
// before.
func (s *Store) Write(token int, text string) error {
	if token < s.highest {
		return ErrStale
	}
	s.highest = token
	s.Data = append(s.Data, text)
	return nil
}
