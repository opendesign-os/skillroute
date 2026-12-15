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
	db Database
}

func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	return postgres.Open(ctx, url, migrations.Files, "router_migrations")
}

func New(db Database) *Store {
	return &Store{Queries: schemas.New(db), db: db}
}

func (s *Store) Record(ctx context.Context, trace schemas.InsertTraceParams, candidates []schemas.InsertCandidatesParams) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.WithTx(tx)
		if err := q.InsertTrace(ctx, trace); err != nil {
			return err
		}
		_, err := q.InsertCandidates(ctx, candidates)
		return err
	})
}

func (s *Store) Tx(ctx context.Context, fn func(q *schemas.Queries) error) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		return fn(s.WithTx(tx))
	})
}
