package services

import (
	"context"
	"log/slog"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/lexicon"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/router/internal/clients"
	"github.com/opendesign-os/skillroute/services/router/internal/repositories"
)

type Options struct {
	Store     *repositories.Store
	Index     *lexicon.Index
	Storage   *content.Storage
	Encoder   *encoder.ClientWithResponses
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

func New(options Options) (*Services, error) {
	if options.Log == nil {
		options.Log = slog.Default()
	}
	router, err := newRouter(options)
	if err != nil {
		return nil, err
	}
	return &Services{Router: router, Catalog: &Catalog{store: options.Store, storage: options.Storage}, Records: &Records{store: options.Store, retention: options.Retention, log: options.Log}, Evals: &Evals{store: options.Store, router: router}}, nil
}

type resource struct {
	uri        string
	visibility string
}

func sees(caller access.Caller, grants []access.Grant, target resource) (access.Role, bool) {
	role := caller.RoleOf(skill.Path(target.uri), grants)
	return role, caller.Sees(skill.Owner(target.uri), target.visibility, role)
}

type scope struct {
	everything bool
	paths      []string
}

func newScope(ctx context.Context, store *repositories.Store, caller access.Caller) (scope, error) {
	granted, err := store.Grants(ctx, caller.Principals())
	if err != nil {
		return scope{}, err
	}
	everything, paths := access.Coverage(caller.Prefixes(granted, access.Read))
	return scope{everything: everything, paths: paths}, nil
}

func next[Row, Cursor any](rows []Row, limit int32, cursor func(Row) Cursor) Cursor {
	if len(rows) == 0 || len(rows) < int(limit) {
		var none Cursor
		return none
	}
	return cursor(rows[len(rows)-1])
}
