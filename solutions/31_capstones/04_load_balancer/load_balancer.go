// load_balancer: Load balancer with health checks (one possible solution)

package loadbalancer

import (
	"context"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
	"time"
)

type backend struct {
	target  *url.URL
	healthy atomic.Bool
	proxy   *httputil.ReverseProxy
}

type Balancer struct {
	backends []*backend
	turn     atomic.Uint64
	client   *http.Client // for health checks
}

func New(targets ...*url.URL) *Balancer {
	b := &Balancer{client: &http.Client{Timeout: 2 * time.Second}}
	for _, t := range targets {
		be := &backend{target: t}
		be.healthy.Store(true)
		be.proxy = &httputil.ReverseProxy{
			Rewrite: func(r *httputil.ProxyRequest) {
				r.SetURL(t)
				r.SetXForwarded()
			},
			// Called when no answer arrived, so nothing has been written yet.
			ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
				if r.Context().Err() != nil {
					return // the client left; that's not the backend's fault
				}
				be.healthy.Store(false)
				if r.Method == http.MethodGet || r.Method == http.MethodHead {
					b.ServeHTTP(w, r) // ends, because one more backend is out
					return
				}
				http.Error(w, "bad gateway", http.StatusBadGateway)
			},
		}
		b.backends = append(b.backends, be)
	}
	return b
}

// pick returns the next healthy backend, or nil.
func (b *Balancer) pick() *backend {
	n := uint64(len(b.backends))
	if n == 0 {
		return nil
	}
	start := b.turn.Add(1) - 1
	for i := range n {
		if be := b.backends[(start+i)%n]; be.healthy.Load() {
			return be
		}
	}
	return nil
}

func (b *Balancer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	be := b.pick()
	if be == nil {
		http.Error(w, "no backend available", http.StatusServiceUnavailable)
		return
	}
	be.proxy.ServeHTTP(w, r)
}

func (b *Balancer) CheckNow(ctx context.Context) {
	var wg sync.WaitGroup
	for _, be := range b.backends {
		wg.Go(func() { be.healthy.Store(b.check(ctx, be)) })
	}
	wg.Wait()
}

func (b *Balancer) check(ctx context.Context, be *backend) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, be.target.JoinPath("healthz").String(), nil)
	if err != nil {
		return false
	}
	resp, err := b.client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (b *Balancer) Run(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			b.CheckNow(ctx)
		}
	}
}
