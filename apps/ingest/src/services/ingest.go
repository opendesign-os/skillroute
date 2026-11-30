package services

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"path"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/events"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/interfaces"
	domain "github.com/opendesign-os/skillroute/apps/ingest/src/domain/services"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/database"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/messaging"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/storage"
	"github.com/opendesign-os/skillroute/apps/ingest/src/models"
	"github.com/opendesign-os/skillroute/apps/ingest/src/queries"
	"github.com/opendesign-os/skillroute/apps/ingest/src/repositories"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
)

type Ingest struct {
	*base
	release *Release
	archive interfaces.Source
}

type Delivery struct {
	Actor     string
	Namespace string
	Channel   string
	Source    int64
	Snapshot  value_objects.Snapshot
}

type Submission struct {
	Actor     string
	Namespace string
	Bundle    value_objects.Bundle
	Origin    value_objects.Origin
}

func (s *Ingest) Upload(ctx context.Context, caller entities.Caller, upload schemas.Upload, archive []byte) (schemas.Outcomes, error) {
	namespace := cmp.Or(upload.Namespace, caller.User)
	if err := value_objects.CheckNamespace(namespace); err != nil {
		return schemas.Outcomes{}, Invalid(err)
	}
	if err := value_objects.CheckChannel(upload.Channel); err != nil {
		return schemas.Outcomes{}, Invalid(err)
	}
	if err := s.require(ctx, caller, namespace, value_objects.Write); err != nil {
		return schemas.Outcomes{}, err
	}
	snapshot, err := s.archive.Read(ctx, value_objects.Request{Body: archive})
	if err != nil {
		return schemas.Outcomes{}, Invalid(err)
	}
	outcomes := s.Receive(ctx, Delivery{Actor: caller.User, Namespace: namespace, Channel: upload.Channel, Snapshot: snapshot})
	if len(outcomes) == 0 {
		return schemas.Outcomes{}, unprocessable("zip 里没有 SKILL.md：技能放在根目录，或者每个技能一个顶层目录")
	}
	return schemas.Outcomes{Outcomes: outcomes}, nil
}

func (s *Ingest) Receive(ctx context.Context, d Delivery) []schemas.Outcome {
	rooted := domain.Rooted(d.Snapshot.Entries)
	outcomes := []schemas.Outcome{}
	for _, b := range domain.Discover(d.Snapshot.Entries, d.Snapshot.Root) {
		origin := d.Snapshot.Origin
		origin.Source, origin.Channel = d.Source, d.Channel
		if !rooted {
			origin.Path = path.Join(origin.Path, b.Dir)
		}
		outcomes = append(outcomes, s.Submit(ctx, Submission{Actor: d.Actor, Namespace: d.Namespace, Bundle: b, Origin: origin}))
	}
	return outcomes
}

func (s *Ingest) Submit(ctx context.Context, sub Submission) schemas.Outcome {
	c, err := domain.Inspect(sub.Bundle)
	if err != nil {
		out := schemas.Outcome{URI: value_objects.Join(sub.Namespace, cmp.Or(sub.Bundle.Dir, "?")), Error: err.Error(), Findings: []value_objects.Finding{}}
		var invalid *value_objects.Invalid
		if errors.As(err, &invalid) {
			out.Findings = invalid.Findings
		}
		return out
	}
	uri := value_objects.Join(sub.Namespace, c.Document.Name)
	out := schemas.Outcome{URI: uri, Version: c.Version, Findings: append([]value_objects.Finding{}, c.Warnings...)}
	v, created, err := s.write(ctx, uri, c, sub)
	if err != nil {
		out.Error = err.Error()
		return out
	}
	out.State, out.Created = v.State, created
	return out
}

func (s *Ingest) write(ctx context.Context, uri string, c value_objects.Content, sub Submission) (models.Version, bool, error) {
	existing, err := s.store.Version(ctx, uri, c.Version)
	if err == nil {
		return existing, false, s.follow(ctx, sub.Actor, existing, sub.Origin)
	}
	if !database.Missing(err) {
		return models.Version{}, false, err
	}
	if label := c.Document.Label; label != "" {
		ids, err := s.store.Labeled(ctx, uri, label)
		if err != nil {
			return models.Version{}, false, err
		}
		if len(ids) > 0 {
			return models.Version{}, false, conflict("metadata.version %q 已被版本 %s 使用，同一技能内不能重复", label, ids[0])
		}
	}
	if err := s.claim(ctx, s.store.Queries, uri, sub.Origin); err != nil {
		return models.Version{}, false, err
	}
	owner := value_objects.Owner(uri)
	blobs := map[string][]byte{}
	for _, f := range c.Files {
		blobs[f.Digest] = c.Data[f.Path]
	}
	digests := slices.Sorted(maps.Keys(blobs))
	known, err := s.store.KnownBlobs(ctx, owner, digests)
	if err != nil {
		return models.Version{}, false, err
	}
	fresh := slices.DeleteFunc(slices.Clone(digests), func(d string) bool { return slices.Contains(known, d) })
	if err := s.store.TouchBlobs(ctx, owner, fresh); err != nil {
		return models.Version{}, false, err
	}
	for _, digest := range fresh {
		if err := s.storage.Put(ctx, storage.Blob(owner, digest), blobs[digest]); err != nil {
			return models.Version{}, false, unavailable("写入内容层失败：%v", err)
		}
	}
	if err := s.storage.Put(ctx, storage.Manifest(owner, c.Version), c.Manifest); err != nil {
		return models.Version{}, false, unavailable("写入内容层失败：%v", err)
	}
	source, _ := json.Marshal(sub.Origin)
	created := false
	err = s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := tx.InsertSkill(ctx, uri); err != nil {
			return err
		}
		if _, err := tx.LockSkill(ctx, uri); err != nil {
			return err
		}
		if err := tx.TouchBlobs(ctx, owner, digests); err != nil {
			return err
		}
		for _, digest := range digests {
			if err := s.storage.Ensure(ctx, storage.Blob(owner, digest), blobs[digest]); err != nil {
				return unavailable("写入内容层失败：%v", err)
			}
		}
		added, err := tx.InsertVersion(ctx, models.Version{SkillURI: uri, ID: c.Version, Label: zeronull.Text(c.Document.Label), Source: source, CreatedBy: sub.Actor})
		if err != nil || !added {
			return err
		}
		if err := tx.InsertFiles(ctx, uri, c.Version, c.Files); err != nil {
			return err
		}
		if err := tx.Emit(ctx, events.Event{Actor: sub.Actor, Action: "ingest", URI: uri, Version: c.Version, Detail: sub.Origin}); err != nil {
			return err
		}
		created = true
		return tx.Enqueue(ctx, messaging.Annotate{URI: uri, Version: c.Version})
	})
	if database.Duplicate(err) {
		return models.Version{}, false, conflict("metadata.version %q 已被其他版本使用，同一技能内不能重复", c.Document.Label)
	}
	if err != nil {
		return models.Version{}, false, err
	}
	v, err := s.store.Version(ctx, uri, c.Version)
	return v, created, err
}

func (s *Ingest) claim(ctx context.Context, q *queries.Queries, uri string, o value_objects.Origin) error {
	current, err := q.Channel(ctx, uri, o.Channel)
	if err != nil || current == "" {
		return err
	}
	v, err := q.Version(ctx, uri, current)
	if err != nil {
		return err
	}
	writer := origin(v)
	if writer.Source == 0 || writer.Source == o.Source {
		return nil
	}
	if _, err := q.Source(ctx, writer.Source); database.Missing(err) {
		return nil
	} else if err != nil {
		return err
	}
	return conflict("技能 %s 的 %s 通道由来源 %d（%s）写入，一个通道只能有一个来源", uri, o.Channel, writer.Source, writer.Kind)
}

func (s *Ingest) follow(ctx context.Context, actor string, v models.Version, o value_objects.Origin) error {
	if v.State != entities.Published {
		return nil
	}
	err := s.change(ctx, v.SkillURI, func(tx *repositories.Tx, owner models.Skill) error {
		current, err := tx.Channel(ctx, v.SkillURI, o.Channel)
		if err != nil || current == v.ID {
			return err
		}
		if err := s.claim(ctx, tx.Queries, v.SkillURI, o); err != nil {
			return err
		}
		return s.release.Move(ctx, tx, actor, owner, v.ID, o.Channel)
	})
	if errors.Is(err, ErrUnreviewed) {
		return nil
	}
	return err
}

func (s *Ingest) Collect(ctx context.Context, before time.Time) (int, error) {
	deleted := 0
	for {
		orphans, err := s.store.Orphans(ctx, before)
		if err != nil || len(orphans) == 0 {
			return deleted, err
		}
		for _, orphan := range orphans {
			gone := false
			err := s.store.Tx(ctx, func(tx *repositories.Tx) error {
				locked, err := tx.LockOrphan(ctx, orphan.Owner, orphan.Digest, before)
				if err != nil || !locked {
					return err
				}
				if err := s.storage.Delete(ctx, storage.Blob(orphan.Owner, orphan.Digest)); err != nil {
					return err
				}
				gone = true
				return tx.DeleteBlob(ctx, orphan.Owner, orphan.Digest)
			})
			if err != nil {
				return deleted, err
			}
			if gone {
				deleted++
			}
		}
	}
}
