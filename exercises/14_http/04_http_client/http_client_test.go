package httpclient

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type spy struct {
	next   http.RoundTripper
	opened int
	closed int
}

type spyBody struct {
	io.ReadCloser
	s *spy
}

func (b spyBody) Close() error { b.s.closed++; return b.ReadCloser.Close() }

func (s *spy) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := s.next.RoundTrip(r)
	if err == nil {
		s.opened++
		resp.Body = spyBody{resp.Body, s}
	}
	return resp, err
}

func setup(t *testing.T) (*Client, *spy) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch city := r.URL.Query().Get("city"); city {
		case "New York", "Tom & Jerry":
			fmt.Fprint(w, `{"temp": 21.5}`)
		case "Slow":
			select {
			case <-r.Context().Done():
			case <-time.After(3 * time.Second):
			}
		default:
			w.WriteHeader(404)
			fmt.Fprint(w, `{"error": "unknown city"}`)
		}
	}))
	t.Cleanup(srv.Close)
	s := &spy{next: http.DefaultTransport}
	return New(srv.URL, &http.Client{Transport: s, Timeout: 5 * time.Second}), s
}

func TestTemperature(t *testing.T) {
	c, s := setup(t)
	for _, city := range []string{"New York", "Tom & Jerry"} {
		if got, err := c.Temperature(t.Context(), city); got != 21.5 || err != nil {
			t.Errorf("Temperature(%q) = %v, %v, want 21.5, nil", city, got, err)
		}
	}
	if s.opened == 0 {
		t.Error("the request didn't go through c.http")
	}
	if s.closed < s.opened {
		t.Errorf("%d responses received, only %d closed", s.opened, s.closed)
	}
}

func TestErrorStatus(t *testing.T) {
	c, s := setup(t)
	if got, err := c.Temperature(t.Context(), "Atlantis"); err == nil {
		t.Errorf("the server said 404, but Temperature returned %v without an error", got)
	}
	if s.closed < s.opened {
		t.Error("the response is not closed when the status is bad")
	}
}

func TestContext(t *testing.T) {
	c, _ := setup(t)
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := c.Temperature(ctx, "Slow")
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > time.Second {
		t.Errorf("gave up after %v with %v, want about 50ms and context.DeadlineExceeded", time.Since(start).Round(time.Millisecond), err)
	}
}
