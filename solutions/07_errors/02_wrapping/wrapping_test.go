package wrapping

import (
	"errors"
	"testing"
)

func TestGreeting(t *testing.T) {
	if got, err := Greeting(1); got != "Hello, ada!" || err != nil {
		t.Errorf("Greeting(1) = %q, %v", got, err)
	}
	_, err := Greeting(7)
	if err == nil {
		t.Fatal("Greeting(7) returned no error")
	}
	if want := "greeting: user 7: not found"; err.Error() != want {
		t.Errorf("error text %q, want %q", err, want)
	}
	if !errors.Is(err, ErrNotFound) {
		t.Error("errors.Is(err, ErrNotFound) is false: the original error got lost on the way")
	}
	if _, err := Greeting(2); !errors.Is(err, ErrForbidden) {
		t.Errorf("Greeting(2) error = %v, want one wrapping ErrForbidden", err)
	}
}

func TestStatusFor(t *testing.T) {
	_, notFound := Greeting(7)
	_, forbidden := Greeting(2)
	for _, tt := range []struct {
		err  error
		want int
	}{{nil, 200}, {notFound, 404}, {forbidden, 403}, {errors.New("disk on fire"), 500}} {
		if got := StatusFor(tt.err); got != tt.want {
			t.Errorf("StatusFor(%v) = %d, want %d", tt.err, got, tt.want)
		}
	}
}
