// exported: Capital letters matter
//
// Package coffee is a separate package, used by ../exported.go.
//
// YOUR TASK (part 2): the outside world can't see these names yet. Change
// what has to be visible, and only that. The price stays private.
//
// Check it:  go run . check exported
// Stuck?     go run . hint exported

package coffee

const price = 3

type Order struct {
	strong bool
	Cups   int
}

func brew(o Order) (drink string, cost int) {
	drink = "coffee"
	if o.strong {
		drink = "strong coffee"
	}
	return drink, o.Cups * price
}
