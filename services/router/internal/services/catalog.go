package services

import (
	"context"
	"strings"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/router/internal/repositories"
	"github.com/opendesign-os/skillroute/services/router/internal/schemas"
)

type Catalog struct {
	store   *repositories.Store
	storage *content.Storage
}

func (s *Catalog) List(ctx context.Context, caller access.Caller, query protocol.SkillQuery) (protocol.Skills, error) {
	scope, err := newScope(ctx, s.store, caller)
	if err != nil {
		return protocol.Skills{}, err
	}
	rows, err := s.store.Listed(ctx, schemas.ListedParams{After: query.After, Caller: caller.User, Orgs: caller.Orgs, Everything: scope.everything, Paths: scope.paths, Count: int64(query.Limit)})
	if err != nil {
		return protocol.Skills{}, err
	}
	page := protocol.Skills{Skills: make([]protocol.Skill, len(rows)), Next: next(rows, query.Limit, func(row schemas.ListedRow) string { return row.URI })}
	for i, row := range rows {
		page.Skills[i] = protocol.Skill{URI: row.URI, Name: skill.Name(row.URI), Description: row.Description, Version: row.VersionID}
	}
	return page, nil
}

func (s *Catalog) Get(ctx context.Context, caller access.Caller, in protocol.SkillPath) (protocol.Manifest, error) {
	found, version, err := s.resolve(ctx, caller, []string{in.URI()}, in.Version)
	if err != nil {
		return protocol.Manifest{}, err
	}
	rows, err := s.store.Files(ctx, schemas.FilesParams{SkillURI: found.URI, VersionID: version})
	if err != nil {
		return protocol.Manifest{}, err
	}
	manifest := protocol.Manifest{URI: found.URI, Version: version, Frontmatter: map[string]any{}, Files: make([]protocol.File, len(rows))}
	for i, file := range rows {
		manifest.Files[i] = protocol.File{URI: found.URI + "/" + file.Path, Digest: file.Digest, Size: file.Size}
		if file.Path != skill.Filename {
			continue
		}
		data, err := s.load(ctx, found.Owner, skill.File(file))
		if err != nil {
			return protocol.Manifest{}, err
		}
		if frontmatter, _, err := skill.Frontmatter(data); err == nil {
			manifest.Frontmatter = frontmatter
		}
	}
	return manifest, nil
}

func (s *Catalog) Read(ctx context.Context, caller access.Caller, in protocol.FilePath) (skill.Content, error) {
	uri := in.URI()
	prefixes := skill.Prefixes(in.File)
	uris := make([]string, len(prefixes))
	for i, prefix := range prefixes {
		uris[i] = skill.URI(prefix)
	}
	found, version, err := s.resolve(ctx, caller, uris, in.Version)
	if err != nil {
		return skill.Content{}, err
	}
	name, ok := strings.CutPrefix(uri, found.URI+"/")
	if !ok {
		return skill.Content{}, problem.NotFound("File %s not found", uri)
	}
	file, err := s.store.File(ctx, schemas.FileParams{SkillURI: found.URI, VersionID: version, Path: name})
	if postgres.Missing(err) {
		return skill.Content{}, problem.NotFound("File %s not found", uri)
	}
	if err != nil {
		return skill.Content{}, err
	}
	data, err := s.load(ctx, found.Owner, skill.File(file))
	if err != nil {
		return skill.Content{}, err
	}
	return skill.Content{URI: uri, Version: version, Digest: file.Digest, Type: skill.Media(name), Public: found.Visibility == skill.Public, Data: data}, nil
}

func (s *Catalog) Commands(ctx context.Context, caller access.Caller) (protocol.Commands, error) {
	scope, err := newScope(ctx, s.store, caller)
	if err != nil {
		return protocol.Commands{}, err
	}
	rows, err := s.store.Commands(ctx, schemas.CommandsParams{Caller: caller.User, Orgs: caller.Orgs, Everything: scope.everything, Paths: scope.paths})
	return protocol.Commands{Commands: rows}, err
}

func (s *Catalog) Events(ctx context.Context, caller access.Caller, query protocol.EventQuery) (protocol.Events, error) {
	scope, err := newScope(ctx, s.store, caller)
	if err != nil {
		return protocol.Events{}, err
	}
	rows, err := s.store.Events(ctx, schemas.EventsParams{After: query.After, Caller: caller.User, Orgs: caller.Orgs, Everything: scope.everything, Paths: scope.paths, Count: int64(query.Limit)})
	if err != nil {
		return protocol.Events{}, err
	}
	page := protocol.Events{Events: make([]protocol.Event, len(rows)), Next: next(rows, query.Limit, func(row schemas.EventsRow) int64 { return row.ID })}
	for i, row := range rows {
		page.Events[i] = protocol.Event{ID: row.ID, At: row.At, Action: row.Action, URI: row.URI, Version: row.Version}
	}
	return page, nil
}

func (s *Catalog) load(ctx context.Context, owner string, file skill.File) ([]byte, error) {
	data, err := s.storage.Read(ctx, owner, file)
	if err != nil {
		return nil, problem.BadGateway("Content storage unavailable: %v", err)
	}
	return data, nil
}

func (s *Catalog) resolve(ctx context.Context, caller access.Caller, uris []string, version string) (schemas.SkillRow, string, error) {
	requested := uris[len(uris)-1]
	found, err := s.store.Skill(ctx, uris)
	if postgres.Missing(err) {
		return found, "", problem.NotFound("%s not found", requested)
	}
	if err != nil {
		return found, "", err
	}
	granted, err := s.store.Grants(ctx, caller.Principals())
	if err != nil {
		return found, "", err
	}
	role, visible := sees(caller, granted, resource{uri: found.URI, visibility: found.Visibility})
	inspector := caller.Inspects(found.Visibility, found.Requested)
	if !visible && !inspector {
		return found, "", problem.NotFound("%s not found", requested)
	}
	if version == "" {
		if version, err = s.store.Channel(ctx, schemas.ChannelParams{SkillURI: found.URI, Name: skill.Stable}); err != nil {
			return found, "", err
		}
		if version == "" {
			return found, "", problem.NotFound("Skill %s has no published version", found.URI)
		}
	}
	state, err := s.store.State(ctx, schemas.StateParams{Skill: found.URI, Version: version})
	if postgres.Missing(err) || err == nil && (state == skill.Revoked || !inspector && !access.Readable(state, role)) {
		return found, "", problem.NotFound("Skill %s has no version %s", found.URI, version)
	}
	return found, version, err
}
