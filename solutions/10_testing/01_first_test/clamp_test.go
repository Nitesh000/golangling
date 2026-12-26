// first_test: Your first test (one possible solution)

package firsttest

import "testing"

func TestClamp(t *testing.T) {
	if got := Clamp(5, 1, 10); got != 5 {
		t.Errorf("Clamp(5, 1, 10) = %d, want 5", got)
	}
	if got := Clamp(-3, 1, 10); got != 1 {
		t.Errorf("Clamp(-3, 1, 10) = %d, want 1", got)
	}
	if got := Clamp(99, 1, 10); got != 10 {
		t.Errorf("Clamp(99, 1, 10) = %d, want 10", got)
	}
}
