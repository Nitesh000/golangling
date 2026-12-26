package funcvalues

import "testing"

func double(n int) int { return n * 2 }
func inc(n int) int    { return n + 1 }

func TestRepeat(t *testing.T) {
	if got := Repeat(double, 3, 1); got != 8 {
		t.Errorf("Repeat(double, 3, 1) = %d, want 8", got)
	}
	if got := Repeat(inc, 0, 7); got != 7 {
		t.Errorf("Repeat(inc, 0, 7) = %d, want 7", got)
	}
}

func TestCompose(t *testing.T) {
	f := Compose(double, inc)
	if f == nil {
		t.Fatal("Compose returned nil, want a function")
	}
	if got := f(5); got != 11 {
		t.Errorf("double then inc of 5 = %d, want 11 (12 means the order is swapped)", got)
	}
}
