package midtrans

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go-circuit-breaker/config"
	"go-circuit-breaker/internal/commons"
	"go-circuit-breaker/internal/domain"
	dtoMidtrans "go-circuit-breaker/internal/dto/midtrans"
	"go-circuit-breaker/internal/http/external/midtrans/dto"
	"go-circuit-breaker/tracing"
	"go-circuit-breaker/utils/helper"
	"io"
	"net/http"

	"github.com/afex/hystrix-go/hystrix"
	"github.com/sirupsen/logrus"
)

type midtransService struct {
	httpClient *http.Client
}

// NewMidtransService creates new instance of midtrans service
func NewMidtransService(httpClient *http.Client) domain.MidtransService {
	m := &midtransService{
		httpClient: httpClient,
	}

	m.setupCircuitBreaker()
	return m
}

// setupCircuitBreaker setups circuit breaker
func (m *midtransService) setupCircuitBreaker() {
	hystrix.ConfigureCommand(commons.HYSTRIX_CHECK_PAYMENT_STATUS, hystrix.CommandConfig{
		Timeout:               5000,
		MaxConcurrentRequests: 100,
		ErrorPercentThreshold: 50,
		SleepWindow:           10000,
	})
}

// CheckPayment checks payment by order_id
func (m *midtransService) CheckPayment(ctx context.Context, orderID string) (*dtoMidtrans.CheckPaymentResponse, error) {
	ctx, span := tracing.Start(ctx)
	defer span.End()

	logger := logrus.WithContext(ctx).WithFields(logrus.Fields{
		"context": helper.ExtractContextForLog(ctx),
		"orderID": orderID,
	})

	var result *dtoMidtrans.CheckPaymentResponse

	// execute with hystrix
	err := hystrix.Do(commons.HYSTRIX_CHECK_PAYMENT_STATUS, func() error {
		// create http request
		endpoint := fmt.Sprintf("%s/v2/%s/status", config.MidtransEndpoint(), orderID)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			logger.Error(err)
			return err
		}

		// set header
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", config.MidtransBasicAuth())

		// execute http call
		res, err := m.httpClient.Do(req)
		if err != nil {
			logger.Error(err)
			return err
		}

		// don't forget to close http response body
		defer func() {
			if res != nil {
				_ = res.Body.Close()
			}
		}()

		// check if any error
		if res.StatusCode != http.StatusOK {
			err = fmt.Errorf("midtrans API returned non-success status code: %d", res.StatusCode)
			logger.Error(err)
			return err
		}

		// create buffer
		buff := new(bytes.Buffer)

		// copy http response body to buffer
		if _, err = io.Copy(buff, res.Body); err != nil {
			logger.Error(err)
			return err
		}

		// decode http response body to object
		var responseBody dto.CheckPaymentResponse
		if err = json.Unmarshal(buff.Bytes(), &responseBody); err != nil {
			logger.Error(err)
			return err
		}

		// assign object result
		result = responseBody.ToDTOMidtransCheckPaymentResponse()

		return nil
	}, func(err error) error {
		logger.Error(err)
		return errors.New("error from hystrix: failed to check payment status")
	})

	// check if any error
	if err != nil {
		logger.Error(err)
		return nil, err
	}

	// success check payment status
	return result, nil
}
