package gin1

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func init() { gin.SetMode(gin.TestMode) }

func call(method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	NewEngine().ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestProducts(t *testing.T) {
	rec := call("GET", "/v1/products/7", "")
	assert.Equal(t, 200, rec.Code)
	assert.JSONEq(t, `{"id":"7","currency":"EUR"}`, orEmpty(rec))
	assert.JSONEq(t, `{"id":"7","currency":"INR"}`, orEmpty(call("GET", "/v1/products/7?currency=INR", "")))
}

func TestOrders(t *testing.T) {
	rec := call("POST", "/v1/orders", `{"product":"tea","qty":2}`)
	assert.Equal(t, 201, rec.Code)
	assert.JSONEq(t, `{"product":"tea","qty":2,"status":"new"}`, orEmpty(rec))
	for _, bad := range []string{`{"qty":2}`, `{"product":"tea"}`, `{"product":"tea","qty":101}`, `{"product":`} {
		rec := call("POST", "/v1/orders", bad)
		assert.Equal(t, 400, rec.Code, bad)
		assert.Contains(t, rec.Body.String(), `"error"`, bad)
	}
}

func orEmpty(rec *httptest.ResponseRecorder) string {
	if s := rec.Body.String(); strings.HasPrefix(s, "{") {
		return s
	}
	return "{}"
}
