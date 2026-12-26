// health_probes: Are you alive? Are you ready? (one possible solution)

package healthprobes

import (
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"
)

type Check func(ctx context.Context) error

type Health struct {
	Checks  map[string]Check
	Timeout time.Duration

	draining atomic.Bool
}

// Live answers 200 as long as the program can answer at all.
func (h *Health) Live(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// Ready answers 200 if all checks succeed within Timeout, otherwise 503. The body
// is JSON with the result per check: {"db":"ok","redis":"connection refused"}. A
// check that takes too long has the result "timeout".
func (h *Health) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.Timeout)
	defer cancel()
	results := map[string]chan error{}
	for name, check := range h.Checks {
		ch := make(chan error, 1) // a late check doesn't leak
		results[name] = ch
		go func() { ch <- check(ctx) }()
	}
	status := http.StatusOK
	body := map[string]string{}
	for name, ch := range results {
		body[name] = "ok"
		select {
		case err := <-ch:
			if err != nil {
				body[name] = err.Error()
				status = http.StatusServiceUnavailable
			}
		case <-ctx.Done():
			body[name] = "timeout"
			status = http.StatusServiceUnavailable
		}
	}
	if h.draining.Load() {
		status = http.StatusServiceUnavailable
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

// Drain is called at the start of a shutdown. From then on the program isn't ready
// any more, but it is still alive.
func (h *Health) Drain() {
	h.draining.Store(true)
}
