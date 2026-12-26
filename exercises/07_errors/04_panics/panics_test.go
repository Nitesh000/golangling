package panics

import (
	"errors"
	"strings"
	"testing"
)

func TestSafely(t *testing.T) {
	ran := false
	if err := Safely(func() { ran = true }); err != nil || !ran {
		t.Errorf("no panic: err = %v, ran = %t, want nil and true", err, ran)
	}
	err := Safely(func() { panic("out of coffee") })
	if err == nil || err.Error() != "panic: out of coffee" {
		t.Errorf("err = %v, want %q", err, "panic: out of coffee")
	}
	err = Safely(func() {
		var s []int
		_ = s[len(s)+3]
	})
	if err == nil || !strings.Contains(err.Error(), "index out of range") {
		t.Errorf("err = %v, want it to mention the index", err)
	}
}

func TestSafelyKeepsErrors(t *testing.T) {
	boom := errors.New("boom")
	if err := Safely(func() { panic(boom) }); !errors.Is(err, boom) {
		t.Errorf("errors.Is(%v, boom) is false, want true", err)
	}
}
