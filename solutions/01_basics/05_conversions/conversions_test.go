package conversions

import "testing"

func TestAverage(t *testing.T) {
	if got := Average(7, 2); got != 3.5 {
		t.Errorf("Average(7, 2) = %v, want 3.5 (are the decimals cut off before the conversion?)", got)
	}
	if got := Average(10, 5); got != 2 {
		t.Errorf("Average(10, 5) = %v, want 2", got)
	}
}

func TestLabel(t *testing.T) {
	if got := Label(101); got != "Room 101" {
		t.Errorf("Label(101) = %q, want %q", got, "Room 101")
	}
}
