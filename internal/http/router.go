package http

import (
	controllerHttp "go-circuit-breaker/internal/controller/http"
	"go-circuit-breaker/internal/http/external/midtrans"
	"go-circuit-breaker/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupEndpoint(app *gin.Engine, httpClient *http.Client) {
	// create instance repository
	midtransService := midtrans.NewMidtransService(httpClient)

	// create instance service
	orderService := service.NewOrderService(midtransService)

	// create instance controller
	orderController := controllerHttp.NewOrderController(orderService)

	// register endpoint
	orderController.SetupEndpoint(app)
}
