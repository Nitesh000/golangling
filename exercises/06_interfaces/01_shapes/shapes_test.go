package shapes

import (
	"math"
	"testing"
)

func TestAreas(t *testing.T) {
	var s Shape = Square{Side: 3}
	if got := s.Area(); got != 9 {
		t.Errorf("area of a 3x3 square = %v, want 9", got)
	}
	s = Circle{Radius: 2}
	if got := s.Area(); math.Abs(got-12.566) > 0.01 {
		t.Errorf("area of a circle with radius 2 = %v, want about 12.566", got)
	}
}

func TestLargest(t *testing.T) {
	if got := Largest(Square{1}, Circle{5}, Square{3}); got != (Circle{5}) {
		t.Errorf("Largest = %v, want the circle", got)
	}
	if got := Largest(); got != nil {
		t.Errorf("Largest() = %v, want nil", got)
	}
}
