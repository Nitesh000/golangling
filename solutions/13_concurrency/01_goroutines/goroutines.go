// goroutines: Many hands (one possible solution)

package goroutines

import "sync"

func ParallelMap(in []int, f func(int) int) []int {
	out := make([]int, len(in))
	var wg sync.WaitGroup
	for i, v := range in {
		wg.Go(func() { out[i] = f(v) }) // each goroutine owns one element
	}
	wg.Wait()
	return out
}
