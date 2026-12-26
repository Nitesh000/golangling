// observability: Your own monitoring (one possible solution)

package observability

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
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

	mu    sync.Mutex
	spans []Span
	logs  []Log
}

// AddSpan and AddLog are called by many services at the same time, in any order.
func (c *Collector) AddSpan(s Span) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.spans = append(c.spans, s)
}

func (c *Collector) AddLog(l Log) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.logs = append(c.logs, l)
}

// Summary describes the requests (spans without a parent) to a service that ended
// within the window before now. The percentiles are zero if there were none.
func (c *Collector) Summary(service string, window time.Duration) Summary {
	c.mu.Lock()
	defer c.mu.Unlock()
	since := c.Now().Add(-window)
	var sum Summary
	var took []time.Duration
	for _, s := range c.spans {
		if s.Parent != "" || s.Service != service || !s.End.After(since) {
			continue
		}
		sum.Requests++
		if s.Failed {
			sum.Errors++
		}
		took = append(took, s.End.Sub(s.Start))
	}
	slices.Sort(took)
	sum.P50, sum.P99 = percentile(took, 50), percentile(took, 99)
	return sum
}

// Alert reports whether a service uses up its error budget at least 10 times as fast as
// allowed. slo is the promised share of good requests in permille: 999 means 99.9
// percent. With less than 20 requests in the window there is never an alert.
func (c *Collector) Alert(service string, window time.Duration, slo int) bool {
	s := c.Summary(service, window)
	// errors/requests >= 10 * (1000-slo)/1000, without divisions
	return s.Requests >= 20 && s.Errors > 0 && s.Errors*1000 >= 10*(1000-slo)*s.Requests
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
	c.mu.Lock()
	defer c.mu.Unlock()
	known := map[string]bool{}
	var spans []Span
	for _, s := range c.spans {
		if s.Trace == id {
			known[s.ID] = true
			spans = append(spans, s)
		}
	}
	sort.SliceStable(spans, func(i, j int) bool { return spans[i].Start.Before(spans[j].Start) })
	children := map[string][]Span{}
	for _, s := range spans {
		parent := s.Parent
		if !known[parent] {
			parent = ""
		}
		children[parent] = append(children[parent], s)
	}
	logs := map[string][]string{}
	for _, l := range c.logs {
		if l.Trace == id {
			logs[l.Span] = append(logs[l.Span], l.Text)
		}
	}
	var b strings.Builder
	var draw func(parent string, depth int)
	draw = func(parent string, depth int) {
		indent := strings.Repeat("  ", depth)
		for _, s := range children[parent] {
			failed := ""
			if s.Failed {
				failed = " FAILED"
			}
			fmt.Fprintf(&b, "%s%s: %s %v%s\n", indent, s.Service, s.Name, s.End.Sub(s.Start), failed)
			for _, text := range logs[s.ID] {
				fmt.Fprintf(&b, "%s  > %s\n", indent, text)
			}
			draw(s.ID, depth+1)
		}
	}
	draw("", 0)
	return b.String()
}

// percentile returns the value at the nearest rank of a sorted slice.
func percentile(sorted []time.Duration, p int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	return sorted[(p*len(sorted)+99)/100-1]
}
