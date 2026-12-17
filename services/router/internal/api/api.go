package api

import (
	"context"
	"embed"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/opendesign-os/skillroute/packages/go/adapter"
	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/policy"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/router/internal/services"
)

//go:embed locales
var locales embed.FS

const (
	version  = "0.1.0"
	endpoint = "/mcp"
)

const description = `API of the skillroute router: routing, skill and file reads, feedback, call records, usage and change events. The MCP adapter and Edge are both built on it.

- {skill} in a path is the skill URI without skill://, URL-encoded as a whole, such as acme%2Fbilling%2Frefunds; {file} is the file URI without skill://, encoded the same way.
- Every endpoint except /health needs a Bearer token issued by the login service or an API key; /.well-known/oauth-protected-resource (RFC 9728) names the authorization server.
- The harness is the first product of the User-Agent; Edge puts the host before itself, such as claude-code/2.1 skillroute-edge/0.1.
- Error messages follow Accept-Language: en-US (default) or zh-CN.
- MCP (Streamable HTTP, stateless) is at /mcp.`

type Options struct {
	Services *services.Services
	Module   *iam.Module
	URL      string
	Ping     func(context.Context) error
	Log      *slog.Logger
}

func Resources(url string) []string {
	return []string{url, url + endpoint}
}

func New(options Options) *rest.Server {
	if options.Log == nil {
		options.Log = slog.Default()
	}
	public := rest.NewServer(rest.Options{Title: "skillroute router", Version: version, Description: description, Locales: locales, Log: options.Log})
	identified := huma.NewGroup(options.Module.Secure(public))
	identified.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		next(huma.WithContext(ctx, protocol.NewContext(ctx.Context(), protocol.Product(ctx.Header("User-Agent")))))
	})
	register(public, identified, &handlers{services: options.Services, ping: options.Ping})
	guard := options.Module.Protect(options.URL + endpoint)
	public.Handle("GET "+iam.MetadataPath, options.Module.Metadata())
	public.Handle("GET "+iam.MetadataPath+endpoint, guard.Metadata())
	server := adapter.NewServer(service{options.Services}, version, options.Log)
	transport := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, Logger: options.Log})
	public.Handle(endpoint, guard.Require(scoped(options.Module, guard, options.Log, transport)))
	return public
}

func scoped(module *iam.Module, guard *iam.Guard, log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		ctx := protocol.NewContext(request.Context(), protocol.Product(request.Header.Get("User-Agent")))
		caller := iam.FromContext(ctx)
		decision, err := module.Decide(ctx, caller, policy.Read)
		if err == nil && !decision.Capped {
			next.ServeHTTP(writer, request.WithContext(ctx))
			return
		}
		if err == nil {
			err = guard.Forbidden(ctx, caller, policy.Read, iam.Target{Personal: true, Owner: caller.MemberID()}, problem.Forbidden("Permission %s required", policy.Read))
		}
		var headered huma.HeadersError
		if errors.As(err, &headered) {
			for name, values := range headered.GetHeaders() {
				writer.Header()[name] = values
			}
		}
		var failure *problem.ErrorModel
		if !errors.As(err, &failure) {
			log.ErrorContext(ctx, "request failed", "error", err)
			failure = problem.Fail(http.StatusInternalServerError, "Internal error; see the service logs")
		}
		rest.Refuse(writer, request, failure)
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
