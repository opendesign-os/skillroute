package services

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/opendesign-os/skillroute/services/ingest/internal/clients"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type Options struct {
	Store   *repositories.Store
	Storage *content.Storage
	Encoder *encoder.Client
	Chat    *clients.Chat
	Remotes []domain.Remote
	Domains []string
	Webhook string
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

func New(o Options) *Services {
	b := &base{store: o.Store, storage: o.Storage}
	s := &Services{
		Catalog:    &Catalog{base: b},
		Metadata:   &Metadata{base: b, chat: o.Chat, domains: o.Domains},
		Namespaces: &Namespaces{base: b},
		Release:    &Release{base: b},
		Derive:     &Derive{base: b, encoder: o.Encoder},
	}
	s.Review = &Review{base: b, metadata: s.Metadata, namespaces: s.Namespaces, release: s.Release, encoder: o.Encoder}
	s.Ingest = &Ingest{base: b, release: s.Release, archive: domain.Archive{}}
	remotes := map[string]domain.Remote{}
	for _, remote := range o.Remotes {
		remotes[remote.Kind()] = remote
	}
	s.Sources = &Sources{base: b, ingest: s.Ingest, remotes: remotes, secret: o.Webhook}
	return s
}

func (b *base) grants(ctx context.Context, caller access.Caller) ([]access.Grant, error) {
	rows, err := b.store.GrantsFor(ctx, caller.Principals())
	grants := make([]access.Grant, len(rows))
	for i, g := range rows {
		grants[i] = access.Grant(g)
	}
	return grants, err
}

func (b *base) role(ctx context.Context, caller access.Caller, path string) (access.Role, error) {
	grants, err := b.grants(ctx, caller)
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
		return forbidden("需要 %s 的 %s 权限", skill.Path(path), need)
	}
	return nil
}

func (b *base) prefixes(ctx context.Context, caller access.Caller, need access.Role) ([]string, error) {
	grants, err := b.grants(ctx, caller)
	if err != nil {
		return nil, err
	}
	return caller.Prefixes(grants, need), nil
}

func (b *base) visible(ctx context.Context, caller access.Caller, uri string) (schemas.Skill, access.Role, error) {
	found, err := b.store.Skill(ctx, uri)
	if postgres.Missing(err) {
		return found, access.None, missing("技能 %s 不存在", uri)
	}
	if err != nil {
		return found, access.None, err
	}
	role, err := b.role(ctx, caller, uri)
	if err != nil {
		return found, role, err
	}
	if !caller.Sees(found.Owner, found.Visibility, role) && !caller.Inspects(found.Visibility, string(found.Requested)) {
		return found, role, missing("技能 %s 不存在", uri)
	}
	return found, role, nil
}

func (b *base) permit(ctx context.Context, caller access.Caller, uri string, need access.Role) (schemas.Skill, error) {
	found, role, err := b.visible(ctx, caller, uri)
	if err == nil && role < need {
		err = forbidden("需要 %s 的 %s 权限", skill.Path(uri), need)
	}
	return found, err
}

func (b *base) change(ctx context.Context, uri string, fn func(tx *repositories.Tx, skill schemas.Skill) error) error {
	err := b.store.Change(ctx, uri, fn)
	if postgres.Missing(err) {
		return missing("技能 %s 不存在", uri)
	}
	return err
}

func (b *base) version(ctx context.Context, q *schemas.Queries, uri, id string) (schemas.Version, error) {
	v, err := q.Version(ctx, uri, id)
	if postgres.Missing(err) {
		return v, missing("技能 %s 没有版本 %s", uri, id)
	}
	return v, err
}

func (b *base) load(ctx context.Context, uri string, files []skill.File) (domain.Content, error) {
	c, err := repositories.Load(ctx, b.storage, uri, files)
	if err != nil && !errors.Is(err, content.ErrBroken) {
		return c, unavailable("%v", err)
	}
	return c, err
}

func (b *base) files(ctx context.Context, uri, version string) ([]skill.File, error) {
	rows, err := b.store.Files(ctx, uri, version)
	files := make([]skill.File, len(rows))
	for i, row := range rows {
		files[i] = skill.File(row)
	}
	return files, err
}

func (b *base) spec(ctx context.Context, uri, version string) (domain.Content, error) {
	files, err := b.files(ctx, uri, version)
	if err != nil {
		return domain.Content{}, err
	}
	var spec []skill.File
	for _, f := range files {
		if f.Path == skill.Filename || f.Path == domain.ScriptsFile {
			spec = append(spec, f)
		}
	}
	return b.load(ctx, uri, spec)
}

func origin(v schemas.Version) domain.Origin {
	o := domain.Origin{Channel: skill.Stable}
	_ = json.Unmarshal(v.Source, &o)
	return o
}

func annotation(v schemas.Version) *domain.Annotation {
	if len(v.Annotation) == 0 {
		return nil
	}
	var a domain.Annotation
	if json.Unmarshal(v.Annotation, &a) != nil {
		return nil
	}
	return &a
}

func overrides(s schemas.Skill) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	_ = json.Unmarshal(s.Overrides, &out)
	return out
}

func skillOf(s schemas.Skill) models.Skill {
	return models.Skill{URI: s.URI, Visibility: s.Visibility, Requested: string(s.Requested), Status: s.Status, Listed: s.Listed, Successor: string(s.Successor)}
}

func save(ctx context.Context, tx *repositories.Tx, s schemas.Skill) error {
	return tx.UpdateSkill(ctx, schemas.UpdateSkillParams{URI: s.URI, Visibility: s.Visibility, Requested: s.Requested, Status: s.Status, Listed: s.Listed, Successor: s.Successor})
}

func versionOf(v schemas.Version) models.Version {
	return models.Version{ID: v.ID, Label: string(v.Label), State: v.State, Source: origin(v), CreatedBy: v.CreatedBy, CreatedAt: v.CreatedAt}
}
