// quorums: Ask more than one (one possible solution)

package quorums

import (
	"errors"
	"sync"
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
	ok := make([]bool, len(s.Replicas))
	var wg sync.WaitGroup
	for i, r := range s.Replicas {
		wg.Go(func() { ok[i] = r.Write(key, v) == nil })
	}
	wg.Wait()
	n := 0
	for _, b := range ok {
		if b {
			n++
		}
	}
	if n < s.W {
		return ErrNoQuorum
	}
	return nil
}

// Get asks all replicas at the same time and returns the newest value. It returns
// ErrNoQuorum if fewer than R answer. Replicas that answered with an older value
// get the newest one (read repair).
func (s *Store) Get(key string) (Value, error) {
	type answer struct {
		v  Value
		ok bool
	}
	answers := make([]answer, len(s.Replicas))
	var wg sync.WaitGroup
	for i, r := range s.Replicas {
		wg.Go(func() {
			v, err := r.Read(key)
			answers[i] = answer{v, err == nil}
		})
	}
	wg.Wait()
	n := 0
	var newest Value
	for _, a := range answers {
		if a.ok {
			n++
			if a.v.Version > newest.Version {
				newest = a.v
			}
		}
	}
	if n < s.R {
		return Value{}, ErrNoQuorum
	}
	for i, a := range answers {
		if a.ok && a.v.Version < newest.Version {
			wg.Go(func() { s.Replicas[i].Write(key, newest) }) // if it fails, the next read repairs it
		}
	}
	wg.Wait()
	return newest, nil
}
