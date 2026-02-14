package service

import (
	"context"
	"go-circuit-breaker/internal/domain"
	dtoCustomer "go-circuit-breaker/internal/dto/customer"
	"go-circuit-breaker/internal/validation"
	"go-circuit-breaker/tracing"
	"go-circuit-breaker/utils/helper"

	"github.com/sirupsen/logrus"
)

type customerService struct {
	midtransService domain.MidtransService
}

// NewCustomerService creates new instance of customer service
func NewCustomerService(midtransService domain.MidtransService) domain.CustomerService {
	return &customerService{
		midtransService: midtransService,
	}
}

// Login logins
func (c *customerService) Login(ctx context.Context, request dtoCustomer.LoginRequest) (*dtoCustomer.LoginResponse, error) {
	ctx, span := tracing.Start(ctx)
	defer span.End()

	logger := logrus.WithContext(ctx).WithFields(logrus.Fields{
		"context": helper.ExtractContextForLog(ctx),
		"request": helper.Dump(&request),
	})

	logger.Info("success login")
	return &dtoCustomer.LoginResponse{}, nil
}

// GetProfile retrieves customer profile
func (c *customerService) GetProfile(ctx context.Context, request dtoCustomer.GetProfileRequest) (*dtoCustomer.GetProfileResponse, error) {
	ctx, span := tracing.Start(ctx)
	defer span.End()

	logger := logrus.WithContext(ctx).WithFields(logrus.Fields{
		"context": helper.ExtractContextForLog(ctx),
		"request": helper.Dump(&request),
	})

	// validate request
	if err := validation.Get().Struct(request); err != nil {
		logger.Error(err)
		return nil, err
	}

	logger.Infof("success get profile customer with id %d", request.ID)
	return &dtoCustomer.GetProfileResponse{}, nil
}
