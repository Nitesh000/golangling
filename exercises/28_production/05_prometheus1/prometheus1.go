// prometheus1: Prometheus: measure it
//
// You can't fix what you can't see. Prometheus collects numbers from your
// services, Grafana draws them, and alerts wake you up when they look wrong.
//
// YOUR TASK: write a middleware with two metrics.
//
//	http_requests_total{route, code}         a counter
//	http_request_duration_seconds{route}     a histogram
//
// route is the pattern that matched, for example "GET /users/{id}", or
// "unmatched" if there was none.
//
// Check it:  go run . check prometheus1
// Stuck?     go run . hint prometheus1

package prometheus1

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
)

func Metrics(reg prometheus.Registerer, next *http.ServeMux) http.Handler {
	// TODO
	return next
}
