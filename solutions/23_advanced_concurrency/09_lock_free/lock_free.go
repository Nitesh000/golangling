// lock_free: Checkpoint: a stack without locks (one possible solution)

package lockfree

import "sync/atomic"

type node[T any] struct {
	value T
	next  *node[T]
}

type Stack[T any] struct {
	head atomic.Pointer[node[T]]
}

func (s *Stack[T]) Push(v T) {
	n := &node[T]{value: v}
	for {
		n.next = s.head.Load()
		if s.head.CompareAndSwap(n.next, n) {
			return
		}
	}
}

// Pop returns the last value pushed, or false if the stack is empty.
func (s *Stack[T]) Pop() (v T, ok bool) {
	for {
		top := s.head.Load()
		if top == nil {
			return v, false
		}
		// Languages without a garbage collector have a problem here: top could
		// have been freed and used again (the "ABA problem"). In Go it can't,
		// because we still hold a pointer to it.
		if s.head.CompareAndSwap(top, top.next) {
			return top.value, true
		}
	}
}

// Max raises m to v if v is greater.
func Max(m *atomic.Int64, v int64) {
	for {
		old := m.Load()
		if v <= old || m.CompareAndSwap(old, v) {
			return
		}
	}
}
