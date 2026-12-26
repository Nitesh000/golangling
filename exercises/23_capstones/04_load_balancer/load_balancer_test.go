package loadbalancer

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type server struct {
	*httptest.Server
	url    *url.URL
	hits   atomic.Int32
	health atomic.Int32
}

func start(t *testing.T, name string) *server {
	s := &server{}
	s.health.Store(200)
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			w.WriteHeader(int(s.health.Load()))
			return
		}
		s.hits.Add(1)
		if r.Header.Get("X-Forwarded-For") == "" {
			t.Error("X-Forwarded-For is missing")
		}
		fmt.Fprint(w, name, r.URL.Path)
	}))
	t.Cleanup(s.Close)
	s.url, _ = url.Parse(s.URL)
	return s
}

func call(b *Balancer, method string) (int, string) {
	rec := httptest.NewRecorder()
	b.ServeHTTP(rec, httptest.NewRequest(method, "/x", strings.NewReader("")))
	return rec.Code, strings.TrimSpace(rec.Body.String())
}

func TestRoundRobin(t *testing.T) {
	a, b, c := start(t, "a"), start(t, "b"), start(t, "c")
	lb := New(a.url, b.url, c.url)
	var got []string
	for range 6 {
		_, body := call(lb, "GET")
		got = append(got, body)
	}
	assert.Equal(t, []string{"a/x", "b/x", "c/x", "a/x", "b/x", "c/x"}, got)
}

func TestFailover(t *testing.T) {
	a, b := start(t, "a"), start(t, "b")
	lb := New(a.url, b.url)
	a.Close()
	for range 4 {
		code, body := call(lb, "GET")
		assert.Equal(t, 200, code)
		assert.Equal(t, "b/x", body)
	}
	b.Close()
	code, _ := call(lb, "POST")
	assert.Equal(t, 502, code, "a POST must not be repeated")
	code, _ = call(lb, "GET")
	assert.Equal(t, 503, code, "nobody is left")
	code, _ = call(New(), "GET")
	assert.Equal(t, 503, code, "a balancer without backends")
}

func TestHealthChecks(t *testing.T) {
	a, b := start(t, "a"), start(t, "b")
	lb := New(a.url, b.url)
	a.health.Store(500)
	lb.CheckNow(t.Context())
	for range 4 {
		call(lb, "GET")
	}
	assert.EqualValues(t, 0, a.hits.Load(), "requests to the unhealthy backend")
	assert.EqualValues(t, 4, b.hits.Load())

	a.health.Store(200) // it has recovered
	ctx, cancel := context.WithCancel(t.Context())
	stopped := make(chan struct{})
	go func() { defer close(stopped); lb.Run(ctx, 10*time.Millisecond) }()
	require.Eventually(t, func() bool { call(lb, "GET"); return a.hits.Load() > 0 }, 2*time.Second, 5*time.Millisecond, "Run should notice that a is back")
	cancel()
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Error("Run doesn't stop when its context ends")
	}
}

func TestConcurrent(t *testing.T) {
	a, b := start(t, "a"), start(t, "b")
	lb := New(a.url, b.url)
	var wg sync.WaitGroup
	for range 40 {
		wg.Go(func() { call(lb, "GET") })
	}
	wg.Go(func() { lb.CheckNow(t.Context()) })
	wg.Wait()
	assert.EqualValues(t, 40, a.hits.Load()+b.hits.Load())
}
