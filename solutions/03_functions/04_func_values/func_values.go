// func_values: Functions are values (one possible solution)

package funcvalues

// Repeat applies f to x, then to that result, and so on, the given number of
// times. Repeat(double, 3, 1) is 8.
func Repeat(f func(int) int, times, x int) int {
	for range times {
		x = f(x)
	}
	return x
}

// Compose returns a new function that first applies f and then g.
func Compose(f, g func(int) int) func(int) int {
	return func(x int) int { return g(f(x)) }
}
