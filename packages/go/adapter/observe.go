package adapter

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
	"go.opentelemetry.io/otel/trace"
)

const (
	scope            = "github.com/opendesign-os/skillroute/packages/go/adapter"
	toolError        = "tool_error"
	resourceNotFound = -32002
)

var (
	tracer   = otel.Tracer(scope)
	rejected = []int64{jsonrpc.CodeParseError, jsonrpc.CodeInvalidRequest, jsonrpc.CodeMethodNotFound, jsonrpc.CodeInvalidParams, resourceNotFound}
)

func measure() (metric.Float64Histogram, error) {
	return otel.Meter(scope).Float64Histogram("mcp.server.operation.duration", metric.WithUnit("s"),
		metric.WithDescription("Duration of an MCP request or notification as observed by the server"),
		metric.WithExplicitBucketBoundaries(0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 120, 300))
}

func (a *adapter) observe(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, request mcp.Request) (mcp.Result, error) {
		began := time.Now()
		ctx, span, dimensions := a.start(ctx, method, request)
		result, err := next(ctx, method, request)
		outcome, failure := conclude(result, err)
		span.SetAttributes(outcome...)
		if failure != nil {
			span.SetStatus(codes.Error, failure.Error())
		}
		span.End()
		a.duration.Record(ctx, time.Since(began).Seconds(), metric.WithAttributes(slices.Concat(dimensions, outcome)...))
		return result, a.conceal(ctx, err)
	}
}

func (a *adapter) start(ctx context.Context, method string, request mcp.Request) (context.Context, trace.Span, []attribute.KeyValue) {
	name, transport := method, semconv.NetworkTransportPipe
	if extra := request.GetExtra(); extra != nil && extra.Header != nil {
		transport = semconv.NetworkTransportTCP
	}
	dimensions := []attribute.KeyValue{attribute.String("mcp.method.name", method), transport}
	if versioned, ok := request.(interface{ ProtocolVersion() string }); ok && versioned.ProtocolVersion() != "" {
		dimensions = append(dimensions, attribute.String("mcp.protocol.version", versioned.ProtocolVersion()))
	}
	var details []attribute.KeyValue
	if id := request.GetID(); id.IsValid() {
		details = append(details, semconv.JSONRPCRequestID(fmt.Sprint(id.Raw())))
	}
	ambient := trace.SpanContextFromContext(ctx)
	if parameters := request.GetParams(); parameters != nil && !reflect.ValueOf(parameters).IsNil() {
		ctx = extract(ctx, parameters.GetMeta())
		switch parameters := parameters.(type) {
		case *mcp.CallToolParamsRaw:
			tool := attribute.String("gen_ai.tool.name", parameters.Name)
			dimensions = append(dimensions, attribute.String("gen_ai.operation.name", "execute_tool"))
			if slices.Contains(a.tools, parameters.Name) {
				name += " " + parameters.Name
				dimensions = append(dimensions, tool)
			} else {
				details = append(details, tool)
			}
		case *mcp.GetPromptParams:
			name += " " + parameters.Name
			details = append(details, attribute.String("gen_ai.prompt.name", parameters.Name))
		case *mcp.ReadResourceParams:
			details = append(details, attribute.String("mcp.resource.uri", parameters.URI))
		case *GetSkillParams:
			details = append(details, attribute.String("mcp.resource.uri", parameters.URI))
		case *ReadDirectoryParams:
			details = append(details, attribute.String("mcp.resource.uri", parameters.URI))
		}
	}
	options := []trace.SpanStartOption{trace.WithSpanKind(trace.SpanKindServer), trace.WithAttributes(slices.Concat(dimensions, details)...)}
	if ambient.IsValid() && !ambient.Equal(trace.SpanContextFromContext(ctx)) {
		options = append(options, trace.WithLinks(trace.Link{SpanContext: ambient}))
	}
	ctx, span := tracer.Start(ctx, name, options...)
	return ctx, span, dimensions
}

func conclude(result mcp.Result, err error) ([]attribute.KeyValue, error) {
	if err != nil {
		var code int64 = jsonrpc.CodeInternalError
		var failure *jsonrpc.Error
		if errors.As(err, &failure) {
			code = failure.Code
		}
		status := strconv.FormatInt(code, 10)
		if slices.Contains(rejected, code) {
			return []attribute.KeyValue{semconv.RPCStatusCode(status)}, nil
		}
		return []attribute.KeyValue{semconv.RPCStatusCode(status), semconv.ErrorTypeKey.String(status)}, err
	}
	if called, ok := result.(*mcp.CallToolResult); ok && called.IsError {
		return []attribute.KeyValue{semconv.ErrorTypeKey.String(toolError)}, called.GetError()
	}
	return nil, nil
}

func extract(ctx context.Context, metadata map[string]any) context.Context {
	propagator := otel.GetTextMapPropagator()
	carrier := propagation.MapCarrier{}
	for _, key := range propagator.Fields() {
		if value, ok := metadata[key].(string); ok {
			carrier[key] = value
		}
	}
	return propagator.Extract(ctx, carrier)
}
