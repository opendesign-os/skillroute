package core

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"path/filepath"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/opendesign-os/skillroute/apps/ingest/src/api"
	"github.com/opendesign-os/skillroute/apps/ingest/src/api/dependencies"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/interfaces"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/database"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/external"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/messaging"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/storage"
	"github.com/opendesign-os/skillroute/apps/ingest/src/integrations"
	"github.com/opendesign-os/skillroute/apps/ingest/src/repositories"
	"github.com/opendesign-os/skillroute/apps/ingest/src/services"
	"github.com/opendesign-os/skillroute/apps/ingest/src/tasks"
)

type Dependencies struct {
	Pool     *pgxpool.Pool
	Storage  *storage.Storage
	Encoder  *external.Encoder
	Chat     *external.Chat
	Remotes  []interfaces.Remote
	Verifier dependencies.Verifier
	Local    *entities.Caller
	Domains  []string
	Webhook  string
	Grace    time.Duration
	Poll     time.Duration
	Log      *slog.Logger
}

type App struct {
	Handler  http.Handler
	Queue    *messaging.Queue
	Services *services.Services
	closers  []func() error
}

func New(d Dependencies) (*App, error) {
	if d.Log == nil {
		d.Log = slog.Default()
	}
	workers := river.NewWorkers()
	queue, err := messaging.New(d.Pool, workers, d.Poll, d.Log)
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
		embedded, stop, err := database.Embedded(filepath.Join(c.Data, "postgres"))
		if err != nil {
			return nil, err
		}
		address, closers = embedded, append(closers, stop)
	}
	pool, err := database.Open(ctx, address)
	if err != nil {
		return fail(err)
	}
	closers = append(closers, func() error { pool.Close(); return nil })
	content, err := storage.Open(ctx, c.Storage)
	if err != nil {
		return fail(err)
	}
	closers = append(closers, content.Close)
	d := Dependencies{Pool: pool, Storage: content, Remotes: []interfaces.Remote{integrations.NewFetcher(c.Git)}, Domains: c.Domains, Webhook: c.Webhook, Grace: c.Grace, Log: log}
	if c.Encoder != "" {
		d.Encoder = external.NewEncoder(c.Encoder)
	}
	if c.Model != "" {
		d.Chat = external.NewChat(c.Model, c.Domains)
	}
	if c.Identity != nil {
		verifier, err := integrations.NewVerifier(ctx, *c.Identity)
		if err != nil {
			return fail(err)
		}
		d.Verifier = verifier
	} else {
		d.Local = &entities.Caller{User: c.User, Admins: []string{value_objects.Everything}, Reviewer: true}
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
