package helper

import (
	"context"

	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc/metadata"
)

func ExtractContextForLog(ctx context.Context) logrus.Fields {
	if ctx == nil {
		return logrus.Fields{"context_status": "nil"}
	}

	fields := logrus.Fields{}

	if deadline, ok := ctx.Deadline(); ok {
		fields["ctx_deadline"] = deadline
	}

	spanContext := trace.SpanContextFromContext(ctx)
	if spanContext.IsValid() {
		fields["trace_id"] = spanContext.TraceID().String()
		fields["span_id"] = spanContext.SpanID().String()
	}

	if md, ok := metadata.FromIncomingContext(ctx); ok && len(md) > 0 {
		fields["grpc_metadata"] = md
	}

	return fields
}
