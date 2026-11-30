package queries

import (
	"context"
	"errors"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"

	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/database"
	"github.com/opendesign-os/skillroute/apps/ingest/src/models"
)

func versions() squirrel.SelectBuilder {
	return database.Statement.Select("*").From("versions")
}

func (q *Queries) Version(ctx context.Context, uri, id string) (models.Version, error) {
	return database.First(ctx, q.db, versions().Where(squirrel.Eq{"skill_uri": uri, "id": id}), pgx.RowToStructByName[models.Version])
}

func (q *Queries) Versions(ctx context.Context, uri string) ([]models.Version, error) {
	listing := versions().Where(squirrel.Eq{"skill_uri": uri}).OrderBy("created_at DESC", "id")
	return database.Collect(ctx, q.db, listing, pgx.RowToStructByName[models.Version])
}

func (q *Queries) Labeled(ctx context.Context, uri, label string) ([]string, error) {
	labeled := database.Statement.Select("id").From("versions").Where(squirrel.Eq{"skill_uri": uri, "label": label})
	return database.Collect(ctx, q.db, labeled, pgx.RowTo[string])
}

func (q *Queries) Files(ctx context.Context, uri, version string) ([]models.File, error) {
	files := database.Statement.Select("path", "digest", "size").From("files").
		Where(squirrel.Eq{"skill_uri": uri, "version_id": version}).OrderBy("path")
	return database.Collect(ctx, q.db, files, pgx.RowToStructByName[models.File])
}

func (q *Queries) KnownBlobs(ctx context.Context, owner string, digests []string) ([]string, error) {
	known := database.Statement.Select("digest").From("blobs").Where(squirrel.Eq{"owner": owner, "digest": digests})
	return database.Collect(ctx, q.db, known, pgx.RowTo[string])
}

func Orphan(before time.Time) squirrel.Sqlizer {
	return squirrel.And{
		squirrel.Lt{"b.used_at": before},
		squirrel.Expr("NOT EXISTS (SELECT 1 FROM files f JOIN skills s ON s.uri = f.skill_uri WHERE s.owner = b.owner AND f.digest = b.digest)"),
	}
}

func (q *Queries) Orphans(ctx context.Context, before time.Time) ([]models.Blob, error) {
	orphans := database.Statement.Select("b.owner", "b.digest").From("blobs b").Where(Orphan(before)).OrderBy("b.owner", "b.digest").Limit(100)
	return database.Collect(ctx, q.db, orphans, pgx.RowToStructByName[models.Blob])
}

func (q *Queries) Channels(ctx context.Context, uri string) ([]models.Channel, error) {
	channels := database.Statement.Select("name", "version_id").From("channels").Where(squirrel.Eq{"skill_uri": uri}).OrderBy("name")
	return database.Collect(ctx, q.db, channels, pgx.RowToStructByName[models.Channel])
}

func (q *Queries) Channel(ctx context.Context, uri, name string) (string, error) {
	channel := database.Statement.Select("version_id").From("channels").Where(squirrel.Eq{"skill_uri": uri, "name": name})
	version, err := database.First(ctx, q.db, channel, pgx.RowTo[string])
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return version, err
}

func (q *Queries) Reviews(ctx context.Context, uri, version string) ([]models.Review, error) {
	var scope any
	if version != "" {
		scope = version
	}
	reviews := database.Statement.Select("*").From("reviews").Where(squirrel.Eq{"skill_uri": uri, "version_id": scope}).OrderBy("id")
	return database.Collect(ctx, q.db, reviews, pgx.RowToStructByName[models.Review])
}

func (q *Queries) PlatformApproved(ctx context.Context, uri, version string) (bool, error) {
	approved := database.Statement.Select("count(*) > 0").From("reviews").
		Where(squirrel.Eq{"skill_uri": uri, "version_id": version, "kind": "platform", "verdict": "approved"})
	return database.First(ctx, q.db, approved, pgx.RowTo[bool])
}
