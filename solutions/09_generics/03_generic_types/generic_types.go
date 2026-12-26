// generic_types: A set of anything (one possible solution)

package generictypes

type Set[T comparable] struct {
	items map[T]struct{}
}

// Add puts values into the set.
func (s *Set[T]) Add(values ...T) {
	if s.items == nil {
		s.items = map[T]struct{}{}
	}
	for _, v := range values {
		s.items[v] = struct{}{}
	}
}

func (s *Set[T]) Has(v T) bool {
	_, ok := s.items[v]
	return ok
}

func (s *Set[T]) Len() int {
	return len(s.items)
}

// Union returns a new set with the elements of both. The inputs stay the same.
func Union[T comparable](a, b *Set[T]) *Set[T] {
	out := &Set[T]{}
	for v := range a.items {
		out.Add(v)
	}
	for v := range b.items {
		out.Add(v)
	}
	return out
}
