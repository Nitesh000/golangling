// aggregator: Checkpoint: one page, five services (one possible solution)

package aggregator

import (
	"context"
	"fmt"
	"sync"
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

	mu   sync.Mutex
	last map[string]string // the last good answers
}

// Page asks all services at the same time and returns the parts by name.
//
//   - If a service fails or doesn't answer in time, its last good answer for the
//     same product is used, marked as Stale.
//   - If there is none, an optional part is missing. A required one makes Page fail,
//     with an error that contains the name of the service.
//   - Page never takes much longer than Timeout, even if a service ignores ctx.
func (g *Gateway) Page(ctx context.Context, product string) (map[string]Part, error) {
	ctx, cancel := context.WithTimeout(ctx, g.Timeout)
	defer cancel()
	type answer struct {
		text string
		err  error
	}
	answers := make([]chan answer, len(g.Services))
	for i, s := range g.Services {
		ch := make(chan answer, 1)
		answers[i] = ch
		go func() {
			text, err := s.Fetch(ctx, product)
			ch <- answer{text, err}
		}()
	}
	page := map[string]Part{}
	for i, s := range g.Services {
		var a answer
		select {
		case a = <-answers[i]:
		case <-ctx.Done():
			select { // maybe it was just in time
			case a = <-answers[i]:
			default:
				a.err = ctx.Err()
			}
		}
		key := s.Name + "/" + product
		if a.err == nil {
			g.remember(key, a.text)
			page[s.Name] = Part{Text: a.text}
			continue
		}
		if text, ok := g.lastGood(key); ok {
			page[s.Name] = Part{Text: text, Stale: true}
		} else if s.Required {
			return nil, fmt.Errorf("%s: %w", s.Name, a.err)
		}
	}
	return page, nil
}

func (g *Gateway) remember(key, text string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.last == nil {
		g.last = map[string]string{}
	}
	g.last[key] = text
}

func (g *Gateway) lastGood(key string) (string, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	text, ok := g.last[key]
	return text, ok
}
