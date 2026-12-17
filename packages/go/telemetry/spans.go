package telemetry

import (
	"cmp"
	"context"
	"errors"
	"net/url"
	"strconv"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
	"go.opentelemetry.io/otel/trace"
)

const inference = "chat"

var (
	ports     = map[string]int{"http": 80, "https": 443}
	durations metric.Float64Histogram
	inputs    metric.Int64Histogram
	outputs   metric.Int64Histogram
)

func init() {
	meter := otel.Meter(scope)
	tokens := metric.WithExplicitBucketBoundaries(1, 4, 16, 64, 256, 1024, 4096, 16384, 65536, 262144, 1048576, 4194304, 16777216, 67108864)
	var errs [3]error
	durations, errs[0] = meter.Float64Histogram("gen_ai.client.inference.duration", metric.WithUnit("s"), metric.WithDescription("Duration of a GenAI inference call"),
		metric.WithExplicitBucketBoundaries(0.01, 0.02, 0.04, 0.08, 0.16, 0.32, 0.64, 1.28, 2.56, 5.12, 10.24, 20.48, 40.96, 81.92))
	inputs, errs[1] = meter.Int64Histogram("gen_ai.client.inference.operation.input_tokens", metric.WithUnit("{token}"), metric.WithDescription("Input tokens of a GenAI inference call"), tokens)
	outputs, errs[2] = meter.Int64Histogram("gen_ai.client.inference.operation.output_tokens", metric.WithUnit("{token}"), metric.WithDescription("Output tokens of a GenAI inference call"), tokens)
	if err := errors.Join(errs[:]...); err != nil {
		panic(err)
	}
}

type Model struct {
	Operation string
	Provider  string
	Name      string
	URL       string
}

type Response struct {
	ID      string
	Model   string
	Reasons []string
	Usage   Usage
}

type Usage struct {
	Input      int64
	Output     int64
	CacheRead  int64
	CacheWrite int64
	Reasoning  int64
}

type Call struct {
	Response   *Response
	span       trace.Span
	began      time.Time
	inference  bool
	attributes []attribute.KeyValue
}

func (m Model) Start(ctx context.Context) (context.Context, *Call) {
	attributes := []attribute.KeyValue{
		attribute.String("gen_ai.operation.name", m.Operation),
		attribute.String("gen_ai.provider.name", m.Provider),
		attribute.String("gen_ai.request.model", m.Name),
	}
	if address, err := url.Parse(m.URL); err == nil && address.Hostname() != "" {
		port, _ := strconv.Atoi(address.Port())
		attributes = append(attributes, semconv.ServerAddress(address.Hostname()), semconv.ServerPort(cmp.Or(port, ports[address.Scheme])))
	}
	ctx, span := otel.Tracer(scope).Start(ctx, m.Operation+" "+m.Name, trace.WithSpanKind(trace.SpanKindClient), trace.WithAttributes(attributes...))
	return ctx, &Call{span: span, began: time.Now(), inference: m.Operation == inference, attributes: attributes}
}

func (c *Call) End(err error) {
	ctx := trace.ContextWithSpan(context.Background(), c.span)
	attributes := c.attributes
	if response := c.Response; response != nil {
		attributes = append(attributes, attribute.String("gen_ai.response.model", response.Model))
		c.span.SetAttributes(
			attribute.String("gen_ai.response.id", response.ID),
			attribute.String("gen_ai.response.model", response.Model),
			attribute.StringSlice("gen_ai.response.finish_reasons", response.Reasons),
			attribute.Int64("gen_ai.usage.input_tokens", response.Usage.Input),
			attribute.Int64("gen_ai.usage.output_tokens", response.Usage.Output),
		)
		for _, count := range []attribute.KeyValue{
			attribute.Int64("gen_ai.usage.cache_read.input_tokens", response.Usage.CacheRead),
			attribute.Int64("gen_ai.usage.cache_write.input_tokens", response.Usage.CacheWrite),
			attribute.Int64("gen_ai.usage.reasoning.output_tokens", response.Usage.Reasoning),
		} {
			if count.Value.AsInt64() > 0 {
				c.span.SetAttributes(count)
			}
		}
		if c.inference {
			usage := metric.WithAttributes(attributes...)
			inputs.Record(ctx, response.Usage.Input, usage)
			outputs.Record(ctx, response.Usage.Output, usage)
		}
	}
	if err != nil {
		attributes = append(attributes, semconv.ErrorType(err))
	}
	if c.inference {
		durations.Record(ctx, time.Since(c.began).Seconds(), metric.WithAttributes(attributes...))
	}
	End(c.span, err)
}

func End(span trace.Span, err error, options ...trace.SpanEndOption) {
	if err != nil {
		span.SetAttributes(semconv.ErrorType(err))
		span.SetStatus(codes.Error, err.Error())
	}
	span.End(options...)
}
