package multireturn

import "testing"

func TestDivide(t *testing.T) {
	if q, r, ok := Divide(7, 2); q != 3 || r != 1 || !ok {
		t.Errorf("Divide(7, 2) = %d, %d, %t, want 3, 1, true", q, r, ok)
	}
	if q, r, ok := Divide(7, 0); q != 0 || r != 0 || ok {
		t.Errorf("Divide(7, 0) = %d, %d, %t, want 0, 0, false", q, r, ok)
	}
}

func TestIsEven(t *testing.T) {
	if !IsEven(10) || IsEven(7) {
		t.Errorf("IsEven(10) = %t, IsEven(7) = %t, want true, false", IsEven(10), IsEven(7))
	}
}
