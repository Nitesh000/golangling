package chi1

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRouter(t *testing.T) {
	h := NewRouter("s3cret")
	for _, tt := range []struct {
		method, path, key string
		code              int
		body              string
	}{
		{"GET", "/articles/", "", 200, "all articles"},
		{"GET", "/articles/go-tips", "", 200, "article go-tips"},
		{"DELETE", "/admin/articles/spam", "s3cret", 200, "deleted spam"},
		{"DELETE", "/admin/articles/spam", "guess", 401, "unauthorized\n"},
		{"DELETE", "/admin/articles/spam", "", 401, "unauthorized\n"},
	} {
		t.Run(tt.method+" "+tt.path+" key="+tt.key, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			req.Header.Set("X-Admin-Key", tt.key)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			assert.Equal(t, tt.code, rec.Code)
			assert.Equal(t, tt.body, rec.Body.String())
		})
	}
}
