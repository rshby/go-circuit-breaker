package client

import (
	"bytes"
	"go-circuit-breaker/tracing"
	"io"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

type loggingTransport struct {
	underlyingTransport http.RoundTripper
}

func (t *loggingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx, span := tracing.StartWithName(req.Context(), "HTTP Call")
	defer span.End()

	req = req.WithContext(ctx)

	var reqBody []byte
	if req.Body != nil {
		reqBody, _ = io.ReadAll(req.Body)
		_ = req.Body.Close()
		req.Body = io.NopCloser(bytes.NewBuffer(reqBody))
	}

	span.SetAttributes(
		attribute.String("http.method", req.Method),
		attribute.String("http.url", req.URL.String()),
		attribute.String("http.request.body", string(reqBody)),
	)

	start := time.Now()

	res, err := t.underlyingTransport.RoundTrip(req)

	duration := time.Since(start)

	logger := logrus.WithContext(ctx).WithFields(logrus.Fields{
		"http_method": req.Method,
		"http_url":    req.URL.String(),
		"duration_ms": duration.Milliseconds(),
		"req_body":    string(reqBody),
	})

	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		logger.WithError(err).Error("Outgoing HTTP request failed")
		return res, err
	}

	var resBody []byte
	if res != nil && res.Body != nil {
		resBody, _ = io.ReadAll(res.Body)
		_ = res.Body.Close()
		res.Body = io.NopCloser(bytes.NewBuffer(resBody))
	}

	span.SetAttributes(
		attribute.Int("http.status_code", res.StatusCode),
		attribute.String("http.response.body", string(resBody)),
	)

	if res.StatusCode >= 400 {
		span.SetStatus(codes.Error, "HTTP Error Status")
	}

	logger.WithFields(logrus.Fields{
		"status_code": res.StatusCode,
		"res_body":    string(resBody),
	}).Info("Outgoing HTTP request completed")

	return res, err
}

func NewClient() *http.Client {
	baseTransport := http.DefaultTransport

	otelTransport := otelhttp.NewTransport(baseTransport)

	finalTransport := &loggingTransport{
		underlyingTransport: otelTransport,
	}

	return &http.Client{
		Transport: finalTransport,
		Timeout:   15 * time.Second,
	}
}
