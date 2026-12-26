// domain_model: An order that can't be wrong (one possible solution)

package domainmodel

import (
	"errors"
	"slices"
)

var (
	ErrCurrency = errors.New("different currencies")
	ErrQuantity = errors.New("quantity must be positive")
	ErrTooMuch  = errors.New("an order is limited to 1000.00")
	ErrEmpty    = errors.New("the order is empty")
	ErrPlaced   = errors.New("the order was already placed")
)

// Money is a value object. The zero value has no currency, and fits every one.
type Money struct {
	cents    int64
	currency string
}

func NewMoney(cents int64, currency string) Money { return Money{cents, currency} }

func (m Money) Cents() int64 { return m.cents }

// Add returns the sum, or ErrCurrency. The zero Money can be added to any other.
func (m Money) Add(o Money) (Money, error) {
	switch {
	case m == Money{}:
		return o, nil
	case o == Money{}:
		return m, nil
	case m.currency != o.currency:
		return Money{}, ErrCurrency
	}
	return Money{m.cents + o.cents, m.currency}, nil
}

type Line struct {
	Product  string
	Quantity int
	Price    Money // for one
}

const limit = 1000_00 // cents

// Order is the aggregate.
type Order struct {
	lines  []Line
	total  Money
	placed bool
}

// AddLine adds a product. Adding the same product again at the same price raises the
// quantity of its line. It returns
//
//   - ErrPlaced if the order was placed already
//   - ErrQuantity if the quantity isn't positive
//   - ErrCurrency if the price has another currency than the others
//   - ErrTooMuch if the total would be more than 1000.00
//
// and in these cases changes nothing.
func (o *Order) AddLine(product string, quantity int, price Money) error {
	if o.placed {
		return ErrPlaced
	}
	if quantity <= 0 {
		return ErrQuantity
	}
	total, err := o.total.Add(Money{price.cents * int64(quantity), price.currency})
	if err != nil {
		return err
	}
	if total.cents > limit {
		return ErrTooMuch
	}
	o.total = total
	for i := range o.lines {
		if l := &o.lines[i]; l.Product == product && l.Price == price {
			l.Quantity += quantity
			return nil
		}
	}
	o.lines = append(o.lines, Line{product, quantity, price})
	return nil
}

// Place completes the order. An empty one can't be placed (ErrEmpty), and none
// twice (ErrPlaced).
func (o *Order) Place() error {
	if o.placed {
		return ErrPlaced
	}
	if len(o.lines) == 0 {
		return ErrEmpty
	}
	o.placed = true
	return nil
}

func (o *Order) Total() Money { return o.total }

// Lines returns the lines. Changing them doesn't change the order.
func (o *Order) Lines() []Line {
	return slices.Clone(o.lines)
}
