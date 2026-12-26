package syncpool

import (
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func rows(n int) []Row {
	out := make([]Row, n)
	for i := range out {
		out[i] = Row{"gopher", i}
	}
	return out
}

func TestResultsStayIntact(t *testing.T) {
	first := Render(rows(2))
	assert.Equal(t, "2 rows, total 1, table size 94", string(first))
	for i := range 20 {
		Render(rows(i))
	}
	assert.Equal(t, "2 rows, total 1, table size 94", string(first), "an earlier result was overwritten")
	assert.Equal(t, "2 rows, total 1, table size 94", string(Render(rows(2))), "is there old data in the buffer?")
}

func TestConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			got := string(Render(rows(i)))
			assert.Equal(t, fmt.Sprintf("%d rows, total %d, table size %d", i, i*(i-1)/2, i*47), got)
		})
	}
	wg.Wait()
}

func TestMemory(t *testing.T) {
	r := rows(100)
	res := testing.Benchmark(func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			Render(r)
		}
	})
	// (With -race this fails: the race detector makes the pool drop buffers.)
	const limit = 2 << 10
	if n := res.AllocedBytesPerOp(); n > limit {
		t.Errorf("Render allocates %d bytes per call, the goal is less than %d", n, limit)
	}
}
