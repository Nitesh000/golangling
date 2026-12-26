package httpmiddleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func tag(name string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, name, "(")
			next.ServeHTTP(w, r)
			fmt.Fprint(w, ")")
		})
	}
}

func get(h http.Handler, id string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", "/", nil)
	if id != "" {
		r.Header.Set("X-Request-ID", id)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestChain(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "h") })
	if got := get(Chain(h, tag("a"), tag("b")), "").Body.String(); got != "a(b(h))" {
		t.Errorf("Chain(h, a, b) gives %s, want a(b(h))", got)
	}
}

func TestRequestID(t *testing.T) {
	h := RequestID(func() string { return "new" })(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "id=", IDFrom(r.Context()))
	}))
	for in, want := range map[string]string{"": "new", "abc": "abc"} {
		rec := get(h, in)
		if got := rec.Body.String(); got != "id="+want {
			t.Errorf("header %q: the handler sees %q, want %q", in, got, "id="+want)
		}
		if got := rec.Header().Get("X-Request-ID"); got != want {
			t.Errorf("header %q: the response header is %q, want %q", in, got, want)
		}
	}
}

func TestRecover(t *testing.T) {
	rec := get(Recover(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("secret") })), "")
	if rec.Code != 500 {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}
