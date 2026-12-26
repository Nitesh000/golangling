package forloops

import "testing"

func TestSumTo(t *testing.T) {
	for n, want := range map[int]int{0: 0, 1: 1, 4: 10, 100: 5050} {
		if got := SumTo(n); got != want {
			t.Errorf("SumTo(%d) = %d, want %d", n, got, want)
		}
	}
}

func TestHalvings(t *testing.T) {
	for n, want := range map[int]int{1: 0, 2: 1, 8: 3, 9: 3, 1024: 10} {
		if got := Halvings(n); got != want {
			t.Errorf("Halvings(%d) = %d, want %d", n, got, want)
		}
	}
}
