package pointers1

import "testing"

func TestAddOne(t *testing.T) {
	n := 41
	AddOne(&n)
	if n != 42 {
		t.Errorf("after AddOne(&n), n = %d, want 42", n)
	}
}

func TestSwap(t *testing.T) {
	a, b := "tea", "coffee"
	Swap(&a, &b)
	if a != "coffee" || b != "tea" {
		t.Errorf("after Swap: a = %q, b = %q, want coffee and tea", a, b)
	}
}

func TestValueOr(t *testing.T) {
	n := 0
	if got := ValueOr(&n, 9); got != 0 {
		t.Errorf("ValueOr(pointer to 0, 9) = %d, want 0", got)
	}
	if got := ValueOr(nil, 9); got != 9 {
		t.Errorf("ValueOr(nil, 9) = %d, want 9", got)
	}
}
