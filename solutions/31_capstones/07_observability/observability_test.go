package observability

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var noon = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func at(ms int) time.Time { return noon.Add(time.Duration(ms) * time.Millisecond) }

func collector() *Collector {
	return &Collector{Now: func() time.Time { return noon.Add(time.Minute) }}
}

func request(c *Collector, i, ms int, failed bool) {
	c.AddSpan(Span{Trace: fmt.Sprint("t", i), ID: "root", Service: "shop", Name: "GET /", Start: noon, End: at(ms), Failed: failed})
}

func TestSummary(t *testing.T) {
	c := collector()
	for i := range 98 {
		request(c, i, 10, i < 3)
	}
	request(c, 98, 5000, false)
	request(c, 99, 5000, false)
	c.AddSpan(Span{Trace: "t0", ID: "x", Parent: "root", Service: "shop", Start: noon, End: at(9000)}) // part of a request
	c.AddSpan(Span{Trace: "old", ID: "root", Service: "shop", Start: noon.Add(-time.Hour), End: noon.Add(-time.Hour)})
	c.AddSpan(Span{Trace: "b", ID: "root", Service: "blog", Start: noon, End: at(1), Failed: true})
	assert.Equal(t, Summary{100, 3, 10 * time.Millisecond, 5 * time.Second}, c.Summary("shop", 5*time.Minute))
	assert.Equal(t, Summary{1, 1, time.Millisecond, time.Millisecond}, c.Summary("blog", 5*time.Minute))
	assert.Zero(t, c.Summary("nobody", time.Hour))
}

func TestAlert(t *testing.T) {
	c := collector()
	for i := range 19 {
		request(c, i, 10, true)
	}
	assert.False(t, c.Alert("shop", time.Hour, 999), "19 requests are too few to wake somebody up")
	c = collector()
	for i := range 1000 {
		request(c, i, 10, i < 9)
	}
	assert.False(t, c.Alert("shop", time.Hour, 999), "0.9 percent errors: 9 times the budget")
	request(c, 1000, 10, true)
	request(c, 1001, 10, true)
	assert.True(t, c.Alert("shop", time.Hour, 999), "1.1 percent errors: 11 times the budget")
	assert.False(t, c.Alert("shop", time.Hour, 990), "for a promise of 99 percent this is fine")
}

func TestTrace(t *testing.T) {
	c := collector()
	c.AddLog(Log{"t1", "2", "connection refused"}) // logs can be faster than spans
	c.AddSpan(Span{"t1", "3", "1", "price", "get", at(90), at(110), false})
	c.AddSpan(Span{"t1", "2", "1", "stock", "check", at(5), at(85), true})
	c.AddSpan(Span{"t1", "4", "2", "db", "query", at(10), at(20), false})
	c.AddSpan(Span{"t1", "1", "", "shop", "GET /cart", at(0), at(120), false})
	c.AddSpan(Span{"t1", "9", "lost", "mail", "send", at(200), at(210), false})
	c.AddSpan(Span{"t2", "1", "", "shop", "GET /", at(0), at(1), false})
	c.AddLog(Log{"t1", "2", "giving up"})
	c.AddLog(Log{"t2", "1", "another request"})
	assert.Equal(t, `shop: GET /cart 120ms
  stock: check 80ms FAILED
    > connection refused
    > giving up
    db: query 10ms
  price: get 20ms
mail: send 10ms
`, c.Trace("t1"))
	assert.Empty(t, c.Trace("t3"))
}

func TestManyServices(t *testing.T) {
	c := collector()
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() { request(c, i, 10, false) })
		wg.Go(func() { c.AddLog(Log{"t1", "root", "x"}); c.Trace("t1"); c.Summary("shop", time.Hour) })
	}
	wg.Wait()
	assert.Equal(t, 20, c.Summary("shop", time.Hour).Requests)
}
