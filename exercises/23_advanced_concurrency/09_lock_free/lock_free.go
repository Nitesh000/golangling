// lock_free: Checkpoint: a stack without locks
//
// A lock makes others wait, even if its owner is asleep. Lock-free code never
// waits. It prepares a change, and then swaps it in with one atomic instruction,
// if nothing has changed in the meantime. If something has, it tries again.
//
// In real life use a Mutex first. Lock-free code is hard to get right, and faster
// only under heavy load. But sync.Pool, channels and the scheduler are full of it,
// so it is good to have written one yourself.
//
// YOUR TASK: write the stack and Max with sync/atomic. No mutex, no channel.
//
// Check it:  go run . check lock_free
// Stuck?     go run . hint lock_free

package lockfree

import "sync/atomic"

type node[T any] struct {
	value T
	next  *node[T]
}

type Stack[T any] struct {
	// TODO
	head *node[T]
}

func (s *Stack[T]) Push(v T) {
	s.head = &node[T]{v, s.head}
}

// Pop returns the last value pushed, or false if the stack is empty.
func (s *Stack[T]) Pop() (v T, ok bool) {
	if s.head == nil {
		return v, false
	}
	v = s.head.value
	s.head = s.head.next
	return v, true
}

// Max raises m to v if v is greater.
func Max(m *atomic.Int64, v int64) {
	if v > m.Load() {
		m.Store(v)
	}
}
