package services

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/interfaces"
	domain "github.com/opendesign-os/skillroute/apps/ingest/src/domain/services"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/database"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/external"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/storage"
	"github.com/opendesign-os/skillroute/apps/ingest/src/models"
	"github.com/opendesign-os/skillroute/apps/ingest/src/queries"
	"github.com/opendesign-os/skillroute/apps/ingest/src/repositories"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
)

type Options struct {
	Store    *repositories.Store
	Storage  *storage.Storage
	Encoder  *external.Encoder
	Chat     *external.Chat
	Remotes  []interfaces.Remote
	Domains  []string
	Webhook  string
	Personal bool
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
	storage *storage.Storage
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
	s.Review = &Review{base: b, metadata: s.Metadata, namespaces: s.Namespaces, release: s.Release, encoder: o.Encoder, personal: o.Personal}
	s.Ingest = &Ingest{base: b, release: s.Release, archive: domain.Archive{}}
	remotes := map[string]interfaces.Remote{}
	for _, remote := range o.Remotes {
		remotes[remote.Kind()] = remote
	}
	s.Sources = &Sources{base: b, ingest: s.Ingest, remotes: remotes, secret: o.Webhook}
	return s
}

func (b *base) role(ctx context.Context, caller entities.Caller, path string) (value_objects.Role, error) {
	rows, err := b.store.GrantsFor(ctx, caller.Principals())
	if err != nil {
		return value_objects.None, err
	}
	grants := make([]value_objects.Grant, len(rows))
	for i, g := range rows {
		grants[i] = value_objects.Grant(g)
	}
	return caller.RoleOf(value_objects.Path(path), grants), nil
}

func (b *base) require(ctx context.Context, caller entities.Caller, path string, need value_objects.Role) error {
	role, err := b.role(ctx, caller, path)
	if err != nil {
		return err
	}
	if role < need {
		return forbidden("需要 %s 的 %s 权限", value_objects.Path(path), need)
	}
	return nil
}

func (b *base) prefixes(ctx context.Context, caller entities.Caller, need value_objects.Role) ([]string, error) {
	rows, err := b.store.GrantsFor(ctx, caller.Principals())
	if err != nil {
		return nil, err
	}
	prefixes := append([]string{}, caller.Admins...)
	for _, g := range rows {
		if role, ok := value_objects.ParseRole(g.Role); ok && role >= need {
			prefixes = append(prefixes, g.Prefix)
		}
	}
	return prefixes, nil
}

func (b *base) visible(ctx context.Context, caller entities.Caller, uri string) (models.Skill, value_objects.Role, error) {
	found, err := b.store.Skill(ctx, uri)
	if database.Missing(err) {
		return found, value_objects.None, missing("技能 %s 不存在", uri)
	}
	if err != nil {
		return found, value_objects.None, err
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

func (b *base) permit(ctx context.Context, caller entities.Caller, uri string, need value_objects.Role, action string) (models.Skill, error) {
	found, role, err := b.visible(ctx, caller, uri)
	if err == nil && role < need {
		err = forbidden("%s需要 %s 的 %s 权限", action, value_objects.Path(uri), need)
	}
	return found, err
}

func (b *base) change(ctx context.Context, uri string, fn func(tx *repositories.Tx, skill models.Skill) error) error {
	err := b.store.Change(ctx, uri, fn)
	if database.Missing(err) {
		return missing("技能 %s 不存在", uri)
	}
	return err
}

func (b *base) version(ctx context.Context, q *queries.Queries, uri, id string) (models.Version, error) {
	v, err := q.Version(ctx, uri, id)
	if database.Missing(err) {
		return v, missing("技能 %s 没有版本 %s", uri, id)
	}
	return v, err
}

func (b *base) load(ctx context.Context, uri string, files []value_objects.File) (value_objects.Content, error) {
	c, err := b.storage.Load(ctx, uri, files)
	if err != nil && !errors.Is(err, storage.ErrBroken) {
		return c, unavailable("%v", err)
	}
	return c, err
}

func (b *base) files(ctx context.Context, uri, version string) ([]value_objects.File, error) {
	rows, err := b.store.Files(ctx, uri, version)
	files := make([]value_objects.File, len(rows))
	for i, row := range rows {
		files[i] = value_objects.File(row)
	}
	return files, err
}

func (b *base) spec(ctx context.Context, uri, version string) (value_objects.Content, error) {
	files, err := b.files(ctx, uri, version)
	if err != nil {
		return value_objects.Content{}, err
	}
	var spec []value_objects.File
	for _, f := range files {
		if f.Path == value_objects.SkillFile || f.Path == value_objects.ScriptsFile {
			spec = append(spec, f)
		}
	}
	return b.load(ctx, uri, spec)
}

func origin(v models.Version) value_objects.Origin {
	o := value_objects.Origin{Channel: entities.Stable}
	_ = json.Unmarshal(v.Source, &o)
	return o
}

func annotation(v models.Version) *value_objects.Annotation {
	if len(v.Annotation) == 0 {
		return nil
	}
	var a value_objects.Annotation
	if json.Unmarshal(v.Annotation, &a) != nil {
		return nil
	}
	return &a
}

func overrides(s models.Skill) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	_ = json.Unmarshal(s.Overrides, &out)
	return out
}

func skillOf(s models.Skill) schemas.Skill {
	return schemas.Skill{URI: s.URI, Visibility: s.Visibility, Requested: string(s.Requested), Status: s.Status, Listed: s.Listed, Successor: string(s.Successor)}
}

func versionOf(v models.Version) schemas.Version {
	return schemas.Version{ID: v.ID, Label: string(v.Label), State: v.State, Source: origin(v), CreatedBy: v.CreatedBy, CreatedAt: v.CreatedAt}
}
