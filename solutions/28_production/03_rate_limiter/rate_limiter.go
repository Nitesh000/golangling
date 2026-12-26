// rate_limiter: Slow down, please (one possible solution)

package ratelimiter

import (
	"net"
	"net/http"
	"sync"

	"golang.org/x/time/rate"
)

func PerClient(perSecond float64, burst int) func(http.Handler) http.Handler {
	var mu sync.Mutex
	clients := map[string]*rate.Limiter{}

	allow := func(ip string) bool {
		mu.Lock()
		defer mu.Unlock()
		lim, ok := clients[ip]
		if !ok {
			lim = rate.NewLimiter(rate.Limit(perSecond), burst)
			clients[ip] = lim
		}
		return lim.Allow()
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}
			if !allow(ip) {
				w.Header().Set("Retry-After", "1")
				http.Error(w, "too many requests", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
