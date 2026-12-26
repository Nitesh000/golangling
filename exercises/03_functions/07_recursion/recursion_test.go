package recursion

import (
	"testing"
	"time"
)

func TestSmall(t *testing.T) {
	for n, want := range map[int]int{0: 1, 1: 1, 2: 2, 3: 3, 4: 5, 10: 89} {
		if got := Ways(n); got != want {
			t.Fatalf("Ways(%d) = %d, want %d", n, got, want)
		}
	}
}

func TestBig(t *testing.T) {
	if t.Failed() || Ways(4) != 5 {
		t.Skip("get the small ones right first")
	}
	done := make(chan int, 1)
	go func() { done <- Ways(80) }()
	select {
	case got := <-done:
		if got != 37889062373143906 {
			t.Errorf("Ways(80) = %d, want 37889062373143906", got)
		}
	case <-time.After(2 * time.Second):
		t.Error("Ways(80) takes too long: the same small results are computed over and over. How could you remember them?")
	}
}
