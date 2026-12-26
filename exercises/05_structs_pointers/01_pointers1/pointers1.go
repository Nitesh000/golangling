// pointers1: Follow the arrow
//
// Go passes copies to functions. If a function should change your variable,
// give it the address:
//
//	n := 1
//	p := &n    // p points at n
//	*p = 5     // n is now 5
//
// YOUR TASK: write the three functions.
//
// Check it:  go run . check pointers1
// Stuck?     go run . hint pointers1

package pointers1

// AddOne increases the number that p points at.
func AddOne(p *int) {
	// TODO
}

// Swap exchanges two values.
func Swap(a, b *string) {
	// TODO
}

// ValueOr returns the number p points at, or fallback when p is nil. Pointers
// that may be nil are how Go often says "optional".
func ValueOr(p *int, fallback int) int {
	return *p
}
