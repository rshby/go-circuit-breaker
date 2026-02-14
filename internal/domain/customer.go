package domain

import (
	"context"
	dtoCustomer "go-circuit-breaker/internal/dto/customer"
)

type CustomerService interface {
	Login(ctx context.Context, request dtoCustomer.LoginRequest) (*dtoCustomer.LoginResponse, error)
	GetProfile(ctx context.Context, request dtoCustomer.GetProfileRequest) (*dtoCustomer.GetProfileResponse, error)
}
