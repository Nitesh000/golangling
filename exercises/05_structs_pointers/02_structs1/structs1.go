// structs1: Order up!
//
// A struct bundles values that belong together:
//
//	type Point struct {
//		X, Y int
//	}
//	p := Point{X: 1, Y: 2}
//	p.X = 10
//
// YOUR TASK: define the two types so the tests compile, then write Total.
// Prices are whole cents: never use float64 for money!
//
// Check it:  go run . check structs1
// Stuck?     go run . hint structs1

package structs1

// TODO: Item has a Name (string), a Price in cents (int) and a Quantity (int).
type Item struct{}

// TODO: Order has a Customer (string) and Items (a slice of Item).
type Order struct{}

// Total returns what the order costs, in cents.
func Total(o Order) int {
	// TODO
	return 0
}
