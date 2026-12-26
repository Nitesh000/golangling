// stringer: Teach fmt your types
//
// The most famous interface has one method:
//
//	type Stringer interface { String() string }
//
// If your type has it, Println, %v and %s use it.
//
// YOUR TASK: give both types a String method.
//
// Check it:  go run . check stringer
// Stuck?     go run . hint stringer

package stringer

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

// TODO: add the methods.
