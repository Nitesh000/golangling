package typeswitch

import "testing"

func TestDescribe(t *testing.T) {
	tests := []struct {
		in   any
		want string
	}{
		{nil, "nothing"},
		{42, "number 42"},
		{"hi", "text of length 2"},
		{true, "yes"},
		{false, "no"},
		{[]any{1, "a"}, "list of 2: number 1, text of length 1"},
		{[]any{[]any{true}}, "list of 1: list of 1: yes"},
		{2.5, "unknown (float64)"},
	}
	for _, tt := range tests {
		if got := Describe(tt.in); got != tt.want {
			t.Errorf("Describe(%#v)\n got %q\nwant %q", tt.in, got, tt.want)
		}
	}
}
