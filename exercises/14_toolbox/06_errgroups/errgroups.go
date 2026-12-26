// errgroups: errgroup: goroutines that can fail
//
// The most useful package that isn't in the standard library: errgroup starts
// goroutines, collects the first error, and tells the others to stop.
//
// YOUR TASK: FetchAll fetches all URLs with at most limit requests at a time.
// Results come in the order of the urls. On the first error it cancels the
// rest and returns nil and that error.
//
// Check it:  go run . check errgroups
// Stuck?     go run . hint errgroups

package errgroups

import "context"

type Fetch func(ctx context.Context, url string) (string, error)

func FetchAll(ctx context.Context, urls []string, limit int, fetch Fetch) ([]string, error) {
	// TODO
	return nil, nil
}
