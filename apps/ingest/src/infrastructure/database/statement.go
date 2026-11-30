package database

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var Statement = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

type DB interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error)
	CopyFrom(ctx context.Context, table pgx.Identifier, columns []string, source pgx.CopyFromSource) (int64, error)
}

func Collect[T any](ctx context.Context, db DB, statement squirrel.Sqlizer, scan pgx.RowToFunc[T]) ([]T, error) {
	rows, err := query(ctx, db, statement)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scan)
}

func First[T any](ctx context.Context, db DB, statement squirrel.Sqlizer, scan pgx.RowToFunc[T]) (T, error) {
	rows, err := query(ctx, db, statement)
	if err != nil {
		var zero T
		return zero, err
	}
	return pgx.CollectOneRow(rows, scan)
}

func Exec(ctx context.Context, db DB, statement squirrel.Sqlizer) (int64, error) {
	text, args, err := statement.ToSql()
	if err != nil {
		return 0, err
	}
	tag, err := db.Exec(ctx, text, args...)
	return tag.RowsAffected(), err
}

func query(ctx context.Context, db DB, statement squirrel.Sqlizer) (pgx.Rows, error) {
	text, args, err := statement.ToSql()
	if err != nil {
		return nil, err
	}
	return db.Query(ctx, text, args...)
}
