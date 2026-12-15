package services

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
)

type Options struct {
	Store     *repositories.Store
	Storage   *content.Storage
	Encoder   *encoder.ClientWithResponses
	Annotator domain.Annotator
	Detector  domain.Detector
	Remotes   []domain.Remote
	Domains   []string
	Interval  time.Duration
	Grace     time.Duration
}

type Services struct {
	Catalog    *Catalog
	Metadata   *Metadata
	Namespaces *Namespaces
	Release    *Release
	Review     *Review
	Ingest     *Ingest
	Sources    *Sources
	Derive     *Derive
}

type base struct {
	store   *repositories.Store
	storage *content.Storage
}

func New(options Options) *Services {
	shared := &base{store: options.Store, storage: options.Storage}
	services := &Services{
		Catalog:    &Catalog{base: shared},
		Metadata:   &Metadata{base: shared, annotator: options.Annotator, domains: options.Domains},
		Namespaces: &Namespaces{base: shared},
		Release:    &Release{base: shared},
		Derive:     &Derive{base: shared, encoder: options.Encoder},
	}
	services.Review = &Review{base: shared, metadata: services.Metadata, namespaces: services.Namespaces, release: services.Release, encoder: options.Encoder, detector: options.Detector}
	services.Ingest = &Ingest{base: shared, release: services.Release, archive: domain.Archive{}, grace: options.Grace}
	remotes := map[string]domain.Remote{}
	for _, remote := range options.Remotes {
		remotes[remote.Kind()] = remote
	}
	services.Sources = &Sources{base: shared, ingest: services.Ingest, remotes: remotes, interval: options.Interval}
	return services
}

func (b *base) role(ctx context.Context, caller access.Caller, path string) (access.Role, error) {
	grants, err := b.store.GrantsFor(ctx, caller.Principals())
	if err != nil {
		return access.None, err
	}
	return caller.RoleOf(skill.Path(path), grants), nil
}

func (b *base) require(ctx context.Context, caller access.Caller, path string, need access.Role) error {
	role, err := b.role(ctx, caller, path)
	if err != nil {
		return err
	}
	if role < need {
		return problem.Forbidden("Requires %s permission on %s", need, skill.Path(path))
	}
	return nil
}

func (b *base) prefixes(ctx context.Context, caller access.Caller, need access.Role) ([]string, error) {
	grants, err := b.store.GrantsFor(ctx, caller.Principals())
	if err != nil {
		return nil, err
	}
	return caller.Prefixes(grants, need), nil
}

func (b *base) visible(ctx context.Context, caller access.Caller, uri string) (schemas.Skill, access.Role, error) {
	found, err := b.store.Skill(ctx, uri)
	if postgres.Missing(err) {
		return found, access.None, problem.NotFound("Skill %s not found", uri)
	}
	if err != nil {
		return found, access.None, err
	}
	role, err := b.role(ctx, caller, uri)
	if err != nil {
		return found, role, err
	}
	if !caller.Sees(found.Owner, found.Visibility, role) && !caller.Inspects(found.Visibility, string(found.Requested)) {
		return found, role, problem.NotFound("Skill %s not found", uri)
	}
	return found, role, nil
}

func (b *base) permit(ctx context.Context, caller access.Caller, uri string, need access.Role) (schemas.Skill, error) {
	found, role, err := b.visible(ctx, caller, uri)
	if err == nil && role < need {
		err = problem.Forbidden("Requires %s permission on %s", need, skill.Path(uri))
	}
	return found, err
}

func (b *base) change(ctx context.Context, uri string, run func(tx *repositories.Tx, skill schemas.Skill) error) error {
	err := b.store.Change(ctx, uri, run)
	if postgres.Missing(err) {
		return problem.NotFound("Skill %s not found", uri)
	}
	return err
}

func (b *base) version(ctx context.Context, queries *schemas.Queries, key schemas.VersionParams) (schemas.Version, error) {
	version, err := queries.Version(ctx, key)
	if postgres.Missing(err) {
		return version, problem.NotFound("Skill %s has no version %s", key.SkillURI, key.ID)
	}
	return version, err
}

func (b *base) files(ctx context.Context, key schemas.FilesParams) ([]skill.File, error) {
	rows, err := b.store.Files(ctx, key)
	files := make([]skill.File, len(rows))
	for i, row := range rows {
		files[i] = skill.File(row)
	}
	return files, err
}

func (b *base) load(ctx context.Context, uri string, files []skill.File) (domain.Content, error) {
	return b.parse(ctx, uri, files, func(skill.File) bool { return true })
}

func (b *base) spec(ctx context.Context, uri string, files []skill.File) (domain.Content, error) {
	return b.parse(ctx, uri, files, func(file skill.File) bool { return file.Path == skill.Filename || file.Path == domain.ScriptsFile })
}

func (b *base) parse(ctx context.Context, uri string, files []skill.File, wanted func(skill.File) bool) (domain.Content, error) {
	data, err := repositories.Load(ctx, b.storage, uri, slices.DeleteFunc(slices.Clone(files), func(file skill.File) bool { return !wanted(file) }))
	if errors.Is(err, content.ErrBroken) {
		return domain.Content{}, err
	}
	if err != nil {
		return domain.Content{}, problem.BadGateway("%v", err)
	}
	parsed, _ := domain.Parse(domain.Content{Files: files, Data: data}, "")
	return parsed, nil
}

func origin(version schemas.Version) domain.Origin {
	decoded := domain.Origin{Channel: skill.Stable}
	_ = json.Unmarshal(version.Source, &decoded)
	return decoded
}

func annotation(version schemas.Version) *domain.Annotation {
	if len(version.Annotation) == 0 {
		return nil
	}
	var decoded domain.Annotation
	if json.Unmarshal(version.Annotation, &decoded) != nil {
		return nil
	}
	return &decoded
}

func overrides(row schemas.Skill) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	_ = json.Unmarshal(row.Overrides, &out)
	return out
}

func skillOf(row schemas.Skill) models.Skill {
	return models.Skill{URI: row.URI, Visibility: row.Visibility, Requested: string(row.Requested), Status: row.Status, Listed: row.Listed, Successor: string(row.Successor)}
}

func save(ctx context.Context, tx *repositories.Tx, row schemas.Skill) error {
	return tx.UpdateSkill(ctx, schemas.UpdateSkillParams{URI: row.URI, Visibility: row.Visibility, Requested: row.Requested, Status: row.Status, Listed: row.Listed, Successor: row.Successor})
}

func versionOf(version schemas.Version) models.Version {
	return models.Version{ID: version.ID, Label: string(version.Label), State: version.State, Source: origin(version), CreatedBy: version.CreatedBy, CreatedAt: version.CreatedAt}
}
