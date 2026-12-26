// recursion: Climbing stairs (one possible solution)

package recursion

// Ways counts the ways to climb n steps, taking 1 or 2 at a time.
func Ways(n int) int {
	// Keeping the last two results turns billions of calls into n additions.
	a, b := 1, 1
	for range n {
		a, b = b, a+b
	}
	return a
}
