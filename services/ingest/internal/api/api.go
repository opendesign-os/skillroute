package api

import (
	"context"
	"embed"
	"log/slog"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/ingest/internal/services"
)

//go:embed locales
var locales embed.FS

const description = `Management API of the skillroute ingest service: uploads and git sources, review and publishing, channels, overrides, visibility and grants.

- {skill} in a path is the skill URI without skill://, URL-encoded as a whole, such as acme%2Fbilling%2Frefunds; {namespace} and {principal} are encoded the same way.
- Every endpoint except /health and /webhooks/{kind} needs a Bearer token issued by the identity provider.
- Error messages follow Accept-Language: en-US (default) or zh-CN.`

type Options struct {
	Services *services.Services
	Verifier *access.Verifier
	Ping     func(context.Context) error
	Log      *slog.Logger
}

func New(options Options) *rest.Server {
	public := rest.NewServer(rest.Options{Title: "skillroute ingest", Version: "0.1.0", Description: description, Locales: locales, Log: options.Log})
	register(public, access.Secure(public, options.Verifier, `Bearer realm="skillroute"`), &handlers{services: options.Services, ping: options.Ping})
	return public
}
