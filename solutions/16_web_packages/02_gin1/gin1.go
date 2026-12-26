// gin1: gin: the most popular framework (one possible solution)

package gin1

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type OrderInput struct {
	Product string `json:"product" binding:"required"`
	Qty     int    `json:"qty" binding:"gte=1,lte=100"`
}

func NewEngine() *gin.Engine {
	r := gin.New()
	v1 := r.Group("/v1")
	v1.GET("/products/:id", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"id":       c.Param("id"),
			"currency": c.DefaultQuery("currency", "EUR"),
		})
	})
	v1.POST("/orders", func(c *gin.Context) {
		var in OrderInput
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"product": in.Product, "qty": in.Qty, "status": "new"})
	})
	return r
}
