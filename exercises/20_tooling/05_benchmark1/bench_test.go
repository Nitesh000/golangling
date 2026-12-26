// benchmark1: Measure, don't guess
//
// "This is faster" is a guess until you have measured it:
//
//	go test -bench=. ./exercises/20_tooling/05_benchmark1
//
// The result shows how often it ran and the nanoseconds per run. To compare two
// versions, run each with -count=10 and give both outputs to benchstat, which
// tells you whether the difference is real or just noise.
//
// YOUR TASK: benchmark Contains. LoadWords is slow and must not be part of the
// measurement. Report memory allocations too.
//
// Check it:  go run . check benchmark1
// Stuck?     go run . hint benchmark1

package benchmark1

import "testing"

func BenchmarkContains(b *testing.B) {
	// TODO: this measures the wrong thing, and only once.
	words := LoadWords()
	Contains(words, "zebra")
}
