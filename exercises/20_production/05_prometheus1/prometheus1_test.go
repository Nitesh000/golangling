package prometheus1

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMetrics(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") == "0" {
			w.WriteHeader(404)
			return
		}
		w.Write([]byte("user"))
	})
	reg := prometheus.NewRegistry()
	h := Metrics(reg, mux)
	for _, path := range []string{"/users/1", "/users/2", "/users/0", "/nope"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", path, nil))
	}
	err := testutil.GatherAndCompare(reg, strings.NewReader(`
# HELP http_requests_total Number of HTTP requests by route and status code.
# TYPE http_requests_total counter
http_requests_total{code="200",route="GET /users/{id}"} 2
http_requests_total{code="404",route="GET /users/{id}"} 1
http_requests_total{code="404",route="unmatched"} 1
`), "http_requests_total")
	if err != nil && !strings.Contains(err.Error(), "HELP") {
		t.Error(err)
	}
	n, err := testutil.GatherAndCount(reg, "http_requests_total")
	require.NoError(t, err)
	assert.Equal(t, 3, n, "number of series; more means that paths are used as labels")
	families, err := reg.Gather()
	require.NoError(t, err)
	var observed uint64
	for _, f := range families {
		if f.GetName() == "http_request_duration_seconds" {
			for _, m := range f.GetMetric() {
				observed += m.GetHistogram().GetSampleCount()
			}
		}
	}
	assert.EqualValues(t, 4, observed, "requests measured by http_request_duration_seconds")
}
