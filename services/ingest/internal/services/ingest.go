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

	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type Ingest struct {
	*base
	release *Release
	archive domain.Source
}

type Delivery struct {
	Actor     string
	Namespace string
	Channel   string
	Source    int64
	Snapshot  domain.Snapshot
}

type Submission struct {
	Actor     string
	Namespace string
	Bundle    domain.Bundle
	Origin    domain.Origin
}

func (s *Ingest) Upload(ctx context.Context, caller access.Caller, in models.UploadInput) (models.Results, error) {
	namespace := cmp.Or(in.Namespace, caller.User)
	if err := skill.CheckNamespace(namespace); err != nil {
		return models.Results{}, Invalid(err)
	}
	if err := skill.CheckChannel(in.Channel); err != nil {
		return models.Results{}, Invalid(err)
	}
	if err := s.require(ctx, caller, namespace, access.Write); err != nil {
		return models.Results{}, err
	}
	snapshot, err := s.archive.Read(ctx, domain.Request{Body: in.RawBody})
	if err != nil {
		return models.Results{}, Invalid(err)
	}
	results := s.Receive(ctx, Delivery{Actor: caller.User, Namespace: namespace, Channel: in.Channel, Snapshot: snapshot})
	if len(results) == 0 {
		return models.Results{}, unprocessable("zip 里没有 SKILL.md：技能放在根目录，或者每个技能一个顶层目录")
	}
	return models.Results{Results: results}, nil
}

func (s *Ingest) Receive(ctx context.Context, d Delivery) []models.Result {
	rooted := domain.Rooted(d.Snapshot.Entries)
	results := []models.Result{}
	for _, b := range domain.Discover(d.Snapshot.Entries, d.Snapshot.Root) {
		origin := d.Snapshot.Origin
		origin.Source, origin.Channel = d.Source, d.Channel
		if !rooted {
			origin.Path = path.Join(origin.Path, b.Dir)
		}
		results = append(results, s.Submit(ctx, Submission{Actor: d.Actor, Namespace: d.Namespace, Bundle: b, Origin: origin}))
	}
	return results
}

func (s *Ingest) Submit(ctx context.Context, sub Submission) models.Result {
	c, err := domain.Inspect(sub.Bundle)
	if err != nil {
		out := models.Result{URI: skill.Join(sub.Namespace, cmp.Or(sub.Bundle.Dir, "?")), Error: err.Error(), Findings: []domain.Finding{}}
		var invalid *domain.Invalid
		if errors.As(err, &invalid) {
			out.Findings = invalid.Findings
		}
		return out
	}
	uri := skill.Join(sub.Namespace, c.Document.Name)
	out := models.Result{URI: uri, Version: c.Version, Label: c.Document.Label, Findings: append([]domain.Finding{}, c.Warnings...)}
	v, created, err := s.write(ctx, uri, c, sub)
	if err != nil {
		out.Error = err.Error()
		return out
	}
	out.State, out.Created = v.State, created
	return out
}

func (s *Ingest) write(ctx context.Context, uri string, c domain.Content, sub Submission) (schemas.Version, bool, error) {
	existing, err := s.store.Version(ctx, uri, c.Version)
	switch {
	case err == nil && existing.State == skill.Draft:
		return existing, false, s.store.Tx(ctx, func(tx *repositories.Tx) error {
			return tx.Enqueue(ctx, domain.Annotate{URI: uri, Version: existing.ID})
		})
	case err == nil:
		return existing, false, s.follow(ctx, sub.Actor, existing, sub.Origin)
	case !postgres.Missing(err):
		return schemas.Version{}, false, err
	}
	if label := c.Document.Label; label != "" {
		ids, err := s.store.Labeled(ctx, uri, label)
		if err != nil {
			return schemas.Version{}, false, err
		}
		if len(ids) > 0 {
			return schemas.Version{}, false, conflict("metadata.version %q 已被版本 %s 使用，同一技能内不能重复", label, ids[0])
		}
	}
	if err := s.claim(ctx, s.store.Queries, uri, sub.Origin); err != nil {
		return schemas.Version{}, false, err
	}
	owner := skill.Owner(uri)
	blobs := map[string][]byte{}
	for _, f := range c.Files {
		blobs[f.Digest] = c.Data[f.Path]
	}
	digests := slices.Sorted(maps.Keys(blobs))
	tracked := slices.Clone(digests)
	if !slices.Contains(tracked, c.Version) {
		tracked = append(tracked, c.Version)
	}
	known, err := s.store.KnownBlobs(ctx, owner, tracked)
	if err != nil {
		return schemas.Version{}, false, err
	}
	fresh := slices.DeleteFunc(slices.Clone(tracked), func(d string) bool { return slices.Contains(known, d) })
	if err := s.store.TouchBlobs(ctx, owner, fresh); err != nil {
		return schemas.Version{}, false, err
	}
	for _, digest := range fresh {
		data, ok := blobs[digest]
		if !ok {
			continue
		}
		if err := s.storage.Put(ctx, content.Blob(owner, digest), data); err != nil {
			return schemas.Version{}, false, unavailable("写入内容层失败：%v", err)
		}
	}
	if err := s.storage.Put(ctx, content.Manifest(owner, c.Version), c.Manifest); err != nil {
		return schemas.Version{}, false, unavailable("写入内容层失败：%v", err)
	}
	source, _ := json.Marshal(sub.Origin)
	created := false
	err = s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := s.create(ctx, tx, uri); err != nil {
			return err
		}
		if _, err := tx.LockSkill(ctx, uri); err != nil {
			return err
		}
		if err := tx.TouchBlobs(ctx, owner, tracked); err != nil {
			return err
		}
		for _, digest := range digests {
			if err := s.storage.Ensure(ctx, content.Blob(owner, digest), blobs[digest]); err != nil {
				return unavailable("写入内容层失败：%v", err)
			}
		}
		if err := s.storage.Ensure(ctx, content.Manifest(owner, c.Version), c.Manifest); err != nil {
			return unavailable("写入内容层失败：%v", err)
		}
		added, err := tx.InsertVersion(ctx, schemas.InsertVersionParams{SkillURI: uri, ID: c.Version, Label: zeronull.Text(c.Document.Label), Source: source, CreatedBy: sub.Actor})
		if err != nil || added == 0 {
			return err
		}
		files := make([]schemas.InsertFilesParams, len(c.Files))
		for i, f := range c.Files {
			files[i] = schemas.InsertFilesParams{SkillURI: uri, VersionID: c.Version, Path: f.Path, Digest: f.Digest, Size: f.Size}
		}
		if _, err := tx.InsertFiles(ctx, files); err != nil {
			return err
		}
		if err := tx.Emit(ctx, domain.Event{Actor: sub.Actor, Action: "ingest", URI: uri, Version: c.Version, Detail: sub.Origin}); err != nil {
			return err
		}
		created = true
		return tx.Enqueue(ctx, domain.Annotate{URI: uri, Version: c.Version})
	})
	if postgres.Duplicate(err) {
		return schemas.Version{}, false, conflict("metadata.version %q 已被其他版本使用，同一技能内不能重复", c.Document.Label)
	}
	if err != nil {
		return schemas.Version{}, false, err
	}
	v, err := s.store.Version(ctx, uri, c.Version)
	return v, created, err
}

func (s *Ingest) create(ctx context.Context, tx *repositories.Tx, uri string) error {
	if _, err := tx.Skill(ctx, uri); !postgres.Missing(err) {
		return err
	}
	if err := tx.Lock(ctx, "skills:"+skill.Owner(uri)); err != nil {
		return err
	}
	nested, err := tx.Nested(ctx, uri)
	if err != nil {
		return err
	}
	if nested != "" {
		return conflict("技能 %s 和已有的技能 %s 一个是另一个的前缀，读取文件时无法区分", uri, nested)
	}
	return tx.InsertSkill(ctx, uri)
}

func (s *Ingest) claim(ctx context.Context, q *schemas.Queries, uri string, o domain.Origin) error {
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
	if _, err := q.Source(ctx, writer.Source); postgres.Missing(err) {
		return nil
	} else if err != nil {
		return err
	}
	return conflict("技能 %s 的 %s 通道由来源 %d（%s）写入，一个通道只能有一个来源", uri, o.Channel, writer.Source, writer.Kind)
}

func (s *Ingest) follow(ctx context.Context, actor string, v schemas.Version, o domain.Origin) error {
	if v.State != skill.Published {
		return nil
	}
	err := s.change(ctx, v.SkillURI, func(tx *repositories.Tx, owner schemas.Skill) error {
		current, err := tx.Channel(ctx, v.SkillURI, o.Channel)
		if err != nil || current == v.ID {
			return err
		}
		if err := s.claim(ctx, tx.Queries, v.SkillURI, o); err != nil {
			return err
		}
		return s.release.Move(ctx, tx, actor, owner, schemas.Channel{Name: o.Channel, VersionID: v.ID})
	})
	if errors.Is(err, ErrUnreviewed) {
		return nil
	}
	return err
}

func (s *Ingest) Collect(ctx context.Context, before time.Time) (int, error) {
	deleted := 0
	for {
		err := s.store.Tx(ctx, func(tx *repositories.Tx) error {
			orphan, err := tx.Orphan(ctx, before)
			if err != nil {
				return err
			}
			if err := s.storage.Delete(ctx, content.Blob(orphan.Owner, orphan.Digest)); err != nil {
				return err
			}
			if err := s.storage.Delete(ctx, content.Manifest(orphan.Owner, orphan.Digest)); err != nil {
				return err
			}
			return tx.DeleteBlob(ctx, orphan.Owner, orphan.Digest)
		})
		if postgres.Missing(err) {
			return deleted, nil
		}
		if err != nil {
			return deleted, err
		}
		deleted++
	}
}
