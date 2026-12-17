package services

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/jackc/pgx/v5"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/repositories"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
)

type Options struct {
	Store     *repositories.Store
	Registry  domain.Registry
	Hooks     Hooks
	Issuer    string
	Audience  string
	Resources []string
	Metadata  string
	Origin    string
	Log       *slog.Logger
}

type Services struct {
	store     *repositories.Store
	registry  domain.Registry
	hooks     Hooks
	issuer    string
	audience  string
	resources []string
	metadata  string
	origin    string
	log       *slog.Logger
	tree      atomic.Pointer[domain.Tree]
	version   atomic.Int64
	system    atomic.Int64
	cache     *lru.Cache[string, any]
	signing   signing
	touched   sync.Map
}

type entry[T any] struct {
	value   T
	version int64
	expires time.Time
}

func New(options Options) *Services {
	if options.Log == nil {
		options.Log = slog.Default()
	}
	services := &Services{store: options.Store, registry: options.Registry, hooks: options.Hooks, issuer: options.Issuer, audience: options.Audience, resources: options.Resources, metadata: options.Metadata, origin: options.Origin, log: options.Log}
	services.cache, _ = lru.New[string, any](4096)
	services.tree.Store(domain.NewTree(nil, nil))
	return services
}

func (s *Services) Registry() domain.Registry {
	return s.registry
}

func (s *Services) Origin() string {
	return s.origin
}

func (s *Services) Tree() *domain.Tree {
	return s.tree.Load()
}

func (s *Services) Refresh(ctx context.Context) error {
	s.version.Add(1)
	tree, err := s.store.Tree(ctx)
	if err != nil {
		return err
	}
	s.tree.Store(tree)
	return nil
}

func (s *Services) Watch(ctx context.Context) {
	s.store.Listen(ctx, s.log, func() {
		if err := s.Refresh(ctx); err != nil && ctx.Err() == nil {
			s.log.Error("reload directory", "error", err)
		}
	})
}

func (s *Services) changed(ctx context.Context) {
	if err := s.Refresh(context.WithoutCancel(ctx)); err != nil {
		s.log.Error("reload directory", "error", err)
	}
}

func (s *Services) transact(ctx context.Context, work func(pgx.Tx, *schemas.Queries) error) error {
	return s.store.Transact(ctx, func(tx pgx.Tx) error { return work(tx, schemas.New(tx)) })
}

func remember[T any](s *Services, key string, lifetime time.Duration, load func() (T, time.Time, error)) (T, error) {
	version := s.version.Load()
	now := time.Now()
	if cached, ok := s.cache.Get(key); ok {
		if value, ok := cached.(entry[T]); ok && value.version == version && now.Before(value.expires) {
			return value.value, nil
		}
	}
	value, expires, err := load()
	if err != nil {
		return value, err
	}
	limit := now.Add(lifetime)
	if expires.IsZero() || expires.After(limit) {
		expires = limit
	}
	s.cache.Add(key, entry[T]{value: value, version: version, expires: expires})
	return value, nil
}
