// errgroups: errgroup: goroutines that can fail (one possible solution)

package errgroups

import (
	"context"

	"golang.org/x/sync/errgroup"
)

type Fetch func(ctx context.Context, url string) (string, error)

func FetchAll(ctx context.Context, urls []string, limit int, fetch Fetch) ([]string, error) {
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(limit)
	out := make([]string, len(urls))
	for i, url := range urls {
		g.Go(func() error {
			body, err := fetch(ctx, url)
			if err != nil {
				return err
			}
			out[i] = body
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return out, nil
}
