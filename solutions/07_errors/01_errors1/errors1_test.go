package errors1

import (
	"strings"
	"testing"
)

func TestGood(t *testing.T) {
	for s, want := range map[string]int{"0": 0, "42": 42, "150": 150} {
		if got, err := ParseAge(s); got != want || err != nil {
			t.Errorf("ParseAge(%q) = %d, %v, want %d, nil", s, got, err, want)
		}
	}
}

func TestBad(t *testing.T) {
	for s, want := range map[string]string{"abc": "abc", "12x": "12x", "-1": "age can't be negative", "151": ""} {
		got, err := ParseAge(s)
		if err == nil {
			t.Errorf("ParseAge(%q) returned no error", s)
			continue
		}
		if !strings.Contains(err.Error(), want) {
			t.Errorf("ParseAge(%q) error is %q, it should contain %q", s, err, want)
		}
		if got != 0 {
			t.Errorf("ParseAge(%q) returned %d with the error, want 0", s, got)
		}
	}
}
