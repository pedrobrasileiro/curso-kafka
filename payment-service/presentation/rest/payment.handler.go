package rest

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"payment-service/domain/usecases"
	"payment-service/presentation/dto"
)

type PaymentHandler struct {
	payUsecase *usecases.PayUsecase
}

func NewPaymentHandler(payUsecase *usecases.PayUsecase) *PaymentHandler {
	return &PaymentHandler{payUsecase: payUsecase}
}

func (h *PaymentHandler) Publish(c *gin.Context) {
	var req dto.PaymentDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.payUsecase.Execute(req.ToEntity()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusAccepted)
}
