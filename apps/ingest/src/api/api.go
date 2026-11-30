package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/opendesign-os/skillroute/apps/ingest/src/api/controllers"
	"github.com/opendesign-os/skillroute/apps/ingest/src/api/dependencies"
	"github.com/opendesign-os/skillroute/apps/ingest/src/api/middlewares"
	"github.com/opendesign-os/skillroute/apps/ingest/src/api/routes"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
	"github.com/opendesign-os/skillroute/apps/ingest/src/services"
)

const description = `skillroute 入库服务的管理接口：上传和 git 来源、审核与发布、通道、人工修正、可见性与授权。

- 路径里的 {skill} 是去掉 skill:// 的技能 URI，整体 URL 编码，如 acme%2Fbilling%2Frefunds；{namespace} 和 {principal} 同样整体编码。
- 除 /health 和 /webhooks/git 外都需要身份提供方签发的 Bearer 令牌；个人模式不需要。`

type Options struct {
	Services *services.Services
	Local    *entities.Caller
	Verifier dependencies.Verifier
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
	config := huma.DefaultConfig("skillroute ingest", "0.1.0")
	config.Info.Description = description
	config.CreateHooks = nil
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{"bearer": {Type: "http", Scheme: "bearer", BearerFormat: "JWT"}}
	config.Transformers = append(config.Transformers, middlewares.Conceal(o.Log))
	public := humago.New(mux, config)
	secured := huma.NewGroup(public)
	secured.UseSimpleModifier(func(op *huma.Operation) { op.Security = []map[string][]string{{"bearer": {}}} })
	secured.UseMiddleware(middlewares.Authenticate(public, o.Local, o.Verifier))
	routes.Register(public, secured, controllers.New(o.Services, o.Ping, o.Local != nil))
	server := &Server{API: public, Handler: middlewares.Typed(middlewares.Unmatched(mux))}
	if o.Local != nil {
		server.Handler = middlewares.Local(server.Handler)
	}
	return server
}
