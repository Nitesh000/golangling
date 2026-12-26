package pubsub

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func collect(ch <-chan string) (out []string, closed bool) {
	for {
		select {
		case m, ok := <-ch:
			if !ok {
				return out, true
			}
			out = append(out, m)
		default:
			return out, false
		}
	}
}

func TestDelivery(t *testing.T) {
	h := NewHub()
	a, cancelA := h.Subscribe()
	b, _ := h.Subscribe()
	if a == nil || b == nil {
		t.Fatal("Subscribe returned a nil channel")
	}
	h.Publish("one")
	cancelA()
	cancelA() // harmless
	h.Publish("two")
	if got, closed := collect(a); fmt.Sprint(got) != "[one]" || !closed {
		t.Errorf("a received %v, closed = %t, want [one] and closed", got, closed)
	}
	if got, closed := collect(b); fmt.Sprint(got) != "[one two]" || closed {
		t.Errorf("b received %v, closed = %t, want [one two] and still open", got, closed)
	}
	h.Close()
	if _, closed := collect(b); !closed {
		t.Error("b is still open after Close")
	}
}

func TestSlowSubscriber(t *testing.T) {
	h := NewHub()
	slow, cancel := h.Subscribe()
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 100 {
			h.Publish(fmt.Sprint(i))
		}
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Publish waits for a subscriber that doesn't read")
	}
	if got, _ := collect(slow); len(got) != 8 {
		t.Errorf("the slow subscriber has %d messages waiting, want 8", len(got))
	}
}

func TestChaos(t *testing.T) {
	h := NewHub()
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			ch, cancel := h.Subscribe()
			h.Publish("x")
			collect(ch)
			cancel()
		})
	}
	wg.Go(h.Close)
	wg.Wait()
}
