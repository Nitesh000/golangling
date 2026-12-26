package httphandler

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSquare(t *testing.T) {
	rec := httptest.NewRecorder()
	Square(rec, httptest.NewRequest("GET", "/square?n=7", nil))
	if rec.Code != 200 {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"n":7,"square":49}` {
		t.Errorf("body = %s, want %s", got, `{"n":7,"square":49}`)
	}
	if ct := rec.Result().Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json (set it before writing the body)", ct)
	}
}

func TestBadInput(t *testing.T) {
	for _, target := range []string{"/square", "/square?n=abc"} {
		rec := httptest.NewRecorder()
		Square(rec, httptest.NewRequest("GET", target, nil))
		if rec.Code != 400 {
			t.Errorf("GET %s: status = %d, want 400", target, rec.Code)
		}
	}
}
