package telemetry

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
	"go.opentelemetry.io/otel/trace"
)

const (
	ResponseModel = attribute.Key("gen_ai.response.model")
	InputTokens   = attribute.Key("gen_ai.usage.input_tokens")
	OutputTokens  = attribute.Key("gen_ai.usage.output_tokens")
)

type Model struct {
	Operation string
	Provider  string
	Name      string
}

func (m Model) Start(ctx context.Context) (context.Context, trace.Span) {
	return otel.Tracer(scope).Start(ctx, m.Operation+" "+m.Name, trace.WithSpanKind(trace.SpanKindClient), trace.WithAttributes(
		attribute.String("gen_ai.operation.name", m.Operation),
		attribute.String("gen_ai.provider.name", m.Provider),
		attribute.String("gen_ai.request.model", m.Name),
	))
}

func End(span trace.Span, err error, options ...trace.SpanEndOption) {
	if err != nil {
		span.RecordError(err)
		span.SetAttributes(semconv.ErrorType(err))
		span.SetStatus(codes.Error, err.Error())
	}
	span.End(options...)
}
