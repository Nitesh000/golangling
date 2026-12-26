package switches

import "testing"

func TestAction(t *testing.T) {
	tests := map[string]string{"red": "stop", "yellow": "slow down", "green": "go", "blinking green": "go", "purple": "be careful"}
	for light, want := range tests {
		if got := Action(light); got != want {
			t.Errorf("Action(%q) = %q, want %q", light, got, want)
		}
	}
}

func TestSeason(t *testing.T) {
	want := []string{"unknown", "winter", "winter", "spring", "spring", "spring", "summer", "summer", "summer", "autumn", "autumn", "autumn", "winter", "unknown"}
	for month, w := range want {
		if got := Season(month); got != w {
			t.Errorf("Season(%d) = %q, want %q", month, got, w)
		}
	}
}
