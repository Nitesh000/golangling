package variadic

import "testing"

func TestSum(t *testing.T) {
	if got := Sum(); got != 0 {
		t.Errorf("Sum() = %d, want 0", got)
	}
	if got := Sum(1, 2, 3, 4); got != 10 {
		t.Errorf("Sum(1, 2, 3, 4) = %d, want 10", got)
	}
}

func TestAverage(t *testing.T) {
	if got := Average(1, 2); got != 1.5 {
		t.Errorf("Average(1, 2) = %v, want 1.5", got)
	}
	if got := Average(); got != 0 {
		t.Errorf("Average() = %v, want 0 (watch out for dividing by zero)", got)
	}
}
