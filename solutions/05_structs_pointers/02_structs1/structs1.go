// structs1: Order up! (one possible solution)

package structs1

type Item struct {
	Name     string
	Price    int // cents
	Quantity int
}

type Order struct {
	Customer string
	Items    []Item
}

// Total returns what the order costs, in cents.
func Total(o Order) int {
	sum := 0
	for _, it := range o.Items {
		sum += it.Price * it.Quantity
	}
	return sum
}
