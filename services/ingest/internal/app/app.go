package app

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/packages/go/telemetry"
	"github.com/opendesign-os/skillroute/services/ingest/internal/api"
	"github.com/opendesign-os/skillroute/services/ingest/internal/clients"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/services"
	"github.com/opendesign-os/skillroute/services/ingest/internal/tasks"
)

type App struct {
	Handler http.Handler
	Queue   *river.Client[pgx.Tx]
	Log     *slog.Logger
	closers []func() error
}

func Contract() ([]byte, error) {
	server := api.New(api.Options{Services: services.New(services.Options{})})
	return json.MarshalIndent(server.OpenAPI(), "", "  ")
}

func Open(ctx context.Context, config Config) (*App, error) {
	signals, err := telemetry.Start(ctx, "skillroute-ingest")
	if err != nil {
		return nil, err
	}
	closers := []func() error{signals.Close}
	fail := func(err error) (*App, error) {
		for _, closer := range slices.Backward(closers) {
			_ = closer()
		}
		return nil, err
	}
	verifier, err := access.NewVerifier(ctx, access.Options{Identity: *config.Identity})
	if err != nil {
		return fail(err)
	}
	pool, err := repositories.Connect(ctx, config.Database)
	if err != nil {
		return fail(err)
	}
	closers = append(closers, func() error { pool.Close(); return nil })
	storage, err := content.Open(ctx, config.Storage)
	if err != nil {
		return fail(err)
	}
	closers = append(closers, storage.Close)
	workers := river.NewWorkers()
	queue, err := tasks.Queue(pool, workers, signals.Log, config.Git.Interval)
	if err != nil {
		return fail(err)
	}
	detector, err := clients.NewGitleaks()
	if err != nil {
		return fail(err)
	}
	options := services.Options{
		Store: repositories.New(pool, queue), Storage: storage, Detector: detector,
		Remotes: []domain.Remote{&clients.Fetcher{Git: config.Git, Secret: config.Webhook}},
		Domains: config.Domains, Interval: config.Git.Interval, Grace: config.Grace,
	}
	if config.Encoder != "" {
		if options.Encoder, err = encoder.New(config.Encoder); err != nil {
			return fail(err)
		}
	}
	if config.Annotate.Model != "" {
		options.Annotator = clients.NewChat(config.Annotate, config.Domains)
	}
	service := services.New(options)
	tasks.Register(workers, service)
	if err := service.Sources.Observe(); err != nil {
		return fail(err)
	}
	server := api.New(api.Options{Services: service, Verifier: verifier, Ping: pool.Ping, Log: signals.Log})
	return &App{Handler: api.Console(config.Console, server), Queue: queue, Log: signals.Log, closers: closers}, nil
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
