package response

import (
	"go-circuit-breaker/internal/domain"
	"net/http"

	"github.com/gin-gonic/gin"
)

type HttpError struct {
	code    int
	message string
}

func NewHttpError() *HttpError {
	return &HttpError{}
}

func (h *HttpError) Error() string {
	return h.message
}

func (h *HttpError) SetCode(c int) *HttpError {
	h.code = c
	return h
}

func (h *HttpError) GetCode() int {
	return h.code
}

func (h *HttpError) SetMessage(m string) *HttpError {
	h.message = m
	return h
}

func (h *HttpError) GetMessage() string {
	return h.message
}

type ApiResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

var errorFromHttp = map[error]*HttpError{
	domain.ErrMidtransResponseNil: NewHttpError().SetCode(http.StatusConflict).SetMessage(domain.ErrMidtransResponseNil.Error()),
}

func ResponseHttpError(c *gin.Context, err error) {
	// retrieve error mapping
	httpErr, ok := errorFromHttp[err]
	if !ok {
		httpErr = NewHttpError().SetCode(http.StatusInternalServerError).SetMessage("internal server error")
	}

	c.AbortWithStatusJSON(httpErr.GetCode(), ApiResponse{
		Code:    httpErr.GetCode(),
		Message: httpErr.GetMessage(),
		Data:    nil,
	})
}

func ResponseSuccess(c *gin.Context, code int, message string, data any) {
	c.JSON(code, ApiResponse{
		Code:    code,
		Message: message,
		Data:    data,
	})
}
