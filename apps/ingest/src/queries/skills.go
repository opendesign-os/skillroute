package queries

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/database"
	"github.com/opendesign-os/skillroute/apps/ingest/src/models"
)

type Filter struct {
	After     string
	Caller    string
	Orgs      []string
	Prefixes  []string
	Namespace string
	Text      string
	Domain    string
	Tag       string
	Limit     uint64
}

type Deciders struct {
	Reviewer bool
	Caller   string
	Prefixes []string
}

func skills() squirrel.SelectBuilder {
	return database.Statement.Select("*").From("skills")
}

func (q *Queries) Skill(ctx context.Context, uri string) (models.Skill, error) {
	return database.First(ctx, q.db, skills().Where(squirrel.Eq{"uri": uri}), pgx.RowToStructByName[models.Skill])
}

func (q *Queries) SkillsNamed(ctx context.Context, name string) ([]models.Skill, error) {
	named := skills().Where("right(uri, char_length(?::text) + 1) = '/' || ?::text", name, name).OrderBy("uri")
	return database.Collect(ctx, q.db, named, pgx.RowToStructByName[models.Skill])
}

func (q *Queries) SkillURIs(ctx context.Context) ([]string, error) {
	return database.Collect(ctx, q.db, database.Statement.Select("uri").From("skills").OrderBy("uri"), pgx.RowTo[string])
}

func (q *Queries) Requested(ctx context.Context) ([]models.Skill, error) {
	return database.Collect(ctx, q.db, skills().Where(squirrel.NotEq{"requested": nil}).OrderBy("uri"), pgx.RowToStructByName[models.Skill])
}

func (q *Queries) ListSkills(ctx context.Context, f Filter) ([]models.Listing, error) {
	listing := database.Statement.
		Select("s.*", "coalesce(c.version_id, '') AS stable", "coalesce(e.description, '') AS description",
			"coalesce(e.domain, '') AS domain", "coalesce(e.tags, '{}') AS tags").
		From("skills s").
		LeftJoin("channels c ON c.skill_uri = s.uri AND c.name = 'stable'").
		LeftJoin("entries e ON e.skill_uri = s.uri").
		Where(squirrel.Gt{"s.uri": f.After}).
		Where(squirrel.Or{
			squirrel.Eq{"s.visibility": "public"},
			squirrel.Eq{"s.owner": f.Caller},
			squirrel.And{squirrel.Eq{"s.visibility": "internal"}, squirrel.Eq{"s.owner": f.Orgs}},
			covered("s.uri", f.Prefixes),
		}).
		OrderBy("s.uri").
		Limit(f.Limit)
	if f.Namespace != "" {
		listing = listing.Where("starts_with(s.uri, ?::text)", value_objects.Join(f.Namespace, ""))
	}
	if f.Text != "" {
		listing = listing.Where("strpos(lower(s.uri || ' ' || coalesce(e.description, '')), lower(?::text)) > 0", f.Text)
	}
	if f.Domain != "" {
		listing = listing.Where(squirrel.Eq{"e.domain": f.Domain})
	}
	if f.Tag != "" {
		listing = listing.Where("?::text = ANY(e.tags)", f.Tag)
	}
	return database.Collect(ctx, q.db, listing, pgx.RowToStructByName[models.Listing])
}

func (q *Queries) Pending(ctx context.Context, d Deciders) ([]models.Pending, error) {
	allowed := squirrel.Or{squirrel.And{
		squirrel.NotEq{"s.visibility": "public"},
		squirrel.Or{squirrel.Eq{"s.owner": d.Caller}, covered("s.uri", d.Prefixes)},
	}}
	if d.Reviewer {
		allowed = append(allowed, squirrel.Eq{"s.visibility": "public"})
	}
	pending := database.Statement.
		Select("v.skill_uri", "v.id", "s.visibility", "v.created_at").
		From("versions v").
		Join("skills s ON s.uri = v.skill_uri").
		Where(squirrel.Eq{"v.state": "review"}).
		Where(allowed).
		OrderBy("v.created_at", "v.skill_uri").
		Limit(500)
	return database.Collect(ctx, q.db, pending, pgx.RowToStructByName[models.Pending])
}
