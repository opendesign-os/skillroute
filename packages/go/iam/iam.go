package iam

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/api"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/repositories"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/services"
)

const MetadataPath = "/.well-known/oauth-protected-resource"

type Options struct {
	Pool      *pgxpool.Pool
	Products  []Registry
	Hooks     Hooks
	Issuer    string
	Audience  string
	Resources []string
	Origin    string
	Log       *slog.Logger
}

type Module struct {
	*services.Services
	guard  *Guard
	issuer string
}

func New(ctx context.Context, options Options) (*Module, error) {
	resource := ""
	if len(options.Resources) > 0 {
		resource = options.Resources[0]
	}
	registry := domain.Build(options.Products...)
	if err := registry.Validate(); err != nil {
		return nil, fmt.Errorf("build registry: %w", err)
	}
	module := &Module{
		Services: services.New(services.Options{Store: repositories.New(options.Pool), Registry: registry, Hooks: options.Hooks, Issuer: options.Issuer, Audience: options.Audience, Resources: options.Resources, Metadata: metadata(resource), Origin: options.Origin, Log: options.Log}),
		issuer:   options.Issuer,
	}
	module.guard = module.Protect(resource)
	if options.Pool == nil {
		return module, nil
	}
	if err := module.Refresh(ctx); err != nil {
		return nil, fmt.Errorf("load directory: %w", err)
	}
	return module, nil
}

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	return repositories.Migrate(ctx, pool)
}

func Check(ctx context.Context, pool *pgxpool.Pool) error {
	return repositories.Check(ctx, pool)
}

func Address(request *http.Request) string {
	return services.Address(request)
}

func (m *Module) Register(public, secured huma.API) {
	api.Register(public, secured, m.Services)
}

func (m *Module) Metadata() http.Handler {
	return m.guard.Metadata()
}

func (m *Module) Secure(api huma.API) huma.API {
	return m.guard.Secure(api)
}

func (m *Module) Require(next http.Handler) http.Handler {
	return m.guard.Require(next)
}
