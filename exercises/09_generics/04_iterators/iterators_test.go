package iterators

import (
	"slices"
	"testing"
)

func TestTakeFibonacci(t *testing.T) {
	seq := Take(Fibonacci(), 8)
	want := []int{0, 1, 1, 2, 3, 5, 8, 13}
	if got := slices.Collect(seq); !slices.Equal(got, want) {
		t.Errorf("first 8 = %v, want %v", got, want)
	}
	if got := slices.Collect(seq); !slices.Equal(got, want) {
		t.Errorf("looping over the same sequence again gives %v, want %v", got, want)
	}
	if got := slices.Collect(Take(Fibonacci(), 0)); len(got) != 0 {
		t.Errorf("Take 0 = %v, want nothing", got)
	}
}

func TestBreak(t *testing.T) {
	last := -1
	for v := range Take(Fibonacci(), 100) {
		last = v
		if v > 10 {
			break // panics if the iterator ignores yield's answer
		}
	}
	if last != 13 {
		t.Errorf("first Fibonacci number above 10 = %d, want 13", last)
	}
}

func TestTakeIsLazy(t *testing.T) {
	pulled := 0
	source := func(yield func(int) bool) {
		for {
			pulled++
			if !yield(pulled) {
				return
			}
		}
	}
	for range Take(source, 3) {
	}
	if pulled != 3 {
		t.Errorf("Take(3) pulled %d values from the source, want exactly 3", pulled)
	}
}
