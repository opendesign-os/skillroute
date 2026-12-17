package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/services/router/internal/schemas"
	"github.com/opendesign-os/skillroute/services/router/migrations"
)

type Database interface {
	schemas.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Store struct {
	*schemas.Queries
	database Database
}

const versions = "router_migrations"

func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := postgres.Open(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := postgres.Check(ctx, pool, migrations.Files, versions); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func Migrate(ctx context.Context, url string) error {
	pool, err := postgres.Open(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()
	return postgres.Migrate(ctx, pool, migrations.Files, versions)
}

func New(database Database) *Store {
	return &Store{Queries: schemas.New(database), database: database}
}

func (s *Store) Record(ctx context.Context, trace schemas.InsertTraceParams, candidates []schemas.InsertCandidatesParams) error {
	return pgx.BeginFunc(ctx, s.database, func(tx pgx.Tx) error {
		queries := s.WithTx(tx)
		if err := queries.InsertTrace(ctx, trace); err != nil {
			return err
		}
		_, err := queries.InsertCandidates(ctx, candidates)
		return err
	})
}

func (s *Store) Tx(ctx context.Context, run func(pgx.Tx, *schemas.Queries) error) error {
	return pgx.BeginFunc(ctx, s.database, func(tx pgx.Tx) error {
		return run(tx, s.WithTx(tx))
	})
}
