package postgres

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/database"
	locker "github.com/pressly/goose/v3/lock"
)

var ErrPending = errors.New("database schema is not up to date: run the migrate command first")

func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database URL: %w", err)
	}
	config.MaxConns = max(config.MaxConns, 16)
	config.ConnConfig.Tracer = otelpgx.NewTracer()
	return pgxpool.NewWithConfig(ctx, config)
}

func Migrate(ctx context.Context, pool *pgxpool.Pool, migrations fs.FS, table string) error {
	sessions, err := locker.NewPostgresSessionLocker()
	if err != nil {
		return err
	}
	connection := stdlib.OpenDBFromPool(pool)
	defer func() { _ = connection.Close() }()
	provider, err := goose.NewProvider(goose.DialectPostgres, connection, migrations, goose.WithSessionLocker(sessions), goose.WithTableName(table))
	if err != nil {
		return err
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}
	return nil
}

func Check(ctx context.Context, pool *pgxpool.Pool, migrations fs.FS, table string) error {
	connection := stdlib.OpenDBFromPool(pool)
	defer func() { _ = connection.Close() }()
	provider, err := goose.NewProvider(goose.DialectPostgres, connection, migrations, goose.WithTableName(table))
	if err != nil {
		return err
	}
	store, err := database.NewStore(database.DialectPostgres, table)
	if err != nil {
		return err
	}
	exists, err := store.(database.StoreExtender).TableExists(ctx, connection)
	if err != nil {
		return fmt.Errorf("check database schema: %w", err)
	}
	if !exists {
		return ErrPending
	}
	rows, err := store.ListMigrations(ctx, connection)
	if err != nil {
		return fmt.Errorf("check database schema: %w", err)
	}
	applied := make(map[int64]bool, len(rows))
	for _, row := range rows {
		if row.IsApplied {
			applied[row.Version] = true
		}
	}
	for _, source := range provider.ListSources() {
		if !applied[source.Version] {
			return ErrPending
		}
	}
	return nil
}

func Missing(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

func Duplicate(err error) bool {
	var failure *pgconn.PgError
	return errors.As(err, &failure) && failure.Code == pgerrcode.UniqueViolation
}
