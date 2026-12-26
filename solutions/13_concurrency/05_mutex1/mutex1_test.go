package mutex1

import (
	"sync"
	"testing"
)

func TestResultsIsACopy(t *testing.T) {
	b := New()
	b.Vote("go")
	b.Results()["go"] = 999
	if got := b.Count("go"); got != 1 {
		t.Errorf("changing the result changed the ballot box: count = %d, want 1", got)
	}
}

func TestVoting(t *testing.T) {
	b := New()
	var wg sync.WaitGroup
	for i := range 1000 {
		wg.Go(func() {
			b.Vote([]string{"go", "rust"}[i%2])
			b.Count("go")
			for range b.Results() {
			}
		})
	}
	wg.Wait()
	if g, r := b.Count("go"), b.Count("rust"); g != 500 || r != 500 {
		t.Errorf("go %d, rust %d, want 500 each", g, r)
	}
}
