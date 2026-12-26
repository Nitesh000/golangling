package apiversions

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func get(path string) *httptest.ResponseRecorder {
	find := func(id int) (User, bool) { return User{7, "Ada", "Lovelace"}, id == 7 }
	rec := httptest.NewRecorder()
	berlin := time.FixedZone("CET", 3600)
	API(find, time.Date(2027, 1, 1, 0, 0, 0, 0, berlin)).ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

func TestV1(t *testing.T) {
	rec := get("/v1/users/7")
	assert.Equal(t, 200, rec.Code)
	assert.JSONEq(t, `{"id":7,"name":"Ada Lovelace"}`, rec.Body.String())
	assert.Equal(t, "Thu, 31 Dec 2026 23:00:00 GMT", rec.Header().Get("Sunset"))
	assert.Equal(t, `</v2/users/7>; rel="successor-version"`, rec.Header().Get("Link"))
}

func TestV2(t *testing.T) {
	rec := get("/v2/users/7")
	assert.Equal(t, 200, rec.Code)
	assert.JSONEq(t, `{"id":"7","name":{"first":"Ada","last":"Lovelace"}}`, rec.Body.String())
	assert.Empty(t, rec.Header().Get("Sunset"), "v2 is here to stay")
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
}

func TestUnknown(t *testing.T) {
	for _, p := range []string{"/v1/users/8", "/v2/users/8", "/v2/users/ada", "/v3/users/7"} {
		assert.Equal(t, 404, get(p).Code, p)
	}
}
