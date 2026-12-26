// import_cycle: Bug hunt: the snake that bites itself (one possible solution)

package order

type Order struct{ Label string }

// New needs only the customer's name, so that is all it asks for.
func New(customer, item string) Order {
	return Order{Label: item + " for " + customer}
}
