// allocations: Bug hunt: the slow report
//
// This function is correct, but it creates garbage that keeps the garbage
// collector busy. Look at it yourself:
//
//	go test -bench=. -benchmem ./exercises/21_performance/01_allocations
//
// YOUR TASK: produce the same text with at most 3 memory allocations.
//
// Check it:  go run . check allocations
// Stuck?     go run . hint allocations

package allocations

import "fmt"

// Report returns lines like "0: 42", one per value.
func Report(values []int) string {
	s := ""
	for i, v := range values {
		s += fmt.Sprintf("%d: %d\n", i, v)
	}
	return s
}
