package domain

import (
	"context"
	dtoOrder "go-circuit-breaker/internal/dto/order"

	"github.com/gin-gonic/gin"
)

type OrderController interface {
	SetupEndpoint(app *gin.Engine)
	CheckPaymentStatus(c *gin.Context)
}

type OrderService interface {
	CheckPayment(ctx context.Context, orderID string) (*dtoOrder.CheckPaymentResponse, error)
}
