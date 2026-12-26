// table_tests: Tables full of cases
//
// Most Go tests look like this: a table of cases and one loop. Adding a case is
// adding a line, and t.Run gives each case its own name in the output.
//
//	tests := []struct {
//		name string
//		in   int
//		want int
//	}{
//		{"zero", 0, 0},
//		{"negative", -3, 3},
//	}
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) { ... })
//	}
//
// YOUR TASK: write a table test for IsLeap that catches all planted bugs.
//
// Check it:  go run . check table_tests
// Stuck?     go run . hint table_tests

package tabletests

import "testing"

func TestIsLeap(t *testing.T) {
	// TODO: this one case is not enough. Turn it into a table.
	if !IsLeap(2024) {
		t.Error("2024 is a leap year")
	}
}
