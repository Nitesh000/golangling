package idempotency

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func send(h http.Handler, key, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "/pay", strings.NewReader(body))
	if key != "" {
		r.Header.Set("Idempotency-Key", key)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestReplay(t *testing.T) {
	var payments atomic.Int32
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "text/x-receipt")
		w.WriteHeader(201)
		fmt.Fprintf(w, "payment %d of %s", payments.Add(1), body)
	}))
	first := send(h, "k1", "10 EUR")
	assert.Equal(t, 201, first.Code)
	assert.Equal(t, "payment 1 of 10 EUR", first.Body.String())
	assert.Empty(t, first.Header().Get("Idempotent-Replay"))

	again := send(h, "k1", "10 EUR")
	assert.Equal(t, 201, again.Code)
	assert.Equal(t, "payment 1 of 10 EUR", again.Body.String())
	assert.Equal(t, "text/x-receipt", again.Header().Get("Content-Type"))
	assert.Equal(t, "true", again.Header().Get("Idempotent-Replay"))

	assert.Equal(t, 422, send(h, "k1", "99 EUR").Code, "same key, other body")
	assert.Equal(t, "payment 2 of 10 EUR", send(h, "k2", "10 EUR").Body.String())
	send(h, "", "1 EUR")
	send(h, "", "1 EUR")
	assert.EqualValues(t, 4, payments.Load(), "requests without a key always run")
}

func TestServerErrorsAreNotFinal(t *testing.T) {
	calls := 0
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls++; calls == 1 {
			w.WriteHeader(503)
		}
	}))
	assert.Equal(t, 503, send(h, "k", "x").Code)
	assert.Equal(t, 200, send(h, "k", "x").Code, "after a 503 the same key must be able to try again")
}

func TestSimultaneousDuplicates(t *testing.T) {
	var payments atomic.Int32
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(50 * time.Millisecond)
		fmt.Fprint(w, "payment ", payments.Add(1))
	}))
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { assert.Equal(t, "payment 1", send(h, "k", "x").Body.String()) })
	}
	wg.Wait()
	assert.EqualValues(t, 1, payments.Load(), "20 clicks at the same moment, one payment")
}
