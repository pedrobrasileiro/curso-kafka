package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"str-producer/internal/kafka"
)

type MessageHandler struct {
	producer *kafka.Producer
	topic    string
}

func NewMessageHandler(producer *kafka.Producer, topic string) *MessageHandler {
	return &MessageHandler{producer: producer, topic: topic}
}

type publishRequest struct {
	Key   string `json:"key" binding:"required"`
	Value string `json:"value" binding:"required"`
}

func (h *MessageHandler) Publish(c *gin.Context) {
	var req publishRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	partition, offset, err := h.producer.Publish(h.topic, req.Key, []byte(req.Value))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"partition": partition,
		"offset":    offset,
	})
}
