package channels

import (
	"testing"
	"time"
)

func TestPipeline(t *testing.T) {
	gen := Generate(4)
	if gen == nil {
		t.Fatal("Generate returned a nil channel")
	}
	done := make(chan int, 1)
	go func() {
		sq := Square(gen)
		if sq == nil {
			done <- -1
			return
		}
		done <- Sum(sq)
	}()
	select {
	case got := <-done:
		if got != 14 {
			t.Errorf("0+1+4+9 = %d, want 14 (-1 means Square returned nil)", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the pipeline is stuck. Does every sender close its channel?")
	}
}
