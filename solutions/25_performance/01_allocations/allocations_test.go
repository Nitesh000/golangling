package allocations

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func input() []int {
	v := make([]int, 1000)
	for i := range v {
		v[i] = i * 7
	}
	return v
}

func TestReport(t *testing.T) {
	assert.Equal(t, "0: 42\n1: -7\n2: 0\n", Report([]int{42, -7, 0}))
	assert.Equal(t, "", Report(nil))
}

func TestAllocations(t *testing.T) {
	v := input()
	if n := testing.AllocsPerRun(20, func() { Report(v) }); n > 3 {
		t.Errorf("Report allocates %.0f times for 1000 lines, the goal is at most 3", n)
	}
}

func BenchmarkReport(b *testing.B) {
	v := input()
	b.ReportAllocs()
	for b.Loop() {
		Report(v)
	}
}
