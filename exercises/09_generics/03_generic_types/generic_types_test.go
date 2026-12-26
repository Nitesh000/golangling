package generictypes

import "testing"

func TestSet(t *testing.T) {
	var s Set[string]
	if s.Has("go") || s.Len() != 0 {
		t.Error("a fresh set should be empty")
	}
	s.Add("go", "zig", "go")
	if !s.Has("go") || s.Has("c") || s.Len() != 2 {
		t.Errorf("Has(go) = %t, Has(c) = %t, Len = %d, want true, false, 2", s.Has("go"), s.Has("c"), s.Len())
	}
}

func TestUnion(t *testing.T) {
	var a, b Set[int]
	a.Add(1, 2)
	b.Add(2, 3)
	if u := Union(&a, &b); u.Len() != 3 || !u.Has(1) || !u.Has(3) {
		t.Errorf("Union has %d elements, want 1, 2 and 3", u.Len())
	}
	if a.Len() != 2 {
		t.Error("Union changed its input")
	}
}
