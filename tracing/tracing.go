package tracing

import (
	"context"
	"runtime"

	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.39.0"
	"go.opentelemetry.io/otel/trace"
	_ "google.golang.org/grpc/encoding/gzip"
)

func SetupTraceConnection(ctx context.Context) (*sdktrace.TracerProvider, error) {
	exp, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpointURL("http://localhost:4317"),
		otlptracegrpc.WithCompressor("gzip"))
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	// create resource
	r, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName("order-service")))
	if err != nil {
		logrus.Error(err)
		return nil, err
	}

	// create trace provider
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(r),
	)

	otel.SetTracerProvider(tp)

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return tp, nil
}

// Start wrapper
func Start(c context.Context) (ctx context.Context, span trace.Span) {
	pc := make([]uintptr, 1)
	n := runtime.Callers(2, pc)

	spanName := "unknown-function"

	if n > 0 {
		frame, _ := runtime.CallersFrames(pc).Next()
		spanName = frame.Function
	}

	tracer := otel.Tracer("go-circuit-breaker")
	return tracer.Start(c, spanName)
}

// StartWithName starts span with custom name
func StartWithName(ctx context.Context, spanName string) (context.Context, trace.Span) {
	tracer := otel.Tracer("go-circuit-breaker")
	return tracer.Start(ctx, spanName)
}
