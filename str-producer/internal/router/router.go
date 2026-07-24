package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"str-producer/internal/handler"
	"str-producer/internal/kafka"
)

func New(producer *kafka.Producer, messageHandler *handler.MessageHandler) *gin.Engine {
	r := gin.Default()

	r.GET("/healthz", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	r.GET("/readyz", func(c *gin.Context) {
		if err := producer.Ready(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		}
		c.Status(http.StatusOK)
	})

	r.POST("/messages", messageHandler.Publish)

	return r
}
