// gin2: gin: protect your routes (one possible solution)

package gin2

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type User struct{ Name, Role string }

type Lookup func(token string) (User, bool)

func RequireUser(lookup Lookup) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		user, ok := lookup(token)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		c.Set("user", user)
	}
}

// RequireRole comes after RequireUser.
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.MustGet("user").(User).Role != role {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "not allowed"})
		}
	}
}

func NewEngine(lookup Lookup) *gin.Engine {
	r := gin.New()
	r.GET("/public", func(c *gin.Context) { c.String(http.StatusOK, "hello stranger") })
	private := r.Group("/", RequireUser(lookup))
	private.GET("/me", func(c *gin.Context) {
		c.String(http.StatusOK, "hello %s", c.MustGet("user").(User).Name)
	})
	private.GET("/admin", RequireRole("admin"), func(c *gin.Context) {
		c.String(http.StatusOK, "welcome, admin")
	})
	return r
}
