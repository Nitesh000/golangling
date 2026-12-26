// exactly_once: Bug hunt: charged twice
//
// Message brokers like Kafka, NATS and SQS promise that a message arrives AT LEAST
// once. If your confirmation gets lost, it comes again. "Exactly once" exists only
// if the receiver takes care of it: handling a message twice must do no harm.
//
// This consumer charged some customers twice, didn't charge others at all, and now
// and then it goes back to an old price.
//
// YOUR TASK: repair Handle and SetPrice.
//
// Check it:  go run . check exactly_once
// Stuck?     go run . hint exactly_once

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
	known := c.seen[p.MessageID]
	c.seen[p.MessageID] = true
	c.mu.Unlock()
	if known {
		return nil
	}
	return c.Charge(p.Customer, p.Amount)
}

// SetPrice takes over a new price. Messages can arrive in any order.
func (c *Consumer) SetPrice(p Price) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.prices[p.Product] = p
}

func (c *Consumer) Price(product string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.prices[product].Cents
}
