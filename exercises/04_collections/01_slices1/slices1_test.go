package slices1

import (
	"slices"
	"testing"
)

func TestEvens(t *testing.T) {
	if got := Evens([]int{1, 2, 3, 4, 6}); !slices.Equal(got, []int{2, 4, 6}) {
		t.Errorf("Evens(1 2 3 4 6) = %v, want [2 4 6]", got)
	}
}

func TestLastN(t *testing.T) {
	if got := LastN([]int{1, 2, 3, 4}, 2); !slices.Equal(got, []int{3, 4}) {
		t.Errorf("LastN([1 2 3 4], 2) = %v, want [3 4]", got)
	}
	if got := LastN([]int{1, 2}, 5); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("LastN([1 2], 5) = %v, want [1 2]", got)
	}
}

func TestRemove(t *testing.T) {
	if got := Remove([]int{10, 20, 30}, 1); !slices.Equal(got, []int{10, 30}) {
		t.Errorf("Remove([10 20 30], 1) = %v, want [10 30]", got)
	}
}
