package repositories

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/migrations"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
)

const (
	Channel = "iam"
	Table   = "iam_migrations"
)

type Store struct {
	pool    *pgxpool.Pool
	queries *schemas.Queries
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, queries: schemas.New(pool)}
}

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	return postgres.Migrate(ctx, pool, migrations.Files, Table)
}

func Check(ctx context.Context, pool *pgxpool.Pool) error {
	return postgres.Check(ctx, pool, migrations.Files, Table)
}

func (s *Store) Queries() *schemas.Queries {
	return s.queries
}

func (s *Store) Transact(ctx context.Context, work func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, s.pool, work)
}

func (s *Store) Acquire(ctx context.Context) (*pgxpool.Conn, error) {
	return s.pool.Acquire(ctx)
}

func (s *Store) Tree(ctx context.Context) (*domain.Tree, error) {
	rows, err := s.queries.ListNodes(ctx)
	if err != nil {
		return nil, err
	}
	nodes := make([]domain.Node, 0, len(rows))
	for _, row := range rows {
		nodes = append(nodes, domain.Node{ID: row.ID, Type: row.Type, Slug: row.Slug, Name: row.Name, Path: row.Path, Status: row.Status})
	}
	aliases, err := s.queries.ListAliases(ctx)
	if err != nil {
		return nil, err
	}
	names := make(map[string]int64, len(aliases))
	for _, alias := range aliases {
		names[alias.Name] = alias.NodeID
	}
	return domain.NewTree(nodes, names), nil
}

func (s *Store) Listen(ctx context.Context, log *slog.Logger, changed func()) {
	for ctx.Err() == nil {
		err := s.listen(ctx, changed)
		if ctx.Err() != nil {
			return
		}
		log.Warn("directory change listener stopped, reconnecting", "error", err)
		changed()
		select {
		case <-ctx.Done():
		case <-time.After(5 * time.Second):
		}
	}
}

func (s *Store) listen(ctx context.Context, changed func()) error {
	connection, err := s.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer connection.Release()
	if _, err := connection.Exec(ctx, "LISTEN "+Channel); err != nil {
		return err
	}
	changed()
	for {
		if _, err := connection.Conn().WaitForNotification(ctx); err != nil {
			if errors.Is(err, context.Canceled) {
				_, _ = connection.Exec(context.WithoutCancel(ctx), "UNLISTEN "+Channel)
			}
			return err
		}
		changed()
	}
}
