package aggregator

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errDown = errors.New("service is down")

type fake struct {
	delay atomic.Int64
	down  atomic.Bool
}

func (f *fake) service(name string, required bool) Service {
	return Service{name, required, func(_ context.Context, product string) (string, error) {
		time.Sleep(time.Duration(f.delay.Load())) // ignores ctx, as many clients do
		if f.down.Load() {
			return "", errDown
		}
		return name + " of " + product, nil
	}}
}

func setup() (g *Gateway, price, reviews *fake) {
	price, reviews = &fake{}, &fake{}
	price.delay.Store(int64(100 * time.Millisecond))
	reviews.delay.Store(int64(100 * time.Millisecond))
	return &Gateway{Timeout: time.Second, Services: []Service{price.service("price", true), reviews.service("reviews", false)}}, price, reviews
}

func TestAllUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g, _, _ := setup()
		start := time.Now()
		page, err := g.Page(t.Context(), "lamp")
		require.NoError(t, err)
		assert.Equal(t, map[string]Part{"price": {"price of lamp", false}, "reviews": {"reviews of lamp", false}}, page)
		assert.Equal(t, 100*time.Millisecond, time.Since(start), "all services at the same time")
	})
}

func TestOptionalDown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g, _, reviews := setup()
		reviews.down.Store(true)
		page, err := g.Page(t.Context(), "lamp")
		require.NoError(t, err, "a page without reviews is better than no page")
		assert.Equal(t, map[string]Part{"price": {"price of lamp", false}}, page)
	})
}

func TestRequiredDown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g, price, _ := setup()
		price.down.Store(true)
		_, err := g.Page(t.Context(), "lamp")
		assert.ErrorIs(t, err, errDown)
		assert.ErrorContains(t, err, "price")

		price.down.Store(false)
		_, err = g.Page(t.Context(), "lamp")
		require.NoError(t, err)
		price.down.Store(true)
		page, err := g.Page(t.Context(), "lamp")
		require.NoError(t, err, "the last price is better than nothing")
		assert.Equal(t, Part{"price of lamp", true}, page["price"])
		_, err = g.Page(t.Context(), "shovel")
		assert.Error(t, err, "nobody has asked for the price of a shovel yet")
	})
}

func TestSlowService(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g, _, reviews := setup()
		reviews.delay.Store(int64(time.Minute))
		start := time.Now()
		page, err := g.Page(t.Context(), "lamp")
		require.NoError(t, err)
		assert.Equal(t, time.Second, time.Since(start), "the timeout is one second")
		assert.Contains(t, page, "price")
		assert.NotContains(t, page, "reviews")
		time.Sleep(2 * time.Minute) // the late answer must not block a goroutine for ever
	})
}

func TestManyVisitors(t *testing.T) {
	g, price, reviews := setup()
	price.delay.Store(0)
	reviews.delay.Store(0)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { g.Page(t.Context(), "lamp") })
	}
	wg.Wait()
}
