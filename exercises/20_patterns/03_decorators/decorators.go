// decorators: Decorators: add without touching
//
// Caching, metrics, fallbacks: don't mix them into your business code. Wrap
// each one around it, like the layers of an onion.
//
// YOUR TASK: write three decorators for Rates. Each returns something that is
// again a Rates, so they can be combined freely.
//
// Check it:  go run . check decorators
// Stuck?     go run . hint decorators

package decorators

import (
	"time"
)

type Rates interface {
	Rate(currency string) (float64, error)
}

// RatesFunc turns a function into a Rates, like http.HandlerFunc does for
// handlers.
type RatesFunc func(currency string) (float64, error)

func (f RatesFunc) Rate(currency string) (float64, error) { return f(currency) }

type Stats struct{ Calls, Failures int }

// WithStats counts calls and failures.
func WithStats(next Rates, st *Stats) Rates {
	// TODO
	return next
}

// WithCache remembers successful answers for ttl. now tells the time.
func WithCache(next Rates, ttl time.Duration, now func() time.Time) Rates {
	// TODO
	return next
}

// WithFallback asks second when first fails. If both fail, the error contains
// both errors.
func WithFallback(first, second Rates) Rates {
	// TODO
	return first
}
