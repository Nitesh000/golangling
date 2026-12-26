package breakcontinue

import "testing"

func TestTotal(t *testing.T) {
	if got := Total([]int{5, -2, 10}); got != 15 {
		t.Errorf("Total(5, -2, 10) = %d, want 15: the refund is skipped, the 10 still counts", got)
	}
	if got := Total([]int{5, 0, 100}); got != 5 {
		t.Errorf("Total(5, 0, 100) = %d, want 5: nothing counts after the 0", got)
	}
}

func TestFindSeat(t *testing.T) {
	plane := [][]bool{{false, false}, {false, true}, {true, true}}
	if r, c := FindSeat(plane); r != 1 || c != 1 {
		t.Errorf("FindSeat = %d, %d, want 1, 1 (the FIRST free seat)", r, c)
	}
	if r, c := FindSeat([][]bool{{false}}); r != -1 || c != -1 {
		t.Errorf("FindSeat on a full plane = %d, %d, want -1, -1", r, c)
	}
}
