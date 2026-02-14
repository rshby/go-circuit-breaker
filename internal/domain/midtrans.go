package domain

import (
	"context"
	dtoMidtrans "go-circuit-breaker/internal/dto/midtrans"
)

type MidtransService interface {
	CheckPayment(ctx context.Context, orderID string) (*dtoMidtrans.CheckPaymentResponse, error)
}
