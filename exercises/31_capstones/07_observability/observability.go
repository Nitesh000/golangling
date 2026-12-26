// observability: Your own monitoring
//
// Three kinds of signals tell you what a system is doing:
//
//	metrics   how many, how fast, how bad?   -> something is wrong
//	traces    where does the time go?        -> it is in the stock service
//	logs      what exactly happened there?   -> "connection refused"
//
// They are worth most if you can get from one to the next. So here everything has a
// trace id.
//
// An average hides pain: if 98 requests take 10 ms and 2 take 5 s, the average is
// harmless, and the 99th percentile is not.
//
// YOUR TASK: write the collector.
//
// Check it:  go run . check observability
// Stuck?     go run . hint observability

package observability

import (
	"time"
)

type Span struct {
	Trace, ID, Parent string // Parent is "" for the request itself
	Service, Name     string
	Start, End        time.Time
	Failed            bool
}

type Log struct {
	Trace, Span string
	Text        string
}

type Summary struct {
	Requests, Errors int
	P50, P99         time.Duration
}

type Collector struct {
	Now func() time.Time

	// TODO
}

// AddSpan and AddLog are called by many services at the same time, in any order.
func (c *Collector) AddSpan(s Span) {
	// TODO
}

func (c *Collector) AddLog(l Log) {
	// TODO
}

// Summary describes the requests (spans without a parent) to a service that ended
// within the window before now. The percentiles are zero if there were none.
func (c *Collector) Summary(service string, window time.Duration) Summary {
	// TODO
	return Summary{}
}

// Alert reports whether a service uses up its error budget at least 10 times as fast as
// allowed. slo is the promised share of good requests in permille: 999 means 99.9
// percent. With less than 20 requests in the window there is never an alert.
func (c *Collector) Alert(service string, window time.Duration, slo int) bool {
	// TODO
	return false
}

// Trace draws one request as a tree, with the logs below their span:
//
//	shop: GET /cart 120ms
//	  stock: check 80ms FAILED
//	    > connection refused
//	  price: get 20ms
//
// Children are sorted by their start. A span whose parent is unknown is drawn like a
// request. Logs keep the order in which they arrived. Each line ends with "\n".
func (c *Collector) Trace(id string) string {
	// TODO
	return ""
}
