package openprofiler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

func TestPublic(t *testing.T) {
	h := Public()
	assert.Contains(t, get(h, "/").Body.String(), "Carrots")
	for _, p := range []string{"/debug/pprof/", "/debug/pprof/heap", "/debug/pprof/cmdline"} {
		assert.Equal(t, 404, get(h, p).Code, "customers can open %s", p)
	}
}

func TestAdmin(t *testing.T) {
	h := Admin()
	for _, p := range []string{"/debug/pprof/", "/debug/pprof/goroutine?debug=1", "/debug/pprof/heap", "/debug/pprof/cmdline", "/debug/pprof/symbol"} {
		assert.Equal(t, 200, get(h, p).Code, "admins need %s", p)
	}
	assert.Contains(t, get(h, "/debug/pprof/goroutine?debug=1").Body.String(), "goroutine profile")
	assert.Greater(t, get(h, "/debug/pprof/trace?seconds=0.01").Body.Len(), 16, "the trace is empty")
	assert.Equal(t, 404, get(h, "/").Code, "the shop doesn't belong on the admin port")
}
