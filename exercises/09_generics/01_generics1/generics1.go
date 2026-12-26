// generics1: One function, many types
//
// Without generics you would write MaxInt, MaxFloat, MaxString, ... With them,
// the type becomes a parameter:
//
//	func First[T any](s []T) T { return s[0] }
//
// YOUR TASK: turn both functions into generic ones. Change the signatures; the
// bodies hardly need changes.
//
// Check it:  go run . check generics1
// Stuck?     go run . hint generics1

package generics1

// Index returns the position of want in s, or -1.
func Index(s []int, want int) int {
	for i, v := range s {
		if v == want {
			return i
		}
	}
	return -1
}

// Max returns the largest of its arguments. Taking the first one separately
// makes it impossible to call Max without arguments.
func Max(first int, rest ...int) int {
	best := first
	for _, v := range rest {
		if v > best {
			best = v
		}
	}
	return best
}
