package generics1

import "testing"

func TestIndex(t *testing.T) {
	if got := Index([]string{"a", "b"}, "b"); got != 1 {
		t.Errorf("Index = %d, want 1", got)
	}
	type point struct{ x, y int }
	if got := Index([]point{{1, 2}}, point{3, 4}); got != -1 {
		t.Errorf("Index = %d, want -1", got)
	}
}

func TestMax(t *testing.T) {
	if got := Max(3, 9, 2); got != 9 {
		t.Errorf("Max(3, 9, 2) = %d, want 9", got)
	}
	if got := Max("go", "rust", "c"); got != "rust" {
		t.Errorf("Max of strings = %q, want %q", got, "rust")
	}
	if got := Max(-1.5); got != -1.5 {
		t.Errorf("Max(-1.5) = %v, want -1.5", got)
	}
}
