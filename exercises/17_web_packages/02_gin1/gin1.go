// gin1: gin: the most popular framework
//
// gin is a web framework with its own Context type, which makes handlers short.
//
// YOUR TASK: build the API of a small shop.
//
//	GET  /v1/products/:id        {"id":"7","currency":"EUR"}
//	                             currency comes from ?currency=, default "EUR"
//	POST /v1/orders              {"product":"tea","qty":2} -> 201 and
//	                             {"product":"tea","qty":2,"status":"new"}
//
// An order needs a product, and a qty from 1 to 100. Otherwise answer 400 with
// {"error":"..."}.
//
// Check it:  go run . check gin1
// Stuck?     go run . hint gin1

package gin1

import (
	"github.com/gin-gonic/gin"
)

type OrderInput struct {
	Product string `json:"product"` // TODO: add binding rules
	Qty     int    `json:"qty"`
}

func NewEngine() *gin.Engine {
	r := gin.New()
	// TODO
	return r
}
