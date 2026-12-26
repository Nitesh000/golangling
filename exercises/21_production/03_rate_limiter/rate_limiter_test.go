package ratelimiter

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestPerClient(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := PerClient(2, 3)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		get := func(addr string) *httptest.ResponseRecorder {
			r := httptest.NewRequest("GET", "/", nil)
			r.RemoteAddr = addr
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, r)
			return rec
		}
		var codes []int
		for _, port := range []string{"1", "2", "3", "4"} {
			codes = append(codes, get("10.0.0.1:"+port).Code)
		}
		assert.Equal(t, []int{200, 200, 200, 429}, codes, "a burst of 3 is fine, the 4th is too much")
		assert.Equal(t, "1", get("10.0.0.1:5").Header().Get("Retry-After"))
		assert.Equal(t, 200, get("10.0.0.2:1").Code, "other clients have their own limit")

		time.Sleep(time.Second) // two new tokens
		assert.Equal(t, 200, get("10.0.0.1:6").Code)
		assert.Equal(t, 200, get("10.0.0.1:7").Code)
		assert.Equal(t, 429, get("10.0.0.1:8").Code)
	})
}

func TestConcurrent(t *testing.T) {
	h := PerClient(1, 1)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil)) })
	}
	wg.Wait()
}
