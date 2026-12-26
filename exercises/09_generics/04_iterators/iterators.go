// iterators: Teach range new tricks
//
// `for x := range f` works with functions too. Such a function produces values
// one at a time, only when the loop asks. So a sequence can even be endless!
//
//	func Two(yield func(string) bool) {
//		if !yield("first") { return }
//		yield("second")
//	}
//
// YOUR TASK: write an endless Fibonacci sequence and Take, which cuts any
// sequence short.
//
// Check it:  go run . check iterators
// Stuck?     go run . hint iterators

package iterators

import "iter"

// Fibonacci yields 0, 1, 1, 2, 3, 5, 8, ... forever.
func Fibonacci() iter.Seq[int] {
	return func(yield func(int) bool) {
		// TODO
	}
}

// Take yields the first n values of seq. It must not pull more than n values.
func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		// TODO
	}
}
