package api

import (
	"context"
	"embed"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/adapter"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/router/internal/services"
)

//go:embed locales
var locales embed.FS

const (
	version  = "0.1.0"
	metadata = "/.well-known/oauth-protected-resource"
	endpoint = "/mcp"
)

var protected = []string{"", endpoint}

const description = `API of the skillroute router: routing, skill and file reads, usage feedback and change events. The MCP adapter and Edge are both built on it.

- {skill} in a path is the skill URI without skill://, URL-encoded as a whole, such as acme%2Fbilling%2Frefunds; {file} is the file URI without skill://, encoded the same way.
- Every endpoint except /health needs a Bearer token issued by the identity provider; /.well-known/oauth-protected-resource (RFC 9728) names the provider.
- Error messages follow Accept-Language: en-US (default) or zh-CN.
- MCP (Streamable HTTP, stateless) is at /mcp.`

type Options struct {
	Services *services.Services
	Verifier *access.Verifier
	URL      string
	Issuer   string
	Ping     func(context.Context) error
	Log      *slog.Logger
}

func Resources(url string) []string {
	resources := make([]string, len(protected))
	for i, path := range protected {
		resources[i] = url + path
	}
	return resources
}

func New(options Options) *rest.Server {
	if options.Log == nil {
		options.Log = slog.Default()
	}
	public := rest.NewServer(rest.Options{Title: "skillroute router", Version: version, Description: description, Locales: locales, Log: options.Log})
	register(public, access.Secure(public, options.Verifier, challenge(options.URL+metadata)), &handlers{services: options.Services, ping: options.Ping})
	for _, path := range protected {
		public.Handle("GET "+metadata+path, auth.ProtectedResourceMetadataHandler(&oauthex.ProtectedResourceMetadata{
			Resource: options.URL + path, AuthorizationServers: []string{options.Issuer}, BearerMethodsSupported: []string{"header"}, ResourceName: adapter.Name,
		}))
	}
	server := adapter.NewServer(service{options.Services}, version)
	transport := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, Logger: options.Log})
	public.Handle(endpoint, access.Require(options.Verifier, challenge(options.URL+metadata+endpoint), transport))
	return public
}

func challenge(url string) string {
	return fmt.Sprintf("Bearer resource_metadata=%q", url)
}

type service struct {
	services *services.Services
}

func (s service) Route(ctx context.Context, task protocol.Task) (protocol.Trace, error) {
	return s.services.Router.Route(ctx, access.FromContext(ctx), task)
}

func (s service) List(ctx context.Context, query protocol.SkillQuery) (protocol.Skills, error) {
	return s.services.Catalog.List(ctx, access.FromContext(ctx), query)
}

func (s service) Get(ctx context.Context, in protocol.SkillPath) (protocol.Manifest, error) {
	return s.services.Catalog.Get(ctx, access.FromContext(ctx), in)
}

func (s service) Read(ctx context.Context, in protocol.FilePath) (skill.Content, error) {
	return s.services.Catalog.Read(ctx, access.FromContext(ctx), in)
}

func (s service) Feedback(ctx context.Context, outcome protocol.Outcome) error {
	return s.services.Router.Feedback(ctx, outcome)
}
