package http

import (
	controllerResponse "go-circuit-breaker/internal/controller/response"
	"go-circuit-breaker/internal/domain"
	"go-circuit-breaker/tracing"
	"go-circuit-breaker/utils/helper"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type orderController struct {
	orderService domain.OrderService
}

// NewOrderController creates new instance of order controller
func NewOrderController(orderService domain.OrderService) domain.OrderController {
	return &orderController{
		orderService: orderService,
	}
}

func (o *orderController) SetupEndpoint(app *gin.Engine) {
	v1Group := app.Group("v1")
	{
		orderGroup := v1Group.Group("order")
		{
			orderGroup.GET(":orderID/status", o.CheckPaymentStatus)
		}
	}
}

// CheckPaymentStatus godoc
func (o *orderController) CheckPaymentStatus(c *gin.Context) {
	ctx, span := tracing.Start(c)
	defer span.End()

	logger := logrus.WithContext(ctx).WithFields(logrus.Fields{
		"context": helper.ExtractContextForLog(ctx),
	})

	// retrieve orderID from param
	orderID := c.Param("orderID")

	// call method in service
	response, err := o.orderService.CheckPayment(ctx, orderID)
	if err != nil {
		logger.Error(err)
		controllerResponse.ResponseHttpError(c, err)
		return
	}

	controllerResponse.ResponseSuccess(c, http.StatusOK, "success check payment status", response)
}
