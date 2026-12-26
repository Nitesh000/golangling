// exactly_once: Bug hunt: charged twice (one possible solution)

package exactlyonce

import "sync"

type Payment struct {
	MessageID string
	Customer  string
	Amount    int
}

type Price struct {
	Product string
	Cents   int
	Version int // counts up with every change of this product's price
}

type Consumer struct {
	Charge func(customer string, amount int) error

	mu     sync.Mutex
	seen   map[string]bool
	prices map[string]Price
}

func New(charge func(string, int) error) *Consumer {
	return &Consumer{Charge: charge, seen: map[string]bool{}, prices: map[string]Price{}}
}

// Handle charges a customer, exactly once per message. If it returns an error, the
// broker sends the message again.
func (c *Consumer) Handle(p Payment) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.seen[p.MessageID] {
		return nil
	}
	if err := c.Charge(p.Customer, p.Amount); err != nil {
		return err
	}
	c.seen[p.MessageID] = true
	return nil
}

// SetPrice takes over a new price. Messages can arrive in any order.
func (c *Consumer) SetPrice(p Price) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if p.Version > c.prices[p.Product].Version {
		c.prices[p.Product] = p
	}
}

func (c *Consumer) Price(product string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.prices[product].Cents
}
