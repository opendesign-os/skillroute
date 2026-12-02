package app

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"path/filepath"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/api"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/clients"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/services"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/tasks"
)

type Dependencies struct {
	Pool     *pgxpool.Pool
	Storage  *repositories.Storage
	Encoder  *clients.Encoder
	Chat     *clients.Chat
	Remotes  []domain.Remote
	Verifier api.Verifier
	Local    *domain.Caller
	Domains  []string
	Webhook  string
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
		Remotes: d.Remotes, Domains: d.Domains, Webhook: d.Webhook, Personal: d.Local != nil,
	})
	tasks.Register(workers, s, d.Grace)
	server := api.New(api.Options{Services: s, Local: d.Local, Verifier: d.Verifier, Ping: d.Pool.Ping, Log: d.Log})
	return &App{Handler: server.Handler, Queue: queue, Services: s}, nil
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
	address := c.Database
	if address == "" {
		embedded, stop, err := repositories.Embedded(ctx, filepath.Join(c.Data, "postgres"))
		if err != nil {
			return nil, err
		}
		address, closers = embedded, append(closers, stop)
	}
	pool, err := repositories.Connect(ctx, address)
	if err != nil {
		return fail(err)
	}
	closers = append(closers, func() error { pool.Close(); return nil })
	content, err := repositories.Open(ctx, c.Storage)
	if err != nil {
		return fail(err)
	}
	closers = append(closers, content.Close)
	d := Dependencies{Pool: pool, Storage: content, Remotes: []domain.Remote{clients.NewFetcher(c.Git)}, Domains: c.Domains, Webhook: c.Webhook, Grace: c.Grace, Log: log}
	if c.Encoder != "" {
		d.Encoder = clients.NewEncoder(c.Encoder)
	}
	if c.Model != "" {
		d.Chat = clients.NewChat(c.Model, c.Domains)
	}
	if c.Identity != nil {
		verifier, err := clients.NewVerifier(ctx, *c.Identity)
		if err != nil {
			return fail(err)
		}
		d.Verifier = verifier
	} else {
		d.Local = &domain.Caller{User: c.User, Admins: []string{domain.Everything}, Reviewer: true}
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
	server := &http.Server{Addr: listen, Handler: a.Handler, ReadHeaderTimeout: 10 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdown); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (a *App) Close() error {
	var errs []error
	for _, closer := range slices.Backward(a.closers) {
		errs = append(errs, closer())
	}
	return errors.Join(errs...)
}
