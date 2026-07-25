package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"payment-service/presentation/rest"
)

type Pinger interface {
	Ready() error
}

func New(pinger Pinger, paymentHandler *rest.PaymentHandler) *gin.Engine {
	r := gin.Default()

	r.GET("/healthz", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	r.GET("/readyz", func(c *gin.Context) {
		if err := pinger.Ready(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		c.Status(http.StatusOK)
	})

	r.POST("/payment", paymentHandler.Publish)

	return r
}
