// constructors: Born ready
//
// When a struct needs setup before it is usable, provide a function whose name
// starts with New. Keep the fields lowercase (private to the package) so that
// nobody can bypass your methods.
//
// YOUR TASK: complete the inventory.
//
// Check it:  go run . check constructors
// Stuck?     go run . hint constructors

package constructors

type Inventory struct {
	stock map[string]int
}

// NewInventory returns an empty inventory that is ready to use.
func NewInventory() *Inventory {
	// TODO
	return &Inventory{}
}

// Add puts n pieces of an item on the shelf. n below 1 is ignored.
func (inv *Inventory) Add(item string, n int) {
	// TODO
}

// Take removes n pieces. If there aren't enough it returns false and changes
// nothing. An item whose stock reaches 0 disappears from the inventory.
func (inv *Inventory) Take(item string, n int) bool {
	// TODO
	return false
}

// Kinds is the number of different items in stock.
func (inv *Inventory) Kinds() int {
	// TODO
	return 0
}
