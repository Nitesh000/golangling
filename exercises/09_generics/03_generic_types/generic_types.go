// generic_types: A set of anything
//
// Types can have type parameters too. Go has no built-in set, so let's make
// one that works for every comparable type.
//
// YOUR TASK: complete the methods. A Set must be usable without a constructor:
//
//	var s Set[string]
//	s.Add("go")
//
// Check it:  go run . check generic_types
// Stuck?     go run . hint generic_types

package generictypes

type Set[T comparable] struct {
	items map[T]struct{}
}

// Add puts values into the set.
func (s *Set[T]) Add(values ...T) {
	// TODO
}

func (s *Set[T]) Has(v T) bool {
	// TODO
	return false
}

func (s *Set[T]) Len() int {
	// TODO
	return 0
}

// Union returns a new set with the elements of both. The inputs stay the same.
func Union[T comparable](a, b *Set[T]) *Set[T] {
	// TODO
	return &Set[T]{}
}
