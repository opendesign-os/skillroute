package router

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"golang.org/x/oauth2"

	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
)

//go:generate go tool oapi-codegen -config oapi-codegen.yaml ../../../../../services/router/docs/openapi.json

const contentType = "application/json"

type doer struct {
	client *http.Client
}

func (d doer) Do(request *http.Request) (*http.Response, error) {
	response, err := d.client.Do(request)
	if err != nil || response.StatusCode < http.StatusMultipleChoices {
		return response, err
	}
	defer func() { _ = response.Body.Close() }()
	return nil, problem.Decode(response)
}

type Router struct {
	client *Client
}

func New(server string, source oauth2.TokenSource, agent func(context.Context) string) (*Router, error) {
	transport := otelhttp.NewTransport(nil)
	if source != nil {
		transport = &oauth2.Transport{Source: source, Base: transport}
	}
	identify := WithRequestEditorFn(func(ctx context.Context, request *http.Request) error {
		request.Header.Set("User-Agent", agent(ctx))
		return nil
	})
	client, err := NewClient(server, WithHTTPClient(doer{client: &http.Client{Timeout: 30 * time.Second, Transport: transport}}), identify)
	if err != nil {
		return nil, err
	}
	return &Router{client: client}, nil
}

func (r *Router) Route(ctx context.Context, task protocol.Task) (protocol.Trace, error) {
	data, err := json.Marshal(task)
	if err != nil {
		return protocol.Trace{}, err
	}
	response, err := r.client.CreateTraceWithBody(ctx, nil, contentType, bytes.NewReader(data))
	return decode[protocol.Trace](response, err)
}

func (r *Router) List(ctx context.Context, query protocol.SkillQuery) (protocol.Skills, error) {
	response, err := r.client.ListSkills(ctx, &ListSkillsParams{After: optional(query.After), Limit: optional(query.Limit)})
	return decode[protocol.Skills](response, err)
}

func (r *Router) Get(ctx context.Context, in protocol.SkillPath) (protocol.Manifest, error) {
	response, err := r.client.GetSkill(ctx, in.Skill, &GetSkillParams{Version: optional(in.Version)})
	return decode[protocol.Manifest](response, err)
}

func (r *Router) Read(ctx context.Context, in protocol.FilePath) ([]byte, error) {
	response, err := r.client.ReadFile(ctx, in.File, &ReadFileParams{Version: optional(in.Version)})
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	return io.ReadAll(response.Body)
}

func (r *Router) Feedback(ctx context.Context, outcome protocol.Outcome) error {
	data, err := json.Marshal(outcome)
	if err != nil {
		return err
	}
	response, err := r.client.CreateOutcomeWithBody(ctx, contentType, bytes.NewReader(data))
	if err != nil {
		return err
	}
	return response.Body.Close()
}

func (r *Router) Report(ctx context.Context, reports protocol.Reports) error {
	data, err := json.Marshal(reports)
	if err != nil {
		return err
	}
	response, err := r.client.CreateCallsWithBody(ctx, contentType, bytes.NewReader(data))
	if err != nil {
		return err
	}
	return response.Body.Close()
}

func (r *Router) Events(ctx context.Context, query protocol.EventQuery) (protocol.Events, error) {
	response, err := r.client.ListEvents(ctx, &ListEventsParams{After: optional(query.After), Limit: optional(query.Limit)})
	return decode[protocol.Events](response, err)
}

func (r *Router) Commands(ctx context.Context) ([]string, error) {
	response, err := r.client.ListCommands(ctx)
	commands, err := decode[protocol.Commands](response, err)
	return commands.Commands, err
}

func (r *Router) Health(ctx context.Context) (protocol.Health, error) {
	response, err := r.client.Health(ctx)
	return decode[protocol.Health](response, err)
}

func decode[T any](response *http.Response, err error) (T, error) {
	var value T
	if err != nil {
		return value, err
	}
	defer func() { _ = response.Body.Close() }()
	err = json.NewDecoder(response.Body).Decode(&value)
	return value, err
}

func optional[T comparable](value T) *T {
	var zero T
	if value == zero {
		return nil
	}
	return &value
}
