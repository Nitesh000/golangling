// goroutines: Many hands
//
// `go f()` runs f at the same time as the rest of your program. A WaitGroup
// waits until a group of them is done:
//
//	var wg sync.WaitGroup
//	wg.Go(func() { ... })
//	wg.Wait()
//
// YOUR TASK: ParallelMap calls f for every element, all at the same time, and
// returns the results in the original order.
//
// Check it:  go run . check goroutines
// Stuck?     go run . hint goroutines

package goroutines

func ParallelMap(in []int, f func(int) int) []int {
	// TODO: this works, but one after the other.
	var out []int
	for _, v := range in {
		out = append(out, f(v))
	}
	return out
}
