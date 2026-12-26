package httprouting

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	h := Routes()
	tests := []struct {
		method, path string
		code         int
		body         string
	}{
		{"GET", "/books", 200, "all books"},
		{"GET", "/books/42", 200, "book 42"},
		{"GET", "/books/latest", 200, "latest book"},
		{"DELETE", "/books/42", 204, ""},
		{"GET", "/files/img/logo.png", 200, "file img/logo.png"},
		{"POST", "/books/42", 405, "Method Not Allowed"},
		{"GET", "/nope", 404, "404 page not found"},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
			if body := strings.TrimSpace(rec.Body.String()); rec.Code != tt.code || body != tt.body {
				t.Errorf("got %d %q, want %d %q", rec.Code, body, tt.code, tt.body)
			}
		})
	}
}
