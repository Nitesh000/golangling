package urlshortener

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func call(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestEncode(t *testing.T) {
	for n, want := range map[uint64]string{0: "0", 9: "9", 10: "a", 35: "z", 36: "A", 61: "Z", 62: "10", 3843: "ZZ", 3844: "100", 1<<64 - 1: "lYGhA16ahyf"} {
		assert.Equal(t, want, Encode(n), "Encode(%d)", n)
	}
}

func TestShortenAndFollow(t *testing.T) {
	h := NewHandler()
	rec := call(h, "POST", "/shorten", `{"url":"https://go.dev/doc?x=1"}`)
	assert.Equal(t, 201, rec.Code)
	assert.Equal(t, `{"code":"1"}`, strings.TrimSpace(rec.Body.String()))
	rec = call(h, "POST", "/shorten", `{"url":"https://go.dev/doc?x=1"}`)
	assert.Equal(t, 200, rec.Code, "the same URL again")
	assert.Equal(t, `{"code":"1"}`, strings.TrimSpace(rec.Body.String()))
	assert.Equal(t, `{"code":"2"}`, strings.TrimSpace(call(h, "POST", "/shorten", `{"url":"http://example.com"}`).Body.String()))

	rec = call(h, "GET", "/1", "")
	assert.Equal(t, 302, rec.Code)
	assert.Equal(t, "https://go.dev/doc?x=1", rec.Header().Get("Location"))
	call(h, "GET", "/1", "")
	assert.Equal(t, `{"url":"https://go.dev/doc?x=1","hits":2}`, strings.TrimSpace(call(h, "GET", "/1/stats", "").Body.String()))
	assert.Equal(t, 404, call(h, "GET", "/zz", "").Code)
	assert.Equal(t, 404, call(h, "GET", "/zz/stats", "").Code)
}

func TestInvalid(t *testing.T) {
	h := NewHandler()
	for _, body := range []string{`{`, `{}`, `{"url":"go.dev"}`, `{"url":"javascript:alert(1)"}`, `{"url":"https://"}`} {
		assert.Equal(t, 400, call(h, "POST", "/shorten", body).Code, body)
	}
}

func TestConcurrentHits(t *testing.T) {
	h := NewHandler()
	call(h, "POST", "/shorten", `{"url":"https://go.dev"}`)
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() { call(h, "GET", "/1", "") })
	}
	wg.Wait()
	assert.Contains(t, call(h, "GET", "/1/stats", "").Body.String(), `"hits":100`)
}
