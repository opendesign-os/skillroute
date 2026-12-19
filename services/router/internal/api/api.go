package api

import (
	"context"
	"embed"
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/opendesign-os/skillroute/packages/go/adapter"
	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/policy"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/router/internal/domain"
	"github.com/opendesign-os/skillroute/services/router/internal/services"
)

//go:embed locales
var locales embed.FS

const version = "0.1.0"

const description = `API of the skillroute router: routing, skill and file reads, feedback, call records, usage and change events. Edge and the MCP endpoint are built on it, and on the ingest API for publishing.

- The router serves this API under the path of its URL, /api behind the gateway, and MCP at /mcp; the gateway forwards both unchanged.
- {skill} in a path is the skill URI without skill://, URL-encoded as a whole, such as acme%2Fbilling%2Frefunds; {file} is the file URI without skill://, encoded the same way.
- Every endpoint except /health needs a Bearer token issued by the login service or an API key; /.well-known/oauth-protected-resource followed by the path of the URL, such as /.well-known/oauth-protected-resource/api (RFC 9728), names the authorization server.
- The harness is the first product of the User-Agent; Edge puts the host before itself, such as claude-code/2.1 skillroute-edge/0.1.
- Each call is recorded with its entrypoint: web for tokens of the console client, mcp for /mcp, Edge reports, tokens of the Edge client and User-Agents carrying skillroute-edge, and api otherwise.
- Error messages follow Accept-Language: en-US (default) or zh-CN.
- MCP (Streamable HTTP, stateless) is at /mcp. It is the only MCP endpoint of skillroute and has every tool: route, load, read and feedback run in the router, and upload, revise and update call the ingest API with the caller's own Authorization header. Its protected resource is <origin>/mcp, described at <origin>/.well-known/oauth-protected-resource/mcp; each tool checks the caller's permissions itself.`

type Options struct {
	Services *services.Services
	Module   *iam.Module
	Origin   string
	Prefix   string
	Ping     func(context.Context) error
	Log      *slog.Logger
}

type authorization struct{}

func New(options Options) *rest.Server {
	if options.Log == nil {
		options.Log = slog.Default()
	}
	public := rest.NewServer(rest.Options{Title: "skillroute router", Version: version, Description: description, Prefix: options.Prefix, Locales: locales, Log: options.Log})
	identified := huma.NewGroup(options.Module.Secure(public))
	identified.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		agent := ctx.Header("User-Agent")
		scoped := protocol.NewContext(ctx.Context(), protocol.Product(agent))
		next(huma.WithContext(ctx, domain.NewContext(scoped, entrypoint(iam.FromContext(scoped).Client, agent))))
	})
	register(public, identified, &handlers{services: options.Services, module: options.Module, guard: options.Module.Protect(options.Origin + adapter.Endpoint), prefix: options.Prefix, ping: options.Ping, log: options.Log})
	return public
}

func entrypoint(client, agent string) string {
	switch {
	case client == policy.Console:
		return domain.Web
	case client == policy.Edge || strings.Contains(agent, policy.Edge+"/"):
		return domain.MCP
	}
	return domain.API
}

func (h *handlers) transport() http.Handler {
	server := adapter.NewServer(service{h.services}, version, h.log)
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, MaxRequestBodyBytes: adapter.Limit, Logger: h.log})
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		ctx := protocol.NewContext(request.Context(), protocol.Product(request.Header.Get("User-Agent")))
		ctx = domain.NewContext(ctx, domain.MCP)
		ctx = context.WithValue(ctx, authorization{}, request.Header.Get("Authorization"))
		handler.ServeHTTP(writer, request.WithContext(ctx))
	})
}

type service struct {
	services *services.Services
}

func (s service) Route(ctx context.Context, task protocol.Task) (protocol.Trace, error) {
	return s.services.Router.Route(ctx, iam.FromContext(ctx), task)
}

func (s service) List(ctx context.Context, query protocol.SkillQuery) (protocol.Skills, error) {
	return s.services.Catalog.List(ctx, iam.FromContext(ctx), query)
}

func (s service) Get(ctx context.Context, in protocol.SkillPath) (protocol.Manifest, error) {
	return s.services.Catalog.Get(ctx, iam.FromContext(ctx), in)
}

func (s service) Read(ctx context.Context, in protocol.FilePath) (skill.Content, error) {
	return s.services.Catalog.Read(ctx, iam.FromContext(ctx), in)
}

func (s service) Feedback(ctx context.Context, outcome protocol.Outcome) error {
	return s.services.Router.Feedback(ctx, iam.FromContext(ctx), outcome)
}

func (s service) Upload(ctx context.Context, in adapter.UploadParams) (adapter.Submission, error) {
	return s.services.Publisher.Upload(ctx, credentials(ctx), in)
}

func (s service) Revise(ctx context.Context, in adapter.ReviseParams) (adapter.Submission, error) {
	return s.services.Publisher.Revise(ctx, credentials(ctx), in)
}

func (s service) Update(ctx context.Context, in adapter.UpdateParams) (adapter.Skill, error) {
	return s.services.Publisher.Update(ctx, credentials(ctx), in)
}

func credentials(ctx context.Context) services.Credentials {
	value, _ := ctx.Value(authorization{}).(string)
	return services.Credentials{Authorization: value, Address: iam.FromContext(ctx).Address}
}
