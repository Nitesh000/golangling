package healthprobes

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func get(h http.HandlerFunc) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest("GET", "/", nil))
	return rec
}

func fine(context.Context) error { return nil }

func TestAllGood(t *testing.T) {
	h := &Health{Checks: map[string]Check{"db": fine, "redis": fine}, Timeout: time.Second}
	assert.Equal(t, 200, get(h.Live).Code)
	rec := get(h.Ready)
	assert.Equal(t, 200, rec.Code)
	assert.JSONEq(t, `{"db":"ok","redis":"ok"}`, rec.Body.String())
}

func TestDatabaseDown(t *testing.T) {
	h := &Health{Timeout: time.Second, Checks: map[string]Check{"db": fine,
		"redis": func(context.Context) error { return errors.New("connection refused") }}}
	rec := get(h.Ready)
	assert.Equal(t, 503, rec.Code)
	assert.JSONEq(t, `{"db":"ok","redis":"connection refused"}`, rec.Body.String())
	assert.Equal(t, 200, get(h.Live).Code, "a restart wouldn't repair redis")
}

func TestSlowChecks(t *testing.T) {
	forever := make(chan struct{})
	defer close(forever)
	stubborn := func(context.Context) error { <-forever; return nil } // ignores ctx
	h := &Health{Timeout: 50 * time.Millisecond, Checks: map[string]Check{"a": stubborn, "b": stubborn, "c": stubborn}}
	start := time.Now()
	rec := get(h.Ready)
	assert.Less(t, time.Since(start), 140*time.Millisecond, "three slow checks should take one timeout, not three")
	assert.Equal(t, 503, rec.Code)
	assert.JSONEq(t, `{"a":"timeout","b":"timeout","c":"timeout"}`, rec.Body.String())
}

func TestDrain(t *testing.T) {
	h := &Health{Checks: map[string]Check{"db": fine}, Timeout: time.Second}
	h.Drain()
	assert.Equal(t, 503, get(h.Ready).Code, "no new requests, please")
	assert.Equal(t, 200, get(h.Live).Code, "but don't kill us while we finish the old ones")
}
