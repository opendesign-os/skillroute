package api

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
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

const (
	version  = "0.1.0"
	metadata = "/.well-known/oauth-protected-resource"
)

const description = `skillroute 路由服务的接口：路由、技能与文件读取、使用反馈、变更事件。MCP 适配层和 Edge 都建立在这套接口上。

- 路径里的 {skill} 是去掉 skill:// 的技能 URI，整体 URL 编码，如 acme%2Fbilling%2Frefunds；{file} 是去掉 skill:// 的文件 URI，同样整体编码。
- 除 /health 外都需要身份提供方签发的 Bearer 令牌；令牌从哪个身份提供方取见 /.well-known/oauth-protected-resource（RFC 9728）。
- MCP（Streamable HTTP，无状态）在 /mcp。`

type Options struct {
	Services *services.Services
	Verifier *access.Verifier
	URL      string
	Issuer   string
	Ping     func(context.Context) error
	Log      *slog.Logger
}

type Server struct {
	API     huma.API
	Handler http.Handler
}

func New(o Options) *Server {
	if o.Log == nil {
		o.Log = slog.Default()
	}
	mux := http.NewServeMux()
	public := rest.New(mux, rest.Config("skillroute router", version, description), o.Log)
	register(public, access.Secure(public, o.Verifier, challenge(o.URL+metadata)), &handlers{services: o.Services, ping: o.Ping})
	mux.Handle("GET "+metadata, auth.ProtectedResourceMetadataHandler(resource(o.URL, o.Issuer)))
	mux.Handle("GET "+metadata+"/mcp", auth.ProtectedResourceMetadataHandler(resource(o.URL+"/mcp", o.Issuer)))
	server := adapter.NewServer(service{o.Services}, version)
	transport := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true, Logger: o.Log})
	mux.Handle("/mcp", access.Require(o.Verifier, challenge(o.URL+metadata+"/mcp"), transport))
	return &Server{API: public, Handler: rest.Handler(mux)}
}

func challenge(url string) string {
	return fmt.Sprintf("Bearer resource_metadata=%q", url)
}

func resource(url, issuer string) *oauthex.ProtectedResourceMetadata {
	return &oauthex.ProtectedResourceMetadata{Resource: url, AuthorizationServers: []string{issuer}, BearerMethodsSupported: []string{"header"}, ResourceName: adapter.Name}
}

type service struct {
	services *services.Services
}

func (s service) Route(ctx context.Context, task protocol.Task) (protocol.Trace, error) {
	return s.services.Router.Route(ctx, access.FromContext(ctx), task, false)
}

func (s service) List(ctx context.Context, q protocol.SkillQuery) (protocol.Skills, error) {
	return s.services.Catalog.List(ctx, access.FromContext(ctx), q)
}

func (s service) Get(ctx context.Context, in protocol.SkillPath) (protocol.Manifest, error) {
	return s.services.Catalog.Get(ctx, access.FromContext(ctx), in)
}

func (s service) Read(ctx context.Context, in protocol.FilePath) (skill.Content, error) {
	return s.services.Catalog.Read(ctx, access.FromContext(ctx), in)
}

func (s service) Feedback(ctx context.Context, o protocol.Outcome) error {
	return s.services.Router.Feedback(ctx, o)
}
