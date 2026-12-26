// health_probes: Are you alive? Are you ready?
//
// A platform like Kubernetes asks your program two questions, again and again:
//
//	/livez   Are you alive?  No -> the program is restarted.
//	/readyz  Are you ready?  No -> it gets no requests for now.
//
// Mixing them up is a famous way to turn a small problem into a big one.
//
// YOUR TASK: write both handlers.
//
// Check it:  go run . check health_probes
// Stuck?     go run . hint health_probes

package healthprobes

import (
	"context"
	"net/http"
	"time"
)

type Check func(ctx context.Context) error

type Health struct {
	Checks  map[string]Check
	Timeout time.Duration

	// TODO
}

// Live answers 200 as long as the program can answer at all.
func (h *Health) Live(w http.ResponseWriter, r *http.Request) {
	// TODO
	http.Error(w, "TODO", http.StatusNotImplemented)
}

// Ready answers 200 if all checks succeed within Timeout, otherwise 503. The body
// is JSON with the result per check: {"db":"ok","redis":"connection refused"}. A
// check that takes too long has the result "timeout".
func (h *Health) Ready(w http.ResponseWriter, r *http.Request) {
	// TODO
	http.Error(w, "TODO", http.StatusNotImplemented)
}

// Drain is called at the start of a shutdown. From then on the program isn't ready
// any more, but it is still alive.
func (h *Health) Drain() {
	// TODO
}
