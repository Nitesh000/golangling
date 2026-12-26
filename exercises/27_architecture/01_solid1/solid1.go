// solid1: SOLID, the Go way
//
// SOLID comes from the world of classes. In Go most of it becomes: small
// interfaces, defined where they are used, and functions as values.
//
// This Checkout wants a complete shop, although it only needs prices. And each new
// discount means changing its code.
//
// YOUR TASK: change it so that the tests compile. They show how it should be used.
// Move the three discounts out of Checkout, and don't let a total go below 0.
//
// Check it:  go run . check solid1
// Stuck?     go run . hint solid1

package solid1

import "fmt"

type Shop interface {
	Price(product string) (int, error)
	SetPrice(product string, price int) error
	Products() []string
	Restock(product string, n int) error
	Close() error
}

func Checkout(s Shop, basket []string, discount string) (int, error) {
	total := 0
	for _, p := range basket {
		price, err := s.Price(p)
		if err != nil {
			return 0, fmt.Errorf("price of %s: %w", p, err)
		}
		total += price
	}
	switch discount {
	case "":
	case "sale": // 20 percent off
		total -= total * 20 / 100
	case "coupon": // 500 off
		total -= 500
	default:
		return 0, fmt.Errorf("unknown discount %q", discount)
	}
	return total, nil
}
