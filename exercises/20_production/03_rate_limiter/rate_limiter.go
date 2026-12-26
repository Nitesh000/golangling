// rate_limiter: Slow down, please
//
// One client with a buggy loop can take your whole service down. A token
// bucket allows short bursts, but limits the long-term rate.
//
// YOUR TASK: write the middleware with golang.org/x/time/rate. Each IP address
// may make perSecond requests, with bursts of up to burst. Others get status
// 429 with the header Retry-After: 1.
// (To keep it short we never forget clients. Real code removes old entries.)
//
// Check it:  go run . check rate_limiter
// Stuck?     go run . hint rate_limiter

package ratelimiter

import "net/http"

func PerClient(perSecond float64, burst int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		// TODO
		return next
	}
}
