package runes

import "testing"

func TestLength(t *testing.T) {
	for s, want := range map[string]int{"go": 2, "héllo": 5, "世界": 2, "": 0} {
		if got := Length(s); got != want {
			t.Errorf("Length(%q) = %d, want %d", s, got, want)
		}
	}
}

func TestReverse(t *testing.T) {
	for s, want := range map[string]string{"abc": "cba", "héllo": "olléh", "世界!": "!界世"} {
		if got := Reverse(s); got != want {
			t.Errorf("Reverse(%q) = %q, want %q", s, got, want)
		}
	}
}

func TestInitials(t *testing.T) {
	for s, want := range map[string]string{"ada lovelace": "AL", "  Grace   Hopper ": "GH", "émile zola": "ÉZ"} {
		if got := Initials(s); got != want {
			t.Errorf("Initials(%q) = %q, want %q", s, got, want)
		}
	}
}
