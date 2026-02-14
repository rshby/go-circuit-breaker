package service

import (
	"context"
	"go-circuit-breaker/internal/domain"
	dtoOrder "go-circuit-breaker/internal/dto/order"
	"go-circuit-breaker/tracing"
	"go-circuit-breaker/utils/helper"

	"github.com/sirupsen/logrus"
)

type orderService struct {
	midtransService domain.MidtransService
}

// NewOrderService creates new instance of order service
func NewOrderService(midtransService domain.MidtransService) domain.OrderService {
	return &orderService{
		midtransService: midtransService,
	}
}

// CheckPayment checks payment by order_id
func (o *orderService) CheckPayment(ctx context.Context, orderID string) (*dtoOrder.CheckPaymentResponse, error) {
	ctx, span := tracing.Start(ctx)
	defer span.End()

	logger := logrus.WithContext(ctx).WithFields(logrus.Fields{
		"context": helper.ExtractContextForLog(ctx),
		"orderID": orderID,
	})

	// call method in midtrans service
	payment, err := o.midtransService.CheckPayment(ctx, orderID)
	if err != nil {
		logger.Error(err)
		return nil, err
	}

	if payment == nil {
		err = domain.ErrMidtransResponseNil
		logger.Error(err)
		return nil, err
	}

	// create response object
	response := &dtoOrder.CheckPaymentResponse{
		OrderID:         payment.OrderId,
		Status:          payment.TransactionStatus,
		SettlementTime:  payment.SettlementTime,
		TransactionTime: payment.TransactionStatus,
		Amount:          payment.GrossAmount,
	}

	logger.Infof("success get payment status with orderID %s", orderID)
	return response, nil
}
