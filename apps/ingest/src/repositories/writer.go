package repositories

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/database"
	"github.com/opendesign-os/skillroute/apps/ingest/src/models"
	"github.com/opendesign-os/skillroute/apps/ingest/src/queries"
)

type Writer struct {
	db database.DB
}

func (w *Writer) exec(ctx context.Context, statement squirrel.Sqlizer) error {
	_, err := database.Exec(ctx, w.db, statement)
	return err
}

func (w *Writer) changed(ctx context.Context, statement squirrel.Sqlizer) (bool, error) {
	rows, err := database.Exec(ctx, w.db, statement)
	return rows > 0, err
}

func (w *Writer) Lock(ctx context.Context, key string) error {
	return w.exec(ctx, database.Statement.Select().Column(squirrel.Expr("pg_advisory_xact_lock(hashtextextended(?::text, 0))", key)))
}

func (w *Writer) LockSkill(ctx context.Context, uri string) (models.Skill, error) {
	locked := database.Statement.Select("*").From("skills").Where(squirrel.Eq{"uri": uri}).Suffix("FOR UPDATE")
	return database.First(ctx, w.db, locked, pgx.RowToStructByName[models.Skill])
}

func (w *Writer) ShareVersion(ctx context.Context, uri, id string) (models.Version, error) {
	shared := database.Statement.Select("*").From("versions").Where(squirrel.Eq{"skill_uri": uri, "id": id}).Suffix("FOR SHARE")
	return database.First(ctx, w.db, shared, pgx.RowToStructByName[models.Version])
}

func (w *Writer) LockOrphan(ctx context.Context, owner, digest string, before time.Time) (bool, error) {
	locked := database.Statement.Select("b.digest").From("blobs b").
		Where(squirrel.Eq{"b.owner": owner, "b.digest": digest}).Where(queries.Orphan(before)).Suffix("FOR UPDATE OF b")
	digests, err := database.Collect(ctx, w.db, locked, pgx.RowTo[string])
	return len(digests) > 0, err
}

func (w *Writer) InsertSkill(ctx context.Context, uri string) error {
	return w.exec(ctx, database.Statement.Insert("skills").Columns("uri").Values(uri).Suffix("ON CONFLICT (uri) DO NOTHING"))
}

func (w *Writer) UpdateSkill(ctx context.Context, uri string, changes map[string]any) error {
	return w.exec(ctx, database.Statement.Update("skills").SetMap(changes).Where(squirrel.Eq{"uri": uri}))
}

func (w *Writer) SetOverride(ctx context.Context, uri, field string, value json.RawMessage) error {
	return w.UpdateSkill(ctx, uri, map[string]any{"overrides": squirrel.Expr("overrides || jsonb_build_object(?::text, ?::jsonb)", field, value)})
}

func (w *Writer) ClearOverride(ctx context.Context, uri, field string) (bool, error) {
	return w.changed(ctx, database.Statement.Update("skills").
		Set("overrides", squirrel.Expr("overrides - ?::text", field)).
		Where(squirrel.Eq{"uri": uri}).
		Where("overrides -> ?::text IS NOT NULL", field))
}

func (w *Writer) InsertVersion(ctx context.Context, v models.Version) (bool, error) {
	return w.changed(ctx, database.Statement.Insert("versions").
		Columns("skill_uri", "id", "label", "source", "created_by").
		Values(v.SkillURI, v.ID, v.Label, v.Source, v.CreatedBy).
		Suffix("ON CONFLICT (skill_uri, id) DO NOTHING"))
}

func (w *Writer) SetState(ctx context.Context, uri, id, state string, from ...string) (bool, error) {
	return w.changed(ctx, database.Statement.Update("versions").Set("state", state).
		Where(squirrel.Eq{"skill_uri": uri, "id": id, "state": from}))
}

func (w *Writer) SetAnnotation(ctx context.Context, uri, id string, annotation json.RawMessage) error {
	return w.exec(ctx, database.Statement.Update("versions").Set("annotation", annotation).Where(squirrel.Eq{"skill_uri": uri, "id": id}))
}

func (w *Writer) DeleteVersion(ctx context.Context, uri, id string) error {
	return w.exec(ctx, database.Statement.Delete("versions").Where(squirrel.Eq{"skill_uri": uri, "id": id}))
}

func (w *Writer) InsertFiles(ctx context.Context, uri, version string, files []value_objects.File) error {
	_, err := w.db.CopyFrom(ctx, pgx.Identifier{"files"}, []string{"skill_uri", "version_id", "path", "digest", "size"},
		pgx.CopyFromSlice(len(files), func(i int) ([]any, error) {
			return []any{uri, version, files[i].Path, files[i].Digest, files[i].Size}, nil
		}))
	return err
}

func (w *Writer) TouchBlobs(ctx context.Context, owner string, digests []string) error {
	if len(digests) == 0 {
		return nil
	}
	touch := database.Statement.Insert("blobs").Columns("owner", "digest").Suffix("ON CONFLICT (owner, digest) DO UPDATE SET used_at = now()")
	for _, digest := range digests {
		touch = touch.Values(owner, digest)
	}
	return w.exec(ctx, touch)
}

func (w *Writer) DeleteBlob(ctx context.Context, owner, digest string) error {
	return w.exec(ctx, database.Statement.Delete("blobs").Where(squirrel.Eq{"owner": owner, "digest": digest}))
}

func (w *Writer) SetChannel(ctx context.Context, uri, name, version string) error {
	return w.exec(ctx, database.Statement.Insert("channels").Columns("skill_uri", "name", "version_id").Values(uri, name, version).
		Suffix("ON CONFLICT (skill_uri, name) DO UPDATE SET version_id = excluded.version_id"))
}

func (w *Writer) DeleteChannel(ctx context.Context, uri, name string) (bool, error) {
	return w.changed(ctx, database.Statement.Delete("channels").Where(squirrel.Eq{"skill_uri": uri, "name": name}))
}

func (w *Writer) InsertSource(ctx context.Context, s models.Source) (models.Source, error) {
	inserted := database.Statement.Insert("sources").Columns("kind", "location", "namespace", "channel").
		Values(s.Kind, s.Location, s.Namespace, s.Channel).Suffix("RETURNING *")
	return database.First(ctx, w.db, inserted, pgx.RowToStructByName[models.Source])
}

func (w *Writer) DeleteSource(ctx context.Context, id int64) error {
	return w.exec(ctx, database.Statement.Delete("sources").Where(squirrel.Eq{"id": id}))
}

func (w *Writer) FinishSync(ctx context.Context, id int64, revision, failure string) error {
	return w.exec(ctx, database.Statement.Update("sources").
		SetMap(map[string]any{"revision": zeronull.Text(revision), "error": zeronull.Text(failure), "synced_at": squirrel.Expr("now()")}).
		Where(squirrel.Eq{"id": id}))
}

func (w *Writer) SetGrant(ctx context.Context, g models.Grant) error {
	return w.exec(ctx, database.Statement.Insert("grants").Columns("prefix", "principal", "role").Values(g.Prefix, g.Principal, g.Role).
		Suffix("ON CONFLICT (prefix, principal) DO UPDATE SET role = excluded.role"))
}

func (w *Writer) DeleteGrant(ctx context.Context, prefix, principal string) (bool, error) {
	return w.changed(ctx, database.Statement.Delete("grants").Where(squirrel.Eq{"prefix": prefix, "principal": principal}))
}

func (w *Writer) SetPolicy(ctx context.Context, p models.Policy) error {
	return w.exec(ctx, database.Statement.Insert("policies").Columns("prefix", "review").Values(p.Prefix, p.Review).
		Suffix("ON CONFLICT (prefix) DO UPDATE SET review = excluded.review"))
}

func (w *Writer) InsertReview(ctx context.Context, r models.Review) error {
	return w.exec(ctx, database.Statement.Insert("reviews").Columns("skill_uri", "version_id", "kind", "verdict", "detail", "actor").
		Values(r.SkillURI, r.VersionID, r.Kind, r.Verdict, r.Detail, r.Actor))
}

func (w *Writer) InsertEvent(ctx context.Context, e models.Event) error {
	return w.exec(ctx, database.Statement.Insert("events").Columns("actor", "action", "skill_uri", "version_id", "detail").
		Values(e.Actor, e.Action, e.SkillURI, e.VersionID, e.Detail))
}

func (w *Writer) SaveEntry(ctx context.Context, e models.Entry) error {
	columns := []string{"skill_uri", "version_id", "description", "headings", "triggers", "summary", "body", "domain", "tags", "requires", "questions", "os", "commands"}
	updates := make([]string, 0, len(columns)-1)
	for _, column := range columns[1:] {
		updates = append(updates, column+" = excluded."+column)
	}
	return w.exec(ctx, database.Statement.Insert("entries").Columns(columns...).
		Values(e.SkillURI, e.VersionID, e.Description, e.Headings, e.Triggers, e.Summary, e.Body, e.Domain, e.Tags, e.Requires, e.Questions, e.OS, e.Commands).
		Suffix("ON CONFLICT (skill_uri) DO UPDATE SET "+strings.Join(updates, ", ")))
}

func (w *Writer) DeleteEntry(ctx context.Context, uri string) error {
	return w.exec(ctx, database.Statement.Delete("entries").Where(squirrel.Eq{"skill_uri": uri}))
}
