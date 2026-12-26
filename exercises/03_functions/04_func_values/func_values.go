// func_values: Functions are values
//
// A function can be stored in a variable, passed along and returned, just like
// a number:
//
//	double := func(n int) int { return n * 2 }
//	double(4) // 8
//
// This is how HTTP handlers, middleware and sorting work in Go.
//
// YOUR TASK: write both functions.
//
// Check it:  go run . check func_values
// Stuck?     go run . hint func_values

package funcvalues

// Repeat applies f to x, then to that result, and so on, the given number of
// times. Repeat(double, 3, 1) is 8.
func Repeat(f func(int) int, times, x int) int {
	// TODO
	return 0
}

// Compose returns a new function that first applies f and then g.
func Compose(f, g func(int) int) func(int) int {
	// TODO
	return nil
}
