package benchmark1

import (
	"flag"
	"os"
	"strings"
	"testing"
	"time"
)

func TestBenchmark(t *testing.T) {
	old := flag.Lookup("test.benchtime").Value.String()
	if err := flag.Set("test.benchtime", "20ms"); err != nil {
		t.Fatal(err)
	}
	defer flag.Set("test.benchtime", old)

	loads, searches = 0, 0
	r := testing.Benchmark(BenchmarkContains)
	if searches < r.N || searches < 100 {
		t.Fatalf("Contains ran only %d times, so the result means nothing", searches)
	}
	if loads > 20 {
		t.Errorf("LoadWords ran %d times. Load the words once, before the loop", loads)
	}
	if per := time.Duration(r.NsPerOp()); per > time.Millisecond {
		t.Errorf("%v per run: the slow LoadWords is part of the measurement", per)
	}
	if src, err := os.ReadFile("bench_test.go"); err == nil && !strings.Contains(string(src), "b.ReportAllocs()") {
		t.Error("the result doesn't show allocations yet")
	}
}
