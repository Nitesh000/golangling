// generics1: One function, many types (one possible solution)

package generics1

import "cmp"

// Index returns the position of want in s, or -1.
func Index[T comparable](s []T, want T) int {
	for i, v := range s {
		if v == want {
			return i
		}
	}
	return -1
}

// Max returns the largest of its arguments. Taking the first one separately
// makes it impossible to call Max without arguments.
func Max[T cmp.Ordered](first T, rest ...T) T {
	best := first
	for _, v := range rest {
		if v > best {
			best = v
		}
	}
	return best
}
