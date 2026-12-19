package services

import (
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/ingest"
	"github.com/opendesign-os/skillroute/packages/go/lexicon"
	"github.com/opendesign-os/skillroute/services/router/internal/clients"
	"github.com/opendesign-os/skillroute/services/router/internal/repositories"
)

type Options struct {
	Store     *repositories.Store
	Module    *iam.Module
	Index     *lexicon.Index
	Storage   *content.Storage
	Encoder   *encoder.ClientWithResponses
	Reranker  *clients.Reranker
	Ingest    *ingest.Publisher
	Policy    Policy
	Retention time.Duration
	Redact    []string
	Secret    string
	Log       *slog.Logger
}

type Services struct {
	Router    *Router
	Catalog   *Catalog
	Records   *Records
	Evals     *Evals
	Calls     *Calls
	Publisher *Publisher
}

func New(options Options) (*Services, error) {
	if options.Log == nil {
		options.Log = slog.Default()
	}
	catalog := &atomic.Int64{}
	scopes := newScopes(options, catalog)
	calls, err := newCalls(options, scopes)
	if err != nil {
		return nil, err
	}
	router, err := newRouter(options, catalog, scopes, calls)
	if err != nil {
		return nil, err
	}
	skills, err := newCatalog(options, scopes, calls)
	if err != nil {
		return nil, err
	}
	return &Services{
		Router:    router,
		Catalog:   skills,
		Records:   &Records{store: options.Store, module: options.Module, scopes: scopes, calls: calls, retention: options.Retention},
		Evals:     &Evals{store: options.Store, module: options.Module, scopes: scopes, router: router},
		Calls:     calls,
		Publisher: &Publisher{ingest: options.Ingest},
	}, nil
}
