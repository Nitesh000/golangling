package structs1

import "testing"

func TestTotal(t *testing.T) {
	order := Order{
		Customer: "Ada",
		Items: []Item{
			{Name: "Tea", Price: 250, Quantity: 2},
			{Name: "Scone", Price: 325, Quantity: 1},
		},
	}
	if got := Total(order); got != 825 {
		t.Errorf("Total = %d cents, want 825", got)
	}
	if got := Total(Order{}); got != 0 {
		t.Errorf("Total of an empty order = %d, want 0", got)
	}
}
