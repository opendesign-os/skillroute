package services

import (
	"context"
	"strings"

	"github.com/opendesign-os/skillroute/apps/router/internal/domain"
	"github.com/opendesign-os/skillroute/apps/router/internal/models"
	"github.com/opendesign-os/skillroute/apps/router/internal/repositories"
	"github.com/opendesign-os/skillroute/apps/router/internal/schemas"
	"github.com/opendesign-os/skillroute/libs/go/access"
	"github.com/opendesign-os/skillroute/libs/go/content"
	"github.com/opendesign-os/skillroute/libs/go/postgres"
	"github.com/opendesign-os/skillroute/libs/go/skill"
)

type Catalog struct {
	store   *repositories.Store
	storage *content.Storage
}

func (s *Catalog) List(ctx context.Context, caller access.Caller, q models.SkillQuery) (models.Skills, error) {
	scope, err := s.scope(ctx, caller)
	if err != nil {
		return models.Skills{}, err
	}
	rows, err := s.store.Listed(ctx, schemas.ListedParams{After: q.After, Caller: caller.User, Orgs: caller.Orgs, Everything: scope.everything, Paths: scope.paths, Count: int64(q.Limit)})
	if err != nil {
		return models.Skills{}, err
	}
	page := models.Skills{Skills: make([]models.Skill, len(rows))}
	for i, r := range rows {
		page.Skills[i] = models.Skill{URI: r.URI, Name: skill.Name(r.URI), Description: r.Description, Version: r.VersionID}
	}
	if len(rows) == int(q.Limit) {
		page.Next = rows[len(rows)-1].URI
	}
	return page, nil
}

func (s *Catalog) Get(ctx context.Context, caller access.Caller, in models.SkillPath) (models.Manifest, error) {
	found, version, err := s.resolve(ctx, caller, in.URI(), []string{in.URI()}, in.Version)
	if err != nil {
		return models.Manifest{}, err
	}
	rows, err := s.store.Files(ctx, found.URI, version)
	if err != nil {
		return models.Manifest{}, err
	}
	manifest := models.Manifest{URI: found.URI, Version: version, Frontmatter: map[string]any{}, Files: make([]models.File, len(rows))}
	for i, f := range rows {
		manifest.Files[i] = models.File{URI: found.URI + "/" + f.Path, Digest: f.Digest, Size: f.Size}
		if f.Path != skill.Filename {
			continue
		}
		data, err := s.storage.Read(ctx, found.Owner, skill.File(f))
		if err != nil {
			return models.Manifest{}, unavailable("%v", err)
		}
		if meta, _, err := skill.Frontmatter(data); err == nil {
			manifest.Frontmatter = meta
		}
	}
	return manifest, nil
}

func (s *Catalog) Read(ctx context.Context, caller access.Caller, in models.FilePath) (domain.Content, error) {
	uri := in.URI()
	prefixes := skill.Prefixes(in.File)
	uris := make([]string, len(prefixes))
	for i, prefix := range prefixes {
		uris[i] = skill.URI(prefix)
	}
	found, version, err := s.resolve(ctx, caller, uri, uris, in.Version)
	if err != nil {
		return domain.Content{}, err
	}
	name, ok := strings.CutPrefix(uri, found.URI+"/")
	if !ok {
		return domain.Content{}, missing("文件 %s 不存在", uri)
	}
	f, err := s.store.File(ctx, found.URI, version, name)
	if postgres.Missing(err) {
		return domain.Content{}, missing("文件 %s 不存在", uri)
	}
	if err != nil {
		return domain.Content{}, err
	}
	data, err := s.storage.Read(ctx, found.Owner, skill.File(f))
	if err != nil {
		return domain.Content{}, unavailable("%v", err)
	}
	return domain.Content{URI: uri, Version: version, Digest: f.Digest, Type: domain.Media(name), Public: found.Visibility == skill.Public, Data: data}, nil
}

func (s *Catalog) Commands(ctx context.Context, caller access.Caller) (models.Commands, error) {
	scope, err := s.scope(ctx, caller)
	if err != nil {
		return models.Commands{}, err
	}
	rows, err := s.store.Commands(ctx, schemas.CommandsParams{Caller: caller.User, Orgs: caller.Orgs, Everything: scope.everything, Paths: scope.paths})
	if rows == nil {
		rows = []string{}
	}
	return models.Commands{Commands: rows}, err
}

func (s *Catalog) Events(ctx context.Context, caller access.Caller, q models.EventQuery) (models.Events, error) {
	scope, err := s.scope(ctx, caller)
	if err != nil {
		return models.Events{}, err
	}
	rows, err := s.store.Events(ctx, schemas.EventsParams{After: q.After, Caller: caller.User, Orgs: caller.Orgs, Everything: scope.everything, Paths: scope.paths, Count: int64(q.Limit)})
	if err != nil {
		return models.Events{}, err
	}
	page := models.Events{Events: make([]models.Event, len(rows))}
	for i, r := range rows {
		page.Events[i] = models.Event{ID: r.ID, At: r.At, Action: r.Action, URI: r.URI, Version: r.Version}
	}
	if len(rows) == int(q.Limit) {
		page.Next = rows[len(rows)-1].ID
	}
	return page, nil
}

type scope struct {
	everything bool
	paths      []string
}

func (s *Catalog) scope(ctx context.Context, caller access.Caller) (scope, error) {
	granted, err := grants(ctx, s.store, caller)
	if err != nil {
		return scope{}, err
	}
	everything, paths := access.Coverage(caller.Prefixes(granted, access.Read))
	return scope{everything: everything, paths: paths}, nil
}

func (s *Catalog) resolve(ctx context.Context, caller access.Caller, label string, uris []string, version string) (schemas.SkillRow, string, error) {
	found, err := s.store.Skill(ctx, uris)
	if postgres.Missing(err) {
		return found, "", missing("%s 不存在", label)
	}
	if err != nil {
		return found, "", err
	}
	granted, err := grants(ctx, s.store, caller)
	if err != nil {
		return found, "", err
	}
	role, visible := sees(caller, granted, found.URI, found.Owner, found.Visibility)
	inspector := caller.Inspects(found.Visibility, found.Requested)
	if !visible && !inspector {
		return found, "", missing("%s 不存在", label)
	}
	if version == "" {
		if version, err = s.store.Channel(ctx, found.URI, skill.Stable); err != nil {
			return found, "", err
		}
		if version == "" {
			return found, "", missing("技能 %s 没有已发布的版本", found.URI)
		}
	}
	state, err := s.store.State(ctx, found.URI, version)
	if postgres.Missing(err) || err == nil && (state == skill.Revoked || !access.Readable(state, role, inspector)) {
		return found, "", missing("技能 %s 没有版本 %s", found.URI, version)
	}
	return found, version, err
}
