// iterators: Teach range new tricks (one possible solution)

package iterators

import "iter"

// Fibonacci yields 0, 1, 1, 2, 3, 5, 8, ... forever.
func Fibonacci() iter.Seq[int] {
	return func(yield func(int) bool) {
		a, b := 0, 1
		for yield(a) {
			a, b = b, a+b
		}
	}
}

// Take yields the first n values of seq. It must not pull more than n values.
func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}
		left := n // a copy, so that the sequence can be looped over again
		for v := range seq {
			left--
			if !yield(v) || left == 0 {
				return
			}
		}
	}
}
