// map_filter_reduce: The functional toolbox
//
// Three classics. Each needs only a few lines, and Go works out the type
// arguments from the call.
//
// YOUR TASK: write the bodies.
//
// Check it:  go run . check map_filter_reduce
// Stuck?     go run . hint map_filter_reduce

package toolbox

// Map applies f to every element.
func Map[T, U any](s []T, f func(T) U) []U {
	// TODO
	return nil
}

// Filter returns the elements for which keep is true.
func Filter[T any](s []T, keep func(T) bool) []T {
	// TODO
	return nil
}

// Reduce combines all elements into one value, beginning with start.
func Reduce[T, A any](s []T, start A, f func(A, T) A) A {
	// TODO
	return start
}
