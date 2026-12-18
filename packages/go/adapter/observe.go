package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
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

	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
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

type observer struct {
	duration metric.Float64Histogram
	tools    []string
	log      *slog.Logger
}

func newObserver(log *slog.Logger) *observer {
	duration, err := otel.Meter(scope).Float64Histogram("mcp.server.operation.duration", metric.WithUnit("s"),
		metric.WithDescription("Duration of an MCP request or notification as observed by the server"),
		metric.WithExplicitBucketBoundaries(0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 120, 300))
	if err != nil {
		panic(err)
	}
	return &observer{duration: duration, log: log}
}

func register[In, Out any](server *mcp.Server, watcher *observer, tool *mcp.Tool, run mcp.ToolHandlerFor[In, Out]) {
	mcp.AddTool(server, tool, func(ctx context.Context, request *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
		result, out, err := run(ctx, request, in)
		return result, out, watcher.conceal(ctx, err)
	})
	watcher.tools = append(watcher.tools, tool.Name)
}

func (o *observer) identify(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, request mcp.Request) (mcp.Result, error) {
		if informed, ok := request.(interface{ ClientInfo() *mcp.Implementation }); ok {
			if client := informed.ClientInfo(); client != nil && client.Name != "" {
				product := client.Name
				if client.Version != "" {
					product += "/" + client.Version
				}
				ctx = protocol.NewContext(ctx, product)
			}
		}
		return next(ctx, method, request)
	}
}

func (o *observer) conceal(ctx context.Context, err error) error {
	var failure *jsonrpc.Error
	if err == nil || errors.As(err, &failure) || errors.Is(err, context.Canceled) {
		return err
	}
	if status := problem.Status(err); status > 0 && status < http.StatusInternalServerError {
		return err
	}
	o.log.ErrorContext(ctx, "request failed", "error", err)
	return &jsonrpc.Error{Code: jsonrpc.CodeInternalError, Message: concealed}
}

func (o *observer) observe(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, request mcp.Request) (mcp.Result, error) {
		began := time.Now()
		ctx, span, dimensions := o.start(ctx, method, request)
		result, err := next(ctx, method, request)
		outcome, failure := conclude(result, err)
		span.SetAttributes(outcome...)
		if failure != nil {
			span.SetStatus(codes.Error, failure.Error())
		}
		span.End()
		o.duration.Record(ctx, time.Since(began).Seconds(), metric.WithAttributes(slices.Concat(dimensions, outcome)...))
		return result, o.conceal(ctx, err)
	}
}

func (o *observer) start(ctx context.Context, method string, request mcp.Request) (context.Context, trace.Span, []attribute.KeyValue) {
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
			if slices.Contains(o.tools, parameters.Name) {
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
