// load_balancer: Load balancer with health checks
//
// Final capstone! You are about to build a small nginx: a server that spreads
// requests over several others and works around the broken ones.
//
// YOUR TASK:
//
//	New       takes the backends' URLs. All start out healthy.
//	ServeHTTP sends requests to the healthy backends in turn (round robin).
//	          If a backend can't be reached, it is marked as unhealthy. GET and
//	          HEAD then go to the next healthy one; other methods get 502.
//	          Without any healthy backend the answer is 503.
//	          Backends see the client's address in X-Forwarded-For.
//	CheckNow  asks every backend for GET /healthz, all at the same time, and
//	          updates its state: only status 200 is healthy.
//	Run       calls CheckNow every interval until ctx ends.
//
// Congratulations on getting here. Take your time, and enjoy it!
//
// Check it:  go run . check load_balancer
// Stuck?     go run . hint load_balancer

package loadbalancer

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

type Balancer struct {
	// TODO
}

func New(targets ...*url.URL) *Balancer {
	// TODO
	return &Balancer{}
}

func (b *Balancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// TODO
}

func (b *Balancer) CheckNow(ctx context.Context) {
	// TODO
}

func (b *Balancer) Run(ctx context.Context, interval time.Duration) {
	// TODO
}
