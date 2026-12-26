// stringer: Teach fmt your types (one possible solution)

package stringer

import "fmt"

// Clock prints as 07:05.
type Clock struct{ Hour, Minute int }

// Suit prints as ♣, ♦, ♥ or ♠; an invalid value such as 9 prints as Suit(9).
type Suit int

const (
	Clubs Suit = iota
	Diamonds
	Hearts
	Spades
)

func (c Clock) String() string { return fmt.Sprintf("%02d:%02d", c.Hour, c.Minute) }

func (s Suit) String() string {
	names := [...]string{"♣", "♦", "♥", "♠"}
	if s < 0 || int(s) >= len(names) {
		return fmt.Sprintf("Suit(%d)", int(s)) // int(s) avoids endless recursion
	}
	return names[s]
}
