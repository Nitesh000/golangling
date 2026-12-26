// gin2: gin: protect your routes
//
// Checkpoint: put login in front of an API. (In real life lookup would be the
// JWT check from the last exercise.)
//
// YOUR TASK: write the two middlewares and the routes.
//
//	GET /public  "hello stranger"
//	GET /me      "hello <name>"         any logged-in user
//	GET /admin   "welcome, admin"       only the role admin
//
// Tokens arrive as "Authorization: Bearer <token>". Missing or unknown tokens
// give 401, the wrong role 403. A refused request must never reach the handler.
//
// Check it:  go run . check gin2
// Stuck?     go run . hint gin2

package gin2

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type User struct{ Name, Role string }

type Lookup func(token string) (User, bool)

func RequireUser(lookup Lookup) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO
	}
}

// RequireRole comes after RequireUser.
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO
	}
}

func NewEngine(lookup Lookup) *gin.Engine {
	r := gin.New()
	r.GET("/public", func(c *gin.Context) { c.String(http.StatusOK, "hello stranger") })
	// TODO: /me and /admin
	return r
}
