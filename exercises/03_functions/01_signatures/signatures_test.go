package signatures

import "testing"

func TestFunctions(t *testing.T) {
	if got := Double(21); got != 42 {
		t.Errorf("Double(21) = %d, want 42", got)
	}
	if got := Area(3, 4); got != 12 {
		t.Errorf("Area(3, 4) = %d, want 12", got)
	}
	if got := Greet("Ada"); got != "Hi, Ada" {
		t.Errorf("Greet(\"Ada\") = %q, want %q", got, "Hi, Ada")
	}
}
