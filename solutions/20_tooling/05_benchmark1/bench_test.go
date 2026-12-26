// benchmark1: Measure, don't guess (one possible solution)

package benchmark1

import "testing"

func BenchmarkContains(b *testing.B) {
	words := LoadWords()
	b.ReportAllocs()
	for b.Loop() {
		Contains(words, "zebra")
	}
}
