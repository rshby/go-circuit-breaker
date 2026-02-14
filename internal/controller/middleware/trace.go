package middleware

import (
	"bytes"
	"go-circuit-breaker/tracing"
	"io"
	"sync"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
)

var bufferPool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

type responseBodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w responseBodyWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func TraceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		propagator := otel.GetTextMapPropagator()
		ctx := propagator.Extract(c.Request.Context(), propagation.HeaderCarrier(c.Request.Header))

		routePath := c.FullPath()
		if routePath == "" {
			routePath = "UNKNOWN ROUTE"
		}
		spanName := "HTTP " + c.Request.Method + " " + routePath

		ctx, span := tracing.StartWithName(ctx, spanName)
		defer span.End()

		traceID := span.SpanContext().TraceID().String()
		c.Header("X-Trace-Id", traceID)

		c.Request = c.Request.WithContext(ctx)

		var reqBody string
		if c.Request.Body != nil {
			buf := bufferPool.Get().(*bytes.Buffer)
			buf.Reset()

			_, _ = io.Copy(buf, c.Request.Body)
			reqBody = buf.String()

			_ = c.Request.Body.Close()
			c.Request.Body = io.NopCloser(bytes.NewBuffer(buf.Bytes()))

			bufferPool.Put(buf)
		}

		span.SetAttributes(
			attribute.String("http.method", c.Request.Method),
			attribute.String("http.route", routePath),
			attribute.String("http.url", c.Request.URL.String()),
			attribute.String("http.client_ip", c.ClientIP()),
			attribute.String("http.user_agent", c.Request.UserAgent()),
			attribute.String("http.request.body", reqBody),
		)

		resBuf := bufferPool.Get().(*bytes.Buffer)
		resBuf.Reset()
		defer bufferPool.Put(resBuf)

		customWriter := &responseBodyWriter{
			ResponseWriter: c.Writer,
			body:           resBuf,
		}
		c.Writer = customWriter

		c.Next()

		statusCode := c.Writer.Status()
		span.SetAttributes(
			attribute.Int("http.status_code", statusCode),
			attribute.String("http.response.body", customWriter.body.String()),
		)

		if statusCode >= 400 {
			span.SetStatus(codes.Error, "HTTP Error")
		} else {
			span.SetStatus(codes.Ok, "Success")
		}
	}
}
