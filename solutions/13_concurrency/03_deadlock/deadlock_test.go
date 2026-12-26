package deadlock

import (
	"errors"
	"testing"
	"time"
)

func within(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("%s hangs forever", what)
	}
}

func TestFirstError(t *testing.T) {
	boom := errors.New("boom")
	ok := func() error { return nil }
	bad := func() error { return boom }
	within(t, "FirstError", func() {
		if err := FirstError([]func() error{ok, bad, ok}); !errors.Is(err, boom) {
			t.Errorf("FirstError = %v, want boom", err)
		}
		if err := FirstError([]func() error{ok, ok}); err != nil {
			t.Errorf("FirstError = %v, want nil", err)
		}
	})
}

func TestMerge(t *testing.T) {
	source := func(vals ...int) <-chan int {
		ch := make(chan int)
		go func() {
			defer close(ch)
			for _, v := range vals {
				ch <- v
			}
		}()
		return ch
	}
	within(t, "Merge", func() {
		sum := 0
		for v := range Merge(source(1, 2, 3), source(10, 20), source()) {
			sum += v
		}
		if sum != 36 {
			t.Errorf("sum of the merged values = %d, want 36", sum)
		}
	})
}
