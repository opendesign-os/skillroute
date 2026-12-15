package adapter

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
	"go.opentelemetry.io/otel/trace"

	"github.com/opendesign-os/skillroute/packages/go/telemetry"
)

const toolError = "tool_error"

var tracer = otel.Tracer("github.com/opendesign-os/skillroute/packages/go/adapter")

func observe(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, request mcp.Request) (mcp.Result, error) {
		ctx, span := start(ctx, method, request)
		result, err := next(ctx, method, request)
		var failure *jsonrpc.Error
		if errors.As(err, &failure) {
			span.SetAttributes(attribute.String("rpc.response.status_code", strconv.FormatInt(failure.Code, 10)))
		}
		if called, ok := result.(*mcp.CallToolResult); ok && called.IsError {
			span.SetAttributes(semconv.ErrorTypeKey.String(toolError))
			span.SetStatus(codes.Error, toolError)
		}
		telemetry.End(span, err)
		return result, err
	}
}

func start(ctx context.Context, method string, request mcp.Request) (context.Context, trace.Span) {
	name, attributes := method, []attribute.KeyValue{attribute.String("mcp.method.name", method)}
	if id := request.GetID(); id.IsValid() {
		attributes = append(attributes, attribute.String("jsonrpc.request.id", fmt.Sprint(id.Raw())))
	}
	if versioned, ok := request.(interface{ ProtocolVersion() string }); ok && versioned.ProtocolVersion() != "" {
		attributes = append(attributes, attribute.String("mcp.protocol.version", versioned.ProtocolVersion()))
	}
	ambient := trace.SpanContextFromContext(ctx)
	if parameters := request.GetParams(); parameters != nil && !reflect.ValueOf(parameters).IsNil() {
		ctx = extract(ctx, parameters.GetMeta())
		switch parameters := parameters.(type) {
		case *mcp.CallToolParamsRaw:
			name += " " + parameters.Name
			attributes = append(attributes, attribute.String("gen_ai.operation.name", "execute_tool"), attribute.String("gen_ai.tool.name", parameters.Name))
		case *mcp.GetPromptParams:
			name += " " + parameters.Name
			attributes = append(attributes, attribute.String("gen_ai.prompt.name", parameters.Name))
		case *mcp.ReadResourceParams:
			attributes = append(attributes, attribute.String("mcp.resource.uri", parameters.URI))
		case *GetSkillParams:
			attributes = append(attributes, attribute.String("mcp.resource.uri", parameters.URI))
		case *ReadDirectoryParams:
			attributes = append(attributes, attribute.String("mcp.resource.uri", parameters.URI))
		}
	}
	options := []trace.SpanStartOption{trace.WithSpanKind(trace.SpanKindServer), trace.WithAttributes(attributes...)}
	if ambient.IsValid() && !ambient.Equal(trace.SpanContextFromContext(ctx)) {
		options = append(options, trace.WithLinks(trace.Link{SpanContext: ambient}))
	}
	return tracer.Start(ctx, name, options...)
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
