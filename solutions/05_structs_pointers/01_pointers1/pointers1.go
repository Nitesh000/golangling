// pointers1: Follow the arrow (one possible solution)

package pointers1

// AddOne increases the number that p points at.
func AddOne(p *int) {
	*p++
}

// Swap exchanges two values.
func Swap(a, b *string) {
	*a, *b = *b, *a
}

// ValueOr returns the number p points at, or fallback when p is nil. Pointers
// that may be nil are how Go often says "optional".
func ValueOr(p *int, fallback int) int {
	if p == nil {
		return fallback
	}
	return *p
}
