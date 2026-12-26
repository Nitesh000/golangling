package select1

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// synctest runs a test in a bubble with its own clock: sleeping takes no real
// time, and the test fails if goroutines are left hanging at the end.

func TestReceive(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan string, 1)
		ch <- "hello"
		if v, err := Receive(ch, time.Second); v != "hello" || err != nil {
			t.Errorf("Receive = %q, %v, want hello", v, err)
		}
		start := time.Now()
		if _, err := Receive(ch, 5*time.Second); !errors.Is(err, ErrTimeout) {
			t.Errorf("err = %v, want ErrTimeout", err)
		}
		if d := time.Since(start); d != 5*time.Second {
			t.Errorf("gave up after %v, want 5s", d)
		}
	})
}

func TestTrySend(t *testing.T) {
	ch := make(chan string, 1)
	if !TrySend(ch, "a") {
		t.Error("there was room, but TrySend returned false")
	}
	if TrySend(ch, "b") {
		t.Error("the channel was full, but TrySend returned true")
	}
}

func TestFastest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		server := func(name string, d time.Duration) func() string {
			return func() string { time.Sleep(d); return name }
		}
		start := time.Now()
		got := Fastest(server("slow", 9*time.Second), server("quick", time.Second), server("lazy", time.Minute))
		if got != "quick" || time.Since(start) != time.Second {
			t.Errorf("Fastest = %q after %v, want quick after 1s", got, time.Since(start))
		}
		time.Sleep(time.Hour) // everybody should be gone by now
	})
}
