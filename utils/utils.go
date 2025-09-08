package utils

import (
	"context"
	"encoding/json"
	"os"
	"prometheus/types"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/log"
	"go.opentelemetry.io/otel/log/global"
	"go.opentelemetry.io/otel/trace"
)

func CreateSpan(ctx context.Context, spanName string) (context.Context, trace.Span) {
	return otel.Tracer("").Start(ctx, spanName)
}

func AddAttributeNonPrimitive(span *trace.Span, attributes []types.OtelAttribues) {
	for _, attattribute := range attributes {
		data, _ := json.Marshal(attattribute.Value)

		(*span).SetAttributes(attribute.String(attattribute.Key, string(data)))
	}
}

func AddAttributePrimitive(span *trace.Span, attributes []types.OtelAttribuesPrimitive) {
	for _, attattribute := range attributes {
		(*span).SetAttributes(attribute.String(attattribute.Key, string(attattribute.Value)))
	}
}

func Loggin(ctx context.Context, loggerName, loogerBody string, LogSeverity log.Severity, attributeKey, attributeValue string) {
	logInstance := log.Record{}

	logInstance.SetEventName(loggerName)
	logInstance.SetSeverity(LogSeverity)
	logInstance.SetBody(log.StringValue(loogerBody))

	logInstance.AddAttributes(
		log.String(attributeKey, attributeValue),
	)

	logger := global.Logger(os.Getenv("serviceName"))
	logger.Emit(ctx, logInstance)
}

func CreateEvents(span *trace.Span, name, key, value string) {
	(*span).AddEvent(name, trace.WithAttributes(attribute.String(
		key, value,
	)))
}
