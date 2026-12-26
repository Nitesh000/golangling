package lockorder

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// within fails the test if f takes too long. That is how you test for deadlocks.
func within(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: nothing moves any more, this is a deadlock", what)
	}
}

func TestBothDirections(t *testing.T) {
	ada, bob, cleo := NewAccount(1, 1000), NewAccount(2, 1000), NewAccount(3, 1000)
	within(t, "transfers in a circle", func() {
		var wg sync.WaitGroup
		for range 100 {
			wg.Go(func() { Transfer(ada, bob, 1) })
			wg.Go(func() { Transfer(bob, cleo, 1) })
			wg.Go(func() { Transfer(cleo, ada, 1) })
			wg.Go(func() { Transfer(bob, ada, 1) })
		}
		wg.Wait()
	})
	assert.Equal(t, 3000, ada.Balance()+bob.Balance()+cleo.Balance())
	assert.Equal(t, 1000, cleo.Balance())
}

func TestToYourself(t *testing.T) {
	ada := NewAccount(1, 100)
	within(t, "a transfer to the same account", func() {
		assert.NoError(t, Transfer(ada, ada, 50))
		assert.ErrorIs(t, Transfer(ada, ada, 500), ErrNoMoney)
	})
	assert.Equal(t, 100, ada.Balance())
}
