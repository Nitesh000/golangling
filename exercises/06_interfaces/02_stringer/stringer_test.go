package stringer

import (
	"fmt"
	"testing"
)

func TestClock(t *testing.T) {
	if got := fmt.Sprint(Clock{7, 5}); got != "07:05" {
		t.Errorf("Clock{7, 5} prints as %q, want %q", got, "07:05")
	}
}

func TestSuit(t *testing.T) {
	for s, want := range map[Suit]string{Clubs: "♣", Diamonds: "♦", Hearts: "♥", Spades: "♠", 9: "Suit(9)"} {
		if got := fmt.Sprint(s); got != want {
			t.Errorf("suit number %d prints as %q, want %q", int(s), got, want)
		}
	}
}
