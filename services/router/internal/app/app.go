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
	"time"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/lexicon"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/services/router/internal/api"
	"github.com/opendesign-os/skillroute/services/router/internal/clients"
	"github.com/opendesign-os/skillroute/services/router/internal/domain"
	"github.com/opendesign-os/skillroute/services/router/internal/models"
	"github.com/opendesign-os/skillroute/services/router/internal/repositories"
	"github.com/opendesign-os/skillroute/services/router/internal/services"
	"github.com/opendesign-os/skillroute/services/router/internal/tasks"
)

const interval = 2 * time.Second

type App struct {
	Handler  http.Handler
	Services *services.Services
	log      *slog.Logger
	closers  []func() error
}

func Contract() ([]byte, error) {
	server := api.New(api.Options{})
	return json.MarshalIndent(server.API.OpenAPI(), "", "  ")
}

func Open(ctx context.Context, c Config, log *slog.Logger) (*App, error) {
	verifier, err := access.NewVerifier(ctx, *c.Identity)
	if err != nil {
		return nil, err
	}
	a := &App{log: log}
	fail := func(err error) (*App, error) {
		_ = a.Close()
		return nil, err
	}
	pool, err := repositories.Connect(ctx, c.Database)
	if err != nil {
		return fail(err)
	}
	a.closers = append(a.closers, func() error { pool.Close(); return nil })
	storage, err := content.Open(ctx, c.Storage)
	if err != nil {
		return fail(err)
	}
	a.closers = append(a.closers, storage.Close)
	index, err := lexicon.OpenIndex()
	if err != nil {
		return fail(err)
	}
	a.closers = append(a.closers, index.Close)
	o := services.Options{Store: repositories.New(pool), Index: index, Storage: storage, Policy: c.Policy, Retention: c.Retention, Redact: c.Redact, Log: log}
	if c.Encoder != "" {
		o.Encoder = encoder.New(c.Encoder)
	}
	if rerank := c.Rerank; rerank.URL != "" {
		o.Reranker = clients.NewReranker(rerank.URL, rerank.Model, rerank.Key, rerank.Instruction)
	}
	if a.Services, err = services.New(o); err != nil {
		return fail(err)
	}
	if err := a.Services.Router.Build(ctx); err != nil {
		return fail(err)
	}
	a.Handler = api.New(api.Options{Services: a.Services, Verifier: verifier, URL: c.URL, Issuer: c.Identity.Issuer, Ping: pool.Ping, Log: log}).Handler
	return a, nil
}

func (a *App) Serve(ctx context.Context, listen string) error {
	router := a.Services.Router
	work, cancel := context.WithCancel(context.WithoutCancel(ctx))
	done := make(chan struct{})
	go func() {
		defer close(done)
		router.Run(work)
	}()
	go tasks.Sync(work, router, interval, a.log)
	go tasks.Summarize(work, a.Services.Records, router, time.Hour, a.log)
	err := rest.Serve(ctx, listen, a.Handler)
	cancel()
	<-done
	return err
}

func (a *App) Close() error {
	var errs []error
	for _, closer := range slices.Backward(a.closers) {
		errs = append(errs, closer())
	}
	return errors.Join(errs...)
}

func Evaluate(ctx context.Context, c Config, tasks, relevance, dataset string, log *slog.Logger) (models.Eval, error) {
	tasksData, err := os.ReadFile(tasks)
	if err != nil {
		return models.Eval{}, err
	}
	relevanceData, err := os.ReadFile(relevance)
	if err != nil {
		return models.Eval{}, err
	}
	cases, err := domain.ParseCases(tasksData, relevanceData)
	if err != nil {
		return models.Eval{}, err
	}
	a, err := Open(ctx, c, log)
	if err != nil {
		return models.Eval{}, err
	}
	defer func() { _ = a.Close() }()
	return a.Services.Evals.Run(ctx, dataset, cases)
}

func Labels(ctx context.Context, c Config, days int, dir string, log *slog.Logger) (int, error) {
	pool, err := repositories.Connect(ctx, c.Database)
	if err != nil {
		return 0, err
	}
	defer pool.Close()
	s, err := services.New(services.Options{Store: repositories.New(pool), Policy: c.Policy, Log: log})
	if err != nil {
		return 0, err
	}
	cases, err := s.Records.Labels(ctx, time.Now().AddDate(0, 0, -days))
	if err != nil {
		return 0, err
	}
	tasks, relevance, err := domain.EncodeCases(cases)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}
	if err := os.WriteFile(filepath.Join(dir, "tasks.jsonl"), tasks, 0o644); err != nil {
		return 0, err
	}
	return len(cases), os.WriteFile(filepath.Join(dir, "relevance.json"), relevance, 0o644)
}
