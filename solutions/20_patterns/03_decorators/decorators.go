// decorators: Decorators: add without touching (one possible solution)

package decorators

import (
	"errors"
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
	return RatesFunc(func(currency string) (float64, error) {
		st.Calls++
		rate, err := next.Rate(currency)
		if err != nil {
			st.Failures++
		}
		return rate, err
	})
}

// WithCache remembers successful answers for ttl. now tells the time.
func WithCache(next Rates, ttl time.Duration, now func() time.Time) Rates {
	type entry struct {
		rate   float64
		loaded time.Time
	}
	cache := map[string]entry{}
	return RatesFunc(func(currency string) (float64, error) {
		if e, ok := cache[currency]; ok && now().Sub(e.loaded) < ttl {
			return e.rate, nil
		}
		rate, err := next.Rate(currency)
		if err != nil {
			return 0, err
		}
		cache[currency] = entry{rate, now()}
		return rate, nil
	})
}

// WithFallback asks second when first fails. If both fail, the error contains
// both errors.
func WithFallback(first, second Rates) Rates {
	return RatesFunc(func(currency string) (float64, error) {
		rate, err1 := first.Rate(currency)
		if err1 == nil {
			return rate, nil
		}
		rate, err2 := second.Rate(currency)
		if err2 == nil {
			return rate, nil
		}
		return 0, errors.Join(err1, err2)
	})
}
