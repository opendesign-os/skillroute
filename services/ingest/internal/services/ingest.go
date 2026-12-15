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

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
)

type Ingest struct {
	*base
	release *Release
	archive domain.Source
	grace   time.Duration
}

type delivery struct {
	Actor     string
	Namespace string
	Channel   string
	Source    int64
	Snapshot  domain.Snapshot
}

type submission struct {
	Actor     string
	Namespace string
	Bundle    domain.Bundle
	Origin    domain.Origin
}

func (s *Ingest) Upload(ctx context.Context, caller access.Caller, in models.UploadInput) (models.Results, error) {
	namespace := cmp.Or(in.Namespace, caller.User)
	if err := skill.CheckNamespace(namespace); err != nil {
		return models.Results{}, problem.Invalid("%v", err)
	}
	if err := skill.CheckChannel(in.Channel); err != nil {
		return models.Results{}, problem.Invalid("%v", err)
	}
	if err := s.require(ctx, caller, namespace, access.Write); err != nil {
		return models.Results{}, err
	}
	snapshot, err := s.archive.Read(ctx, domain.Request{Body: in.RawBody})
	if err != nil {
		return models.Results{}, problem.Invalid("%v", err)
	}
	results := s.receive(ctx, delivery{Actor: caller.User, Namespace: namespace, Channel: in.Channel, Snapshot: snapshot})
	if len(results) == 0 {
		return models.Results{}, problem.Invalid("No SKILL.md in the zip: put a skill at the root, or one skill in each top-level directory")
	}
	return models.Results{Results: results}, nil
}

func (s *Ingest) receive(ctx context.Context, delivered delivery) []models.Result {
	rooted := domain.Rooted(delivered.Snapshot.Entries)
	var results []models.Result
	for _, bundle := range domain.Discover(delivered.Snapshot.Entries, delivered.Snapshot.Root) {
		origin := delivered.Snapshot.Origin
		origin.Source, origin.Channel = delivered.Source, delivered.Channel
		if !rooted {
			origin.Path = path.Join(origin.Path, bundle.Dir)
		}
		results = append(results, s.submit(ctx, submission{Actor: delivered.Actor, Namespace: delivered.Namespace, Bundle: bundle, Origin: origin}))
	}
	return results
}

func (s *Ingest) submit(ctx context.Context, submitted submission) models.Result {
	parsed, err := domain.Inspect(submitted.Bundle)
	if err != nil {
		out := models.Result{URI: skill.Join(submitted.Namespace, cmp.Or(submitted.Bundle.Dir, "?")), Error: err.Error()}
		var invalid *domain.Invalid
		if errors.As(err, &invalid) {
			out.Findings = invalid.Findings
		}
		return out
	}
	uri := skill.Join(submitted.Namespace, parsed.Document.Name)
	out := models.Result{URI: uri, Version: parsed.Version, Label: parsed.Document.Label, Findings: parsed.Warnings}
	version, created, err := s.write(ctx, uri, parsed, submitted)
	if err != nil {
		out.Error = err.Error()
		return out
	}
	out.State, out.Created = version.State, created
	return out
}

func (s *Ingest) write(ctx context.Context, uri string, parsed domain.Content, submitted submission) (schemas.Version, bool, error) {
	existing, err := s.store.Version(ctx, schemas.VersionParams{SkillURI: uri, ID: parsed.Version})
	switch {
	case err == nil && existing.State == skill.Draft:
		return existing, false, s.store.Tx(ctx, func(tx *repositories.Tx) error {
			return tx.Enqueue(ctx, domain.Annotate{URI: uri, Version: existing.ID})
		})
	case err == nil:
		return existing, false, s.follow(ctx, submitted.Actor, existing, submitted.Origin)
	case !postgres.Missing(err):
		return schemas.Version{}, false, err
	}
	if label := parsed.Document.Label; label != "" {
		ids, err := s.store.Labeled(ctx, schemas.LabeledParams{SkillURI: uri, Label: label})
		if err != nil {
			return schemas.Version{}, false, err
		}
		if len(ids) > 0 {
			return schemas.Version{}, false, problem.Conflict("metadata.version %q is already used by version %s; it must be unique within a skill", label, ids[0])
		}
	}
	if err := s.claim(ctx, s.store.Queries, uri, submitted.Origin); err != nil {
		return schemas.Version{}, false, err
	}
	owner := skill.Owner(uri)
	blobs := map[string][]byte{}
	for _, file := range parsed.Files {
		blobs[file.Digest] = parsed.Data[file.Path]
	}
	digests := slices.Sorted(maps.Keys(blobs))
	tracked := slices.Clone(digests)
	if !slices.Contains(tracked, parsed.Version) {
		tracked = append(tracked, parsed.Version)
	}
	known, err := s.store.KnownBlobs(ctx, schemas.KnownBlobsParams{Owner: owner, Digests: tracked})
	if err != nil {
		return schemas.Version{}, false, err
	}
	fresh := slices.DeleteFunc(slices.Clone(tracked), func(digest string) bool { return slices.Contains(known, digest) })
	if err := s.store.TouchBlobs(ctx, schemas.TouchBlobsParams{Owner: owner, Digests: fresh}); err != nil {
		return schemas.Version{}, false, err
	}
	for _, digest := range fresh {
		data, ok := blobs[digest]
		if !ok {
			continue
		}
		if err := s.storage.Put(ctx, content.Blob(owner, digest), data); err != nil {
			return schemas.Version{}, false, problem.BadGateway("Failed to write to content storage: %v", err)
		}
	}
	if err := s.storage.Put(ctx, content.Manifest(owner, parsed.Version), parsed.Manifest); err != nil {
		return schemas.Version{}, false, problem.BadGateway("Failed to write to content storage: %v", err)
	}
	source, _ := json.Marshal(submitted.Origin)
	created := false
	err = s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := s.create(ctx, tx, uri); err != nil {
			return err
		}
		if _, err := tx.LockSkill(ctx, uri); err != nil {
			return err
		}
		if err := tx.TouchBlobs(ctx, schemas.TouchBlobsParams{Owner: owner, Digests: tracked}); err != nil {
			return err
		}
		for _, digest := range digests {
			if err := s.storage.Ensure(ctx, content.Blob(owner, digest), blobs[digest]); err != nil {
				return problem.BadGateway("Failed to write to content storage: %v", err)
			}
		}
		if err := s.storage.Ensure(ctx, content.Manifest(owner, parsed.Version), parsed.Manifest); err != nil {
			return problem.BadGateway("Failed to write to content storage: %v", err)
		}
		added, err := tx.InsertVersion(ctx, schemas.InsertVersionParams{SkillURI: uri, ID: parsed.Version, Label: zeronull.Text(parsed.Document.Label), Source: source, CreatedBy: submitted.Actor})
		if err != nil || added == 0 {
			return err
		}
		files := make([]schemas.InsertFilesParams, len(parsed.Files))
		for i, file := range parsed.Files {
			files[i] = schemas.InsertFilesParams{SkillURI: uri, VersionID: parsed.Version, Path: file.Path, Digest: file.Digest, Size: file.Size}
		}
		if _, err := tx.InsertFiles(ctx, files); err != nil {
			return err
		}
		if err := tx.Emit(ctx, domain.Event{Actor: submitted.Actor, Action: "ingest", URI: uri, Version: parsed.Version, Detail: submitted.Origin}); err != nil {
			return err
		}
		created = true
		return tx.Enqueue(ctx, domain.Annotate{URI: uri, Version: parsed.Version})
	})
	if postgres.Duplicate(err) {
		return schemas.Version{}, false, problem.Conflict("metadata.version %q is already used by another version; it must be unique within a skill", parsed.Document.Label)
	}
	if err != nil {
		return schemas.Version{}, false, err
	}
	version, err := s.store.Version(ctx, schemas.VersionParams{SkillURI: uri, ID: parsed.Version})
	return version, created, err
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
		return problem.Conflict("Skill %s and the existing skill %s are prefixes of each other, so their files cannot be told apart", uri, nested)
	}
	return tx.InsertSkill(ctx, uri)
}

func (s *Ingest) claim(ctx context.Context, queries *schemas.Queries, uri string, incoming domain.Origin) error {
	current, err := queries.Channel(ctx, schemas.ChannelParams{SkillURI: uri, Name: incoming.Channel})
	if err != nil || current == "" {
		return err
	}
	version, err := queries.Version(ctx, schemas.VersionParams{SkillURI: uri, ID: current})
	if err != nil {
		return err
	}
	writer := origin(version)
	if writer.Source == 0 || writer.Source == incoming.Source {
		return nil
	}
	if _, err := queries.Source(ctx, writer.Source); postgres.Missing(err) {
		return nil
	} else if err != nil {
		return err
	}
	return problem.Conflict("Skill %s: channel %s is written by source %d (%s), and a channel can have only one source", uri, incoming.Channel, writer.Source, writer.Kind)
}

func (s *Ingest) follow(ctx context.Context, actor string, version schemas.Version, incoming domain.Origin) error {
	if version.State != skill.Published {
		return nil
	}
	err := s.change(ctx, version.SkillURI, func(tx *repositories.Tx, owner schemas.Skill) error {
		current, err := tx.Channel(ctx, schemas.ChannelParams{SkillURI: version.SkillURI, Name: incoming.Channel})
		if err != nil || current == version.ID {
			return err
		}
		if err := s.claim(ctx, tx.Queries, version.SkillURI, incoming); err != nil {
			return err
		}
		return s.release.move(ctx, tx, actor, owner, schemas.Channel{Name: incoming.Channel, VersionID: version.ID})
	})
	if errors.Is(err, errUnreviewed) {
		return nil
	}
	return err
}

func (s *Ingest) Collect(ctx context.Context, _ domain.Collect) error {
	before := time.Now().Add(-s.grace)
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
			return tx.DeleteBlob(ctx, schemas.DeleteBlobParams{Owner: orphan.Owner, Digest: orphan.Digest})
		})
		if postgres.Missing(err) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}
