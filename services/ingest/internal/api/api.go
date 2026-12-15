package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/opendesign-os/skillroute/services/ingest/internal/services"
	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

const description = `skillroute 入库服务的管理接口：上传和 git 来源、审核与发布、通道、人工修正、可见性与授权。

- 路径里的 {skill} 是去掉 skill:// 的技能 URI，整体 URL 编码，如 acme%2Fbilling%2Frefunds；{namespace} 和 {principal} 同样整体编码。
- 除 /health 和 /webhooks/git 外都需要身份提供方签发的 Bearer 令牌。`

type Options struct {
	Services *services.Services
	Verifier *access.Verifier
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
	public := rest.New(mux, rest.Config("skillroute ingest", "0.1.0", description), o.Log)
	register(public, access.Secure(public, o.Verifier, `Bearer realm="skillroute"`), &handlers{services: o.Services, ping: o.Ping})
	return &Server{API: public, Handler: rest.Handler(mux)}
}
