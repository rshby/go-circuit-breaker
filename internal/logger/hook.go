package logger

import (
	"fmt"

	"github.com/sirupsen/logrus"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type LogrusHook struct {
	Level []logrus.Level
}

// NewLogrusHook creates new instance of logrus hook
func NewLogrusHook(level []logrus.Level) *LogrusHook {
	return &LogrusHook{level}
}

func (l *LogrusHook) Levels() []logrus.Level {
	return l.Level
}

func (l *LogrusHook) Fire(entry *logrus.Entry) error {
	ctx := entry.Context
	if ctx == nil {
		return nil
	}

	span := trace.SpanFromContext(ctx)
	if !span.IsRecording() {
		return nil
	}

	attrs := make([]attribute.KeyValue, 0, len(entry.Data)+2)
	for k, v := range entry.Data {
		attrs = append(attrs, attribute.String(k, fmt.Sprintf("%v", v)))
	}

	// add log attributes
	attrs = append(attrs, attribute.String("log.level", entry.Level.String()))
	attrs = append(attrs, attribute.String("log.file", entry.Caller.File))

	// if level is error
	if entry.Level <= logrus.ErrorLevel {
		// add span error
		span.SetStatus(codes.Error, entry.Message)
		span.RecordError(fmt.Errorf(entry.Message), trace.WithAttributes(attrs...))
	} else {
		// add span event
		span.AddEvent(entry.Message, trace.WithAttributes(attrs...))
	}

	return nil
}
