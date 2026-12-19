package app

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/disk"
	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/ingest"
	"github.com/opendesign-os/skillroute/packages/go/lexicon"
	"github.com/opendesign-os/skillroute/packages/go/policy"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/packages/go/telemetry"
	"github.com/opendesign-os/skillroute/services/router/internal/api"
	"github.com/opendesign-os/skillroute/services/router/internal/clients"
	"github.com/opendesign-os/skillroute/services/router/internal/domain"
	"github.com/opendesign-os/skillroute/services/router/internal/models"
	"github.com/opendesign-os/skillroute/services/router/internal/repositories"
	"github.com/opendesign-os/skillroute/services/router/internal/services"
	"github.com/opendesign-os/skillroute/services/router/internal/tasks"
)

const interval = 2 * time.Second

type Dataset struct {
	Name      string
	Tasks     string
	Relevance string
}

type App struct {
	Handler  http.Handler
	Services *services.Services
	Module   *iam.Module
	Log      *slog.Logger
	closers  []func() error
}

func Contract(ctx context.Context) ([]byte, error) {
	module, err := iam.New(ctx, iam.Options{Products: []iam.Registry{policy.Registry()}})
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(api.New(api.Options{Module: module}).OpenAPI(), "", "  ")
}

func Migrate(ctx context.Context, database string) error {
	return repositories.Migrate(ctx, database)
}

func Open(ctx context.Context, config Config) (*App, error) {
	signals, err := telemetry.Start(ctx, "skillroute-router")
	if err != nil {
		return nil, err
	}
	app := &App{Log: signals.Log, closers: []func() error{signals.Close}}
	fail := func(err error) (*App, error) {
		_ = app.Close()
		return nil, err
	}
	pool, err := repositories.Connect(ctx, config.Database.URL)
	if err != nil {
		return fail(err)
	}
	app.closers = append(app.closers, func() error { pool.Close(); return nil })
	if app.Module, err = iam.New(ctx, iam.Options{Pool: pool, Products: []iam.Registry{policy.Registry()}, Issuer: config.Issuer(), Audience: config.Origin(), Resources: config.Resources(), Log: signals.Log}); err != nil {
		return fail(err)
	}
	storage, err := content.Open(ctx, config.Storage)
	if err != nil {
		return fail(err)
	}
	app.closers = append(app.closers, storage.Close)
	index, err := lexicon.OpenIndex(ctx)
	if err != nil {
		return fail(err)
	}
	app.closers = append(app.closers, index.Close)
	options := services.Options{Store: repositories.New(pool), Module: app.Module, Index: index, Storage: storage, Policy: config.Policy, Retention: config.Retention, Redact: config.Redact, Secret: config.Secret, Log: signals.Log}
	if config.Encoder != "" {
		if options.Encoder, err = encoder.New(config.Encoder); err != nil {
			return fail(err)
		}
	}
	if rerank := config.Rerank; rerank.URL != "" {
		options.Reranker = clients.NewReranker(rerank.Options)
	}
	if options.Ingest, err = ingest.New(config.Ingest, nil); err != nil {
		return fail(err)
	}
	if app.Services, err = services.New(options); err != nil {
		return fail(err)
	}
	if err := app.Services.Router.Build(ctx); err != nil {
		return fail(err)
	}
	app.Handler = api.New(api.Options{Services: app.Services, Module: app.Module, Origin: config.Origin(), Prefix: config.Path(), Ping: pool.Ping, Log: signals.Log})
	return app, nil
}

func (a *App) Serve(ctx context.Context, listen string) error {
	router := a.Services.Router
	work, cancel := context.WithCancel(context.WithoutCancel(ctx))
	var running sync.WaitGroup
	running.Go(func() { router.Run(work) })
	running.Go(func() { a.Services.Calls.Run(work) })
	go a.Module.Watch(work)
	go tasks.Sync(work, router, interval, a.Log)
	go tasks.Summarize(work, a.Services.Records, router, time.Hour, a.Log)
	err := rest.Serve(ctx, listen, a.Handler)
	cancel()
	running.Wait()
	return err
}

func (a *App) Close() error {
	var errs []error
	for _, closer := range slices.Backward(a.closers) {
		errs = append(errs, closer())
	}
	return errors.Join(errs...)
}

func Evaluate(ctx context.Context, config Config, source Dataset) (models.Eval, error) {
	var dataset domain.Dataset
	var err error
	if dataset.Tasks, err = os.ReadFile(source.Tasks); err != nil {
		return models.Eval{}, err
	}
	if dataset.Relevance, err = os.ReadFile(source.Relevance); err != nil {
		return models.Eval{}, err
	}
	cases, err := dataset.Parse()
	if err != nil {
		return models.Eval{}, err
	}
	app, err := Open(ctx, config)
	if err != nil {
		return models.Eval{}, err
	}
	defer func() { _ = app.Close() }()
	return app.Services.Evals.Run(ctx, source.Name, cases)
}

func Labels(ctx context.Context, database string, days int, directory string) (int, error) {
	pool, err := repositories.Connect(ctx, database)
	if err != nil {
		return 0, err
	}
	defer pool.Close()
	service, err := services.New(services.Options{Store: repositories.New(pool)})
	if err != nil {
		return 0, err
	}
	cases, err := service.Records.Labels(ctx, time.Now().AddDate(0, 0, -days))
	if err != nil {
		return 0, err
	}
	dataset, err := domain.Encode(cases)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(directory, 0o750); err != nil {
		return 0, err
	}
	if err := disk.Write(filepath.Join(directory, "tasks.jsonl"), dataset.Tasks, 0o600); err != nil {
		return 0, err
	}
	return len(cases), disk.Write(filepath.Join(directory, "relevance.json"), dataset.Relevance, 0o600)
}
