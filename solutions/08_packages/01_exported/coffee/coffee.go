// exported: Capital letters matter (one possible solution)

package coffee

const price = 3

type Order struct {
	Strong bool
	Cups   int
}

// Brew returns what you get and what it costs.
func Brew(o Order) (drink string, cost int) {
	drink = "coffee"
	if o.Strong {
		drink = "strong coffee"
	}
	return drink, o.Cups * price
}
