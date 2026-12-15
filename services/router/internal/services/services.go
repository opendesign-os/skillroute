package services

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/lexicon"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/router/internal/clients"
	"github.com/opendesign-os/skillroute/services/router/internal/repositories"
)

type Options struct {
	Store     *repositories.Store
	Index     *lexicon.Index
	Storage   *content.Storage
	Encoder   *encoder.Client
	Reranker  *clients.Reranker
	Policy    Policy
	Retention time.Duration
	Redact    []string
	Log       *slog.Logger
}

type Services struct {
	Router  *Router
	Catalog *Catalog
	Records *Records
	Evals   *Evals
}

func New(o Options) (*Services, error) {
	if o.Log == nil {
		o.Log = slog.Default()
	}
	router, err := newRouter(o)
	if err != nil {
		return nil, err
	}
	return &Services{Router: router, Catalog: &Catalog{store: o.Store, storage: o.Storage}, Records: &Records{store: o.Store, retention: o.Retention, log: o.Log}, Evals: &Evals{store: o.Store, router: router}}, nil
}

func grants(ctx context.Context, store *repositories.Store, caller access.Caller) ([]access.Grant, error) {
	rows, err := store.Grants(ctx, caller.Principals())
	out := make([]access.Grant, len(rows))
	for i, g := range rows {
		out[i] = access.Grant(g)
	}
	return out, err
}

func sees(caller access.Caller, grants []access.Grant, uri, owner, visibility string) (access.Role, bool) {
	role := caller.RoleOf(skill.Path(uri), grants)
	return role, caller.Sees(owner, visibility, role)
}

func missing(format string, args ...any) error {
	return rest.Fail(http.StatusNotFound, fmt.Sprintf(format, args...))
}

func invalid(format string, args ...any) error {
	return rest.Fail(http.StatusUnprocessableEntity, fmt.Sprintf(format, args...))
}

func unavailable(format string, args ...any) error {
	return rest.Fail(http.StatusBadGateway, fmt.Sprintf(format, args...))
}
