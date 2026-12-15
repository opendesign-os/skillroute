package telemetry

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/contrib/exporters/autoexport"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
	"go.opentelemetry.io/otel/trace"
)

const (
	scope   = "github.com/opendesign-os/skillroute/packages/go/telemetry"
	timeout = 5 * time.Second
)

type Telemetry struct {
	Log     *slog.Logger
	closers []func(context.Context) error
}

type signal struct {
	name   string
	export func(*Telemetry, context.Context, *resource.Resource) error
}

var signals = []signal{{"TRACES", (*Telemetry).traces}, {"METRICS", (*Telemetry).metrics}, {"LOGS", (*Telemetry).logs}}

func Start(ctx context.Context, service string) (*Telemetry, error) {
	telemetry := &Telemetry{Log: slog.New(correlated{slog.NewTextHandler(os.Stderr, nil)})}
	if strings.EqualFold(os.Getenv("OTEL_SDK_DISABLED"), "true") {
		return telemetry, nil
	}
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
	entity, err := resource.New(ctx, resource.WithAttributes(semconv.ServiceName(service)), resource.WithFromEnv(), resource.WithTelemetrySDK())
	if err != nil {
		return nil, err
	}
	for _, kind := range signals {
		on, err := exported(kind.name)
		if err == nil && on {
			err = kind.export(telemetry, ctx, entity)
		}
		if err != nil {
			return nil, errors.Join(err, telemetry.Close())
		}
	}
	return telemetry, nil
}

func (t *Telemetry) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var errs []error
	for _, closer := range slices.Backward(t.closers) {
		errs = append(errs, closer(ctx))
	}
	t.closers = nil
	return errors.Join(errs...)
}

func exported(signal string) (bool, error) {
	switch exporter := os.Getenv("OTEL_" + signal + "_EXPORTER"); exporter {
	case "none":
		return false, nil
	case "", "otlp":
		return os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") != "" || os.Getenv("OTEL_EXPORTER_OTLP_"+signal+"_ENDPOINT") != "", nil
	default:
		return false, fmt.Errorf("OTEL_%s_EXPORTER must be otlp or none, got %q", signal, exporter)
	}
}

func (t *Telemetry) traces(ctx context.Context, entity *resource.Resource) error {
	exporter, err := autoexport.NewSpanExporter(ctx)
	if err != nil {
		return err
	}
	provider := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exporter), sdktrace.WithResource(entity))
	otel.SetTracerProvider(provider)
	t.closers = append(t.closers, provider.Shutdown)
	return nil
}

func (t *Telemetry) metrics(ctx context.Context, entity *resource.Resource) error {
	reader, err := autoexport.NewMetricReader(ctx)
	if err != nil {
		return err
	}
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader), sdkmetric.WithResource(entity))
	otel.SetMeterProvider(provider)
	t.closers = append(t.closers, provider.Shutdown)
	return nil
}

func (t *Telemetry) logs(ctx context.Context, entity *resource.Resource) error {
	exporter, err := autoexport.NewLogExporter(ctx)
	if err != nil {
		return err
	}
	provider := sdklog.NewLoggerProvider(sdklog.WithProcessor(sdklog.NewBatchProcessor(exporter)), sdklog.WithResource(entity))
	otel.SetLoggerProvider(provider)
	t.Log = slog.New(slog.NewMultiHandler(t.Log.Handler(), otelslog.NewHandler(scope, otelslog.WithLoggerProvider(provider))))
	t.closers = append(t.closers, provider.Shutdown)
	return nil
}

type correlated struct {
	slog.Handler
}

func (c correlated) Handle(ctx context.Context, record slog.Record) error {
	if span := trace.SpanContextFromContext(ctx); span.IsValid() {
		record.AddAttrs(slog.String("trace_id", span.TraceID().String()), slog.String("span_id", span.SpanID().String()))
	}
	return c.Handler.Handle(ctx, record)
}

func (c correlated) WithAttrs(attributes []slog.Attr) slog.Handler {
	return correlated{c.Handler.WithAttrs(attributes)}
}

func (c correlated) WithGroup(name string) slog.Handler {
	return correlated{c.Handler.WithGroup(name)}
}
