// map_filter_reduce: The functional toolbox (one possible solution)

package toolbox

// Map applies f to every element.
func Map[T, U any](s []T, f func(T) U) []U {
	out := make([]U, 0, len(s))
	for _, v := range s {
		out = append(out, f(v))
	}
	return out
}

// Filter returns the elements for which keep is true.
func Filter[T any](s []T, keep func(T) bool) []T {
	var out []T
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

// Reduce combines all elements into one value, beginning with start.
func Reduce[T, A any](s []T, start A, f func(A, T) A) A {
	acc := start
	for _, v := range s {
		acc = f(acc, v)
	}
	return acc
}
