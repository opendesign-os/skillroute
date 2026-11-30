package queries

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"

	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/database"
	"github.com/opendesign-os/skillroute/apps/ingest/src/models"
)

func (q *Queries) Source(ctx context.Context, id int64) (models.Source, error) {
	source := database.Statement.Select("*").From("sources").Where(squirrel.Eq{"id": id})
	return database.First(ctx, q.db, source, pgx.RowToStructByName[models.Source])
}

func (q *Queries) Sources(ctx context.Context) ([]models.Source, error) {
	sources := database.Statement.Select("*").From("sources").OrderBy("namespace", "repo", "ref", "path")
	return database.Collect(ctx, q.db, sources, pgx.RowToStructByName[models.Source])
}

func (q *Queries) GrantsFor(ctx context.Context, principals []string) ([]models.Grant, error) {
	grants := database.Statement.Select("*").From("grants").Where(squirrel.Eq{"principal": principals}).OrderBy("prefix", "principal")
	return database.Collect(ctx, q.db, grants, pgx.RowToStructByName[models.Grant])
}

func (q *Queries) GrantsAround(ctx context.Context, prefix string) ([]models.Grant, error) {
	grants := database.Statement.Select("*").From("grants").
		Where(squirrel.Or{
			squirrel.Expr("starts_with(prefix || '/', ?::text)", prefix+"/"),
			squirrel.Expr("starts_with(?::text, prefix || '/')", prefix+"/"),
		}).
		OrderBy("prefix", "principal")
	return database.Collect(ctx, q.db, grants, pgx.RowToStructByName[models.Grant])
}

func (q *Queries) Policy(ctx context.Context, path string) (models.Policy, error) {
	policy := database.Statement.Select("*").From("policies").
		Where("starts_with(?::text, prefix || '/')", path+"/").
		OrderBy("char_length(prefix) DESC").
		Limit(1)
	return database.First(ctx, q.db, policy, pgx.RowToStructByName[models.Policy])
}

func (q *Queries) Events(ctx context.Context, uri string, after int64, limit uint64) ([]models.Event, error) {
	events := database.Statement.Select("*").From("events").
		Where(squirrel.Eq{"skill_uri": uri}).Where(squirrel.Gt{"id": after}).OrderBy("id").Limit(limit)
	return database.Collect(ctx, q.db, events, pgx.RowToStructByName[models.Event])
}

func (q *Queries) Entry(ctx context.Context, uri string) (models.Entry, error) {
	entry := database.Statement.Select("*").From("entries").Where(squirrel.Eq{"skill_uri": uri})
	return database.First(ctx, q.db, entry, pgx.RowToStructByName[models.Entry])
}
