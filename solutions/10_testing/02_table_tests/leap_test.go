// table_tests: Tables full of cases (one possible solution)

package tabletests

import "testing"

func TestIsLeap(t *testing.T) {
	tests := []struct {
		name string
		year int
		want bool
	}{
		{"normal year", 2023, false},
		{"even but not divisible by 4", 2022, false},
		{"fourth year", 2024, true},
		{"century", 1900, false},
		{"fourth century", 2000, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsLeap(tt.year); got != tt.want {
				t.Errorf("IsLeap(%d) = %t, want %t", tt.year, got, tt.want)
			}
		})
	}
}
