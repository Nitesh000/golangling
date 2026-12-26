// solid1: SOLID, the Go way (one possible solution)

package solid1

import "fmt"

// Prices is everything that Checkout needs to know about a shop.
type Prices interface {
	Price(product string) (int, error)
}

// Discount turns a total into a lower one.
type Discount func(total int) int

func Percent(p int) Discount { return func(total int) int { return total - total*p/100 } }

func Coupon(amount int) Discount { return func(total int) int { return total - amount } }

func Checkout(s Prices, basket []string, discounts ...Discount) (int, error) {
	total := 0
	for _, p := range basket {
		price, err := s.Price(p)
		if err != nil {
			return 0, fmt.Errorf("price of %s: %w", p, err)
		}
		total += price
	}
	for _, d := range discounts {
		total = max(0, d(total))
	}
	return total, nil
}
