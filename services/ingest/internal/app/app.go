package app

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/policy"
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
	IAM     *iam.Module
	Log     *slog.Logger
	closers []func() error
}

func Contract() ([]byte, error) {
	module, err := iam.New(context.Background(), iam.Options{Products: []iam.Registry{policy.Registry()}})
	if err != nil {
		return nil, err
	}
	server := api.New(api.Options{Services: services.New(services.Options{}), IAM: module})
	return json.MarshalIndent(server.OpenAPI(), "", "  ")
}

func Migrate(ctx context.Context, config Config) error {
	return repositories.Migrate(ctx, config.Database)
}

func Recover(ctx context.Context, config Config, email string) error {
	pool, err := repositories.Connect(ctx, config.Database)
	if err != nil {
		return err
	}
	defer pool.Close()
	module, err := iam.New(ctx, iam.Options{Pool: pool, Products: []iam.Registry{policy.Registry()}})
	if err != nil {
		return err
	}
	return module.Recover(ctx, email)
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
	address, _ := url.Parse(config.URL)
	module, err := iam.New(ctx, iam.Options{
		Pool: pool, Products: []iam.Registry{policy.Registry()}, Hooks: service.Hooks(),
		Issuer: config.Identity.Issuer, Audience: config.Identity.Audience, Resources: api.Resources(config.URL),
		Origin: address.Scheme + "://" + address.Host, Log: signals.Log,
	})
	if err != nil {
		return fail(err)
	}
	service.Use(module)
	tasks.Register(workers, service, module)
	if err := service.Sources.Observe(); err != nil {
		return fail(err)
	}
	server := api.New(api.Options{Services: service, IAM: module, URL: config.URL, Ping: pool.Ping, Log: signals.Log})
	return &App{Handler: api.Console(config.Console, server), Queue: queue, IAM: module, Log: signals.Log, closers: closers}, nil
}

func (a *App) Serve(ctx context.Context, listen string) error {
	go a.IAM.Watch(ctx)
	if err := a.IAM.Install(ctx); err != nil {
		return err
	}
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
