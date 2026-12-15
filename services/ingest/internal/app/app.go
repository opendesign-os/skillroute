package app

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/opendesign-os/skillroute/services/ingest/internal/api"
	"github.com/opendesign-os/skillroute/services/ingest/internal/clients"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/services"
	"github.com/opendesign-os/skillroute/services/ingest/internal/tasks"
	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

type Dependencies struct {
	Pool     *pgxpool.Pool
	Storage  *content.Storage
	Encoder  *encoder.Client
	Chat     *clients.Chat
	Remotes  []domain.Remote
	Verifier *access.Verifier
	Domains  []string
	Webhook  string
	Console  string
	Grace    time.Duration
	Log      *slog.Logger
}

type App struct {
	Handler  http.Handler
	Queue    *river.Client[pgx.Tx]
	Services *services.Services
	closers  []func() error
}

func New(d Dependencies) (*App, error) {
	if d.Log == nil {
		d.Log = slog.Default()
	}
	workers := river.NewWorkers()
	queue, err := tasks.Queue(d.Pool, workers, d.Log)
	if err != nil {
		return nil, err
	}
	s := services.New(services.Options{
		Store: repositories.New(d.Pool, queue), Storage: d.Storage, Encoder: d.Encoder, Chat: d.Chat,
		Remotes: d.Remotes, Domains: d.Domains, Webhook: d.Webhook,
	})
	tasks.Register(workers, s, d.Grace)
	server := api.New(api.Options{Services: s, Verifier: d.Verifier, Ping: d.Pool.Ping, Log: d.Log})
	return &App{Handler: api.Console(d.Console, server.Handler), Queue: queue, Services: s}, nil
}

func Contract() ([]byte, error) {
	server := api.New(api.Options{Services: services.New(services.Options{})})
	return json.MarshalIndent(server.API.OpenAPI(), "", "  ")
}

func Open(ctx context.Context, c Config, log *slog.Logger) (*App, error) {
	var closers []func() error
	fail := func(err error) (*App, error) {
		for _, closer := range slices.Backward(closers) {
			_ = closer()
		}
		return nil, err
	}
	verifier, err := access.NewVerifier(ctx, *c.Identity)
	if err != nil {
		return nil, err
	}
	pool, err := repositories.Connect(ctx, c.Database)
	if err != nil {
		return fail(err)
	}
	closers = append(closers, func() error { pool.Close(); return nil })
	storage, err := content.Open(ctx, c.Storage)
	if err != nil {
		return fail(err)
	}
	closers = append(closers, storage.Close)
	d := Dependencies{Pool: pool, Storage: storage, Verifier: verifier, Remotes: []domain.Remote{clients.NewFetcher(c.Git)}, Domains: c.Domains, Webhook: c.Webhook, Console: c.Console, Grace: c.Grace, Log: log}
	if c.Encoder != "" {
		d.Encoder = encoder.New(c.Encoder)
	}
	if c.Annotate.Model != "" {
		d.Chat = clients.NewChat(c.Annotate, c.Domains)
	}
	a, err := New(d)
	if err != nil {
		return fail(err)
	}
	a.closers = closers
	return a, nil
}

func (a *App) Serve(ctx context.Context, listen string) error {
	if err := a.Queue.Start(ctx); err != nil {
		return err
	}
	defer func() { _ = a.Queue.Stop(context.WithoutCancel(ctx)) }()
	return rest.Serve(ctx, listen, a.Handler)
}

func (a *App) Close() error {
	var errs []error
	for _, closer := range slices.Backward(a.closers) {
		errs = append(errs, closer())
	}
	return errors.Join(errs...)
}
