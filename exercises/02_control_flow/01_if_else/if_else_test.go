package ifelse

import "testing"

func TestDescribe(t *testing.T) {
	tests := map[int]string{-5: "too cold", 17: "too cold", 18: "just right", 22: "just right", 26: "just right", 27: "too hot"}
	for celsius, want := range tests {
		if got := Describe(celsius); got != want {
			t.Errorf("Describe(%d) = %q, want %q", celsius, got, want)
		}
	}
}
