package toolbox

import (
	"slices"
	"strings"
	"testing"
)

func TestToolbox(t *testing.T) {
	words := []string{"go", "generics", "are", "neat"}
	if got := Map(words, func(s string) int { return len(s) }); !slices.Equal(got, []int{2, 8, 3, 4}) {
		t.Errorf("Map to lengths = %v, want [2 8 3 4]", got)
	}
	if got := Filter(words, func(s string) bool { return strings.HasPrefix(s, "g") }); !slices.Equal(got, []string{"go", "generics"}) {
		t.Errorf("Filter = %v, want [go generics]", got)
	}
	if got := Reduce(words, 0, func(n int, s string) int { return n + len(s) }); got != 17 {
		t.Errorf("Reduce to total length = %d, want 17", got)
	}
}
