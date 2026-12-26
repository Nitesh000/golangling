// constructors: Born ready (one possible solution)

package constructors

type Inventory struct {
	stock map[string]int
}

// NewInventory returns an empty inventory that is ready to use.
func NewInventory() *Inventory {
	return &Inventory{stock: map[string]int{}}
}

// Add puts n pieces of an item on the shelf. n below 1 is ignored.
func (inv *Inventory) Add(item string, n int) {
	if n < 1 {
		return
	}
	inv.stock[item] += n
}

// Take removes n pieces. If there aren't enough it returns false and changes
// nothing. An item whose stock reaches 0 disappears from the inventory.
func (inv *Inventory) Take(item string, n int) bool {
	if n < 1 || inv.stock[item] < n {
		return false
	}
	inv.stock[item] -= n
	if inv.stock[item] == 0 {
		delete(inv.stock, item)
	}
	return true
}

// Kinds is the number of different items in stock.
func (inv *Inventory) Kinds() int {
	return len(inv.stock)
}
