package gin2

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func init() { gin.SetMode(gin.TestMode) }

func TestAccess(t *testing.T) {
	users := map[string]User{"t1": {"ada", "admin"}, "t2": {"bob", "user"}}
	r := NewEngine(func(token string) (User, bool) { u, ok := users[token]; return u, ok })
	for _, tt := range []struct {
		path, auth string
		code       int
		body       string
	}{
		{"/public", "", 200, "hello stranger"},
		{"/me", "Bearer t2", 200, "hello bob"},
		{"/me", "", 401, ""},
		{"/me", "Bearer nope", 401, ""},
		{"/me", "t2", 401, ""},
		{"/admin", "Bearer t1", 200, "welcome, admin"},
		{"/admin", "Bearer t2", 403, ""},
		{"/admin", "", 401, ""},
	} {
		t.Run(tt.path+" "+tt.auth, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path, nil)
			req.Header.Set("Authorization", tt.auth)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			assert.Equal(t, tt.code, rec.Code)
			if tt.code == 200 {
				assert.Equal(t, tt.body, rec.Body.String())
			} else {
				assert.NotContains(t, rec.Body.String(), "welcome", "the handler ran although access was refused")
			}
		})
	}
}
