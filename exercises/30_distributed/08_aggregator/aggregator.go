// aggregator: Checkpoint: one page, five services
//
// The product page of a shop needs the product, its price, the stock, reviews and
// recommendations, from five microservices. If each of them is up 99 percent of
// the time, all five are only up 95 percent of the time together. So a good page
// survives without its unimportant parts.
//
// YOUR TASK: write Page.
//
// Check it:  go run . check aggregator
// Stuck?     go run . hint aggregator

package aggregator

import (
	"context"
	"time"
)

type Service struct {
	Name     string
	Required bool // without it the page makes no sense
	Fetch    func(ctx context.Context, product string) (string, error)
}

type Part struct {
	Text  string
	Stale bool // from the cache, because the service didn't answer
}

type Gateway struct {
	Services []Service
	Timeout  time.Duration // for the page as a whole

	// TODO
}

// Page asks all services at the same time and returns the parts by name.
//
//   - If a service fails or doesn't answer in time, its last good answer for the
//     same product is used, marked as Stale.
//   - If there is none, an optional part is missing. A required one makes Page fail,
//     with an error that contains the name of the service.
//   - Page never takes much longer than Timeout, even if a service ignores ctx.
func (g *Gateway) Page(ctx context.Context, product string) (map[string]Part, error) {
	// TODO
	return nil, nil
}
