// retry_backoff: Try again, but politely (one possible solution)

package retry

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"
)

type permanent struct{ error }

func (p permanent) Unwrap() error { return p.error }

// Permanent marks an error that trying again won't fix. errors.Is still has to
// find err inside.
func Permanent(err error) error { return permanent{err} }

func Retry(ctx context.Context, attempts int, base, max time.Duration, f func() error) error {
	pause := base
	for i := 1; ; i++ {
		err := f()
		var p permanent
		if err == nil || i >= attempts || errors.As(err, &p) {
			return err
		}
		d := min(pause, max)
		select {
		case <-time.After(d/2 + rand.N(d/2+1)):
		case <-ctx.Done():
			return errors.Join(ctx.Err(), err)
		}
		pause = d * 2
	}
}
