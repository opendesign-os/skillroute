package services

import (
	"cmp"
	"context"
	"net/http"
	"slices"
	"strings"

	lru "github.com/hashicorp/golang-lru/v2"

	"github.com/opendesign-os/skillroute/packages/go/content"
	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/lexicon"
	"github.com/opendesign-os/skillroute/packages/go/policy"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/router/internal/domain"
	"github.com/opendesign-os/skillroute/services/router/internal/repositories"
	"github.com/opendesign-os/skillroute/services/router/internal/schemas"
)

type Catalog struct {
	store     *repositories.Store
	storage   *content.Storage
	index     *lexicon.Index
	scopes    *scopes
	calls     *Calls
	manifests *lru.Cache[string, protocol.Manifest]
}

type resolved struct {
	row     schemas.SkillRow
	version string
	public  bool
}

func newCatalog(options Options, scopes *scopes, calls *Calls) (*Catalog, error) {
	manifests, err := lru.New[string, protocol.Manifest](cacheSize)
	if err != nil {
		return nil, err
	}
	return &Catalog{store: options.Store, storage: options.Storage, index: options.Index, scopes: scopes, calls: calls, manifests: manifests}, nil
}

func (s *Catalog) List(ctx context.Context, caller iam.Caller, query protocol.SkillQuery) (protocol.Skills, error) {
	call := domain.Call{Method: protocol.List}
	found, err := s.scopes.view(ctx, caller)
	if err != nil {
		s.calls.fail(ctx, caller, call, err)
		return protocol.Skills{}, err
	}
	page := protocol.Skills{Skills: []protocol.Manifest{}}
	for _, document := range s.index.Documents() {
		if len(page.Skills) == int(query.Limit) {
			page.Next = page.Skills[len(page.Skills)-1].URI
			break
		}
		if document.URI <= query.After || !document.Listed || !found.usable(document) {
			continue
		}
		manifest, err := s.manifest(ctx, document.URI, document.Version, document.Owner)
		if err != nil {
			s.calls.fail(ctx, caller, call, err)
			return protocol.Skills{}, err
		}
		page.Skills = append(page.Skills, manifest)
	}
	call.Outcome = domain.OK
	s.calls.record(ctx, found, call, 0)
	return page, nil
}

func (s *Catalog) Get(ctx context.Context, caller iam.Caller, in protocol.SkillPath) (protocol.Manifest, error) {
	call := domain.Call{Method: protocol.Get}
	found, err := s.scopes.view(ctx, caller)
	if err != nil {
		s.calls.fail(ctx, caller, call, err)
		return protocol.Manifest{}, err
	}
	uri := found.canonical(in.URI())
	call.Skill = uri
	target, reason, err := s.resolve(ctx, found, []string{uri}, in.Version)
	if err == nil {
		call.Version = target.version
		var manifest protocol.Manifest
		if manifest, err = s.manifest(ctx, target.row.URI, target.version, target.row.Owner); err == nil {
			call.Outcome = domain.OK
			s.calls.record(ctx, found, call, target.row.NodeID)
			return manifest, nil
		}
	}
	s.conclude(ctx, found, call, reason, err)
	return protocol.Manifest{}, err
}

func (s *Catalog) Read(ctx context.Context, caller iam.Caller, in protocol.FilePath) (skill.Content, error) {
	call := domain.Call{Method: protocol.Read}
	found, err := s.scopes.view(ctx, caller)
	if err != nil {
		s.calls.fail(ctx, caller, call, err)
		return skill.Content{}, err
	}
	prefixes := skill.Prefixes(in.File)
	uris := make([]string, len(prefixes))
	for i, prefix := range prefixes {
		uris[i] = found.canonical(skill.URI(prefix))
	}
	target, reason, err := s.resolve(ctx, found, uris, in.Version)
	if err != nil {
		call.Skill = cmp.Or(target.row.URI, uris[len(uris)-1])
		s.conclude(ctx, found, call, reason, err)
		return skill.Content{}, err
	}
	name := strings.TrimPrefix(strings.TrimPrefix(skill.Path(in.File), prefixes[slices.Index(uris, target.row.URI)]), "/")
	call.Skill, call.Version, call.Paths = target.row.URI, target.version, []string{name}
	content, err := s.file(ctx, target, name)
	if err != nil {
		s.conclude(ctx, found, call, "", err)
		return skill.Content{}, err
	}
	call.Outcome = domain.OK
	s.calls.record(ctx, found, call, target.row.NodeID)
	return content, nil
}

func (s *Catalog) file(ctx context.Context, target resolved, name string) (skill.Content, error) {
	uri := target.row.URI + "/" + name
	file, err := s.store.File(ctx, schemas.FileParams{SkillURI: target.row.URI, VersionID: target.version, Path: name})
	if postgres.Missing(err) {
		return skill.Content{}, problem.NotFound("File %s not found", uri)
	}
	if err != nil {
		return skill.Content{}, err
	}
	data, err := s.load(ctx, target.row.Owner, skill.File(file))
	if err != nil {
		return skill.Content{}, err
	}
	return skill.Content{URI: uri, Version: target.version, Digest: file.Digest, Type: skill.Media(name), Public: target.public, Data: data}, nil
}

func (s *Catalog) conclude(ctx context.Context, found *scope, call domain.Call, reason string, err error) {
	call.Outcome = domain.Failed
	if problem.Status(err) == http.StatusNotFound {
		call.Outcome, call.Reason = domain.NotFound, cmp.Or(reason, domain.Missing)
	}
	s.calls.record(ctx, found, call, 0)
}

func (s *Catalog) Commands(ctx context.Context, caller iam.Caller) (protocol.Commands, error) {
	found, err := s.scopes.view(ctx, caller)
	if err != nil {
		return protocol.Commands{}, err
	}
	commands := []string{}
	for _, document := range s.index.Documents() {
		if found.visible(document.ID, document.Node, document.Visibility) {
			commands = append(commands, document.Commands...)
		}
	}
	slices.Sort(commands)
	return protocol.Commands{Commands: slices.Compact(commands)}, nil
}

func (s *Catalog) Events(ctx context.Context, caller iam.Caller, query protocol.EventQuery) (protocol.Events, error) {
	found, err := s.scopes.view(ctx, caller)
	if err != nil {
		return protocol.Events{}, err
	}
	rows, err := s.events(ctx, query)
	if err != nil {
		return protocol.Events{}, err
	}
	page := protocol.Events{Events: []protocol.Event{}}
	for _, row := range rows {
		visible := row.SkillID != 0 && found.visible(row.SkillID, row.NodeID, row.Visibility)
		if visible || row.URI == "" && row.Action == protocol.Availability && found.tenant.ID != 0 && row.NodeID == found.tenant.ID {
			page.Events = append(page.Events, protocol.Event{ID: row.ID, CreatedAt: row.CreatedAt, Action: row.Action, URI: row.URI, Version: row.Version, Origin: row.Origin})
		}
	}
	if len(rows) == int(query.Limit) {
		page.Next = rows[len(rows)-1].ID
	}
	return page, nil
}

func (s *Catalog) manifest(ctx context.Context, uri, version, owner string) (protocol.Manifest, error) {
	key := uri + "\x00" + version
	if cached, ok := s.manifests.Get(key); ok {
		return cached, nil
	}
	rows, err := s.store.Files(ctx, schemas.FilesParams{SkillURI: uri, VersionID: version})
	if err != nil {
		return protocol.Manifest{}, err
	}
	manifest := protocol.Manifest{URI: uri, Version: version, Frontmatter: map[string]any{}, Files: make([]protocol.File, len(rows))}
	for i, file := range rows {
		manifest.Files[i] = protocol.File{URI: uri + "/" + file.Path, Digest: file.Digest, Size: file.Size}
		if file.Path != skill.Filename {
			continue
		}
		data, err := s.load(ctx, owner, skill.File(file))
		if err != nil {
			return protocol.Manifest{}, err
		}
		if frontmatter, _, err := skill.Frontmatter(data); err == nil {
			manifest.Frontmatter = frontmatter
		}
	}
	s.manifests.Add(key, manifest)
	return manifest, nil
}

func (s *Catalog) load(ctx context.Context, owner string, file skill.File) ([]byte, error) {
	data, err := s.storage.Read(ctx, owner, file)
	if err != nil {
		return nil, problem.BadGateway("Content storage unavailable: %v", err)
	}
	return data, nil
}

func (s *Catalog) resolve(ctx context.Context, found *scope, uris []string, version string) (resolved, string, error) {
	requested := uris[len(uris)-1]
	row, err := s.store.Skill(ctx, uris)
	if postgres.Missing(err) {
		return resolved{}, domain.Missing, problem.NotFound("%s not found", requested)
	}
	if err != nil {
		return resolved{}, "", err
	}
	target := resolved{row: row, version: version, public: row.Visibility == skill.Public}
	reason := found.judge(row.ID, row.URI, row.NodeID, row.Visibility)
	certify := false
	if reason == domain.Missing || reason == domain.Denied {
		if certify, err = s.certifies(ctx, found, row); err != nil {
			return target, "", err
		}
	}
	if reason != "" && !certify {
		return target, reason, problem.NotFound("%s not found", requested)
	}
	if target.version == "" {
		if target.version, err = s.store.Channel(ctx, schemas.ChannelParams{SkillURI: row.URI, Name: skill.Stable}); err != nil {
			return target, "", err
		}
		if target.version == "" {
			return target, domain.Missing, problem.NotFound("Skill %s has no published version", row.URI)
		}
	}
	state, err := s.store.State(ctx, schemas.StateParams{Skill: row.URI, Version: target.version})
	switch {
	case postgres.Missing(err) || err == nil && state == skill.Revoked:
		return target, domain.Missing, problem.NotFound("Skill %s has no version %s", row.URI, target.version)
	case err != nil || skill.Released(state) || certify:
		return target, "", err
	}
	decision, err := found.module.Decide(ctx, found.caller, policy.Inspect)
	if err == nil && !decision.Covers(found.target(row.ID, row.NodeID)) {
		return target, domain.Missing, problem.NotFound("Skill %s has no version %s", row.URI, target.version)
	}
	return target, "", err
}

func (s *Catalog) certifies(ctx context.Context, found *scope, row schemas.SkillRow) (bool, error) {
	if row.Visibility != skill.Public && row.Requested != skill.Public {
		return false, nil
	}
	decision, err := found.module.Decide(ctx, found.caller, policy.Certify)
	return decision.Platform, err
}

func (s *Catalog) events(ctx context.Context, query protocol.EventQuery) ([]schemas.EventsRow, error) {
	if query.Order != protocol.Newest {
		return s.store.Events(ctx, schemas.EventsParams{After: query.After, Count: int64(query.Limit)})
	}
	latest, err := s.store.Latest(ctx, schemas.LatestParams{Before: query.After, Count: int64(query.Limit)})
	rows := make([]schemas.EventsRow, len(latest))
	for index, row := range latest {
		rows[index] = schemas.EventsRow(row)
	}
	return rows, err
}
