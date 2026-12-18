package services

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"

	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/lexicon"
	"github.com/opendesign-os/skillroute/packages/go/policy"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/router/internal/domain"
	"github.com/opendesign-os/skillroute/services/router/internal/repositories"
	"github.com/opendesign-os/skillroute/services/router/internal/schemas"
)

type availability struct {
	catalog  int64
	rules    []policy.Rule
	personal bool
}

type scopes struct {
	store   *repositories.Store
	module  *iam.Module
	index   *lexicon.Index
	catalog *atomic.Int64
	cache   *expirable.LRU[string, availability]
}

func newScopes(options Options, catalog *atomic.Int64) *scopes {
	return &scopes{store: options.Store, module: options.Module, index: options.Index, catalog: catalog, cache: expirable.NewLRU[string, availability](4096, nil, time.Minute)}
}

type scope struct {
	caller   iam.Caller
	decision iam.Decision
	tree     *iam.Tree
	module   *iam.Module
	index    *lexicon.Index
	tenant   iam.Node
	person   string
	rules    []policy.Rule
	audience policy.Audience
	subject  bool
}

func (s *scopes) decide(ctx context.Context, caller iam.Caller, permission string, target iam.Target) (iam.Decision, error) {
	decision, err := s.module.Decide(ctx, caller, permission)
	if err != nil || !decision.Capped {
		return decision, err
	}
	return decision, s.module.Forbidden(ctx, caller, permission, target, problem.Forbidden("Permission %s is required", permission))
}

func (s *scopes) identify(caller iam.Caller) *scope {
	found := &scope{caller: caller, tree: s.module.Tree(), module: s.module, index: s.index}
	if tenant, ok := found.tree.Node(caller.Tenant); ok && !tenant.Root() {
		found.tenant = tenant
	}
	return found
}

func (s *scopes) view(ctx context.Context, caller iam.Caller) (*scope, error) {
	found := s.identify(caller)
	var err error
	if found.decision, err = s.decide(ctx, caller, policy.Read, iam.Target{Personal: true, Owner: caller.MemberID()}); err != nil {
		return nil, err
	}
	if found.tenant.ID == 0 {
		return found, nil
	}
	if caller.Username != "" && found.decision.Allow.Self != "" {
		found.person = found.tree.Address(found.tenant.ID) + "/" + skill.Personal + caller.Username
	}
	if caller.Member != nil {
		found.audience.Member, found.audience.Groups = caller.Member.ID, caller.Groups
	}
	loaded, err := s.availability(ctx, found)
	if err != nil {
		return nil, err
	}
	found.rules, found.audience.Personal, found.subject = loaded.rules, loaded.personal, true
	return found, nil
}

func (s *scopes) platform() *scope {
	return &scope{decision: iam.Decision{Platform: true}, tree: s.module.Tree(), module: s.module, index: s.index}
}

func (s *scopes) availability(ctx context.Context, found *scope) (availability, error) {
	signature := strings.Join(append([]string{strconv.FormatInt(found.tenant.ID, 10), found.audience.Member}, slices.Sorted(slices.Values(found.audience.Groups))...), "|")
	catalog := s.catalog.Load()
	if cached, ok := s.cache.Get(signature); ok && cached.catalog == catalog {
		return cached, nil
	}
	loaded := availability{catalog: catalog}
	value, err := s.module.Setting(ctx, found.tenant.ID, policy.Space)
	if err != nil {
		return loaded, err
	}
	if err := json.Unmarshal(value, &loaded.personal); err != nil {
		return loaded, err
	}
	rows, err := s.store.Rules(ctx, schemas.RulesParams{Tenant: found.tenant.ID, Member: found.audience.Member})
	if err != nil {
		return loaded, err
	}
	for _, row := range rows {
		loaded.rules = append(loaded.rules, found.rule(row))
	}
	s.cache.Add(signature, loaded)
	return loaded, nil
}

func (s *scope) rule(row schemas.RulesRow) policy.Rule {
	stored := row.Availability
	rule := policy.Rule{ID: stored.ID, Principal: iam.Reference{Type: stored.PrincipalType, ID: stored.PrincipalID}, Target: iam.Reference{Type: stored.TargetType, ID: stored.TargetID}, Tier: stored.Tier}
	switch stored.TargetType {
	case policy.Skill:
		rule.Path, rule.Source = skill.Path(row.URI), s.source(row.URI, row.Path, row.Visibility)
	case iam.TypeNode:
		id, _ := strconv.ParseInt(stored.TargetID, 10, 64)
		rule.Path = s.tree.Address(id)
	}
	return rule
}

func (s *scope) source(uri, path, visibility string) string {
	switch {
	case skill.Space(uri):
		return policy.Personal
	case iam.Head(path, 2) == s.tenant.Path:
		return policy.Tenant
	case visibility == skill.Public:
		return policy.Public
	}
	return policy.Shared
}

func (s *scope) canonical(uri string) string {
	namespace, name, err := skill.Split(uri)
	if err != nil {
		return uri
	}
	node, ok := s.tree.Resolve(namespace)
	if !ok {
		return uri
	}
	return skill.Join(s.tree.Address(node.ID), name)
}

func (s *scope) target(id, node int64) iam.Target {
	return s.module.Resource(s.caller, policy.Skill, strconv.FormatInt(id, 10), node)
}

func (s *scope) visible(id, node int64, visibility string) bool {
	return policy.Visible(s.decision, s.caller, s.target(id, node), visibility)
}

func (s *scope) judge(id int64, uri string, node int64, visibility string) string {
	target := s.target(id, node)
	switch {
	case policy.Visible(s.decision, s.caller, target, visibility):
	case policy.Visible(iam.Decision{Allow: s.decision.Allow, Platform: s.decision.Platform}, s.caller, target, visibility):
		return domain.Denied
	default:
		return domain.Missing
	}
	located, _ := s.tree.Node(node)
	if s.subject && !policy.Decide(s.rules, s.audience, policy.Item{Path: skill.Path(uri), Source: s.source(uri, located.Path, visibility)}).On {
		return domain.Off
	}
	return ""
}

func (s *scope) usable(document lexicon.Document) bool {
	return s.judge(document.ID, document.URI, document.Node, document.Visibility) == ""
}

func (s *scope) attribute(node int64, outcome string) int64 {
	located, ok := s.tree.Node(node)
	switch {
	case outcome == domain.OK && ok && s.tenant.ID != 0 && located.Tenant() == s.tenant.Path:
		return node
	case s.tenant.ID != 0:
		return s.tenant.ID
	}
	return 1
}

func (s *scope) filter(task protocol.Task) encoder.Filter {
	reach := encoder.Access{}
	switch {
	case s.decision.Platform:
		reach.Allow = []string{iam.Everyone}
	default:
		if s.decision.Allow.All {
			reach.Allow = []string{iam.Everyone}
		}
		reach.Allow = append(reach.Allow, s.paths(s.decision.Allow)...)
		reach.Deny = s.paths(s.decision.Deny)
	}
	if s.tenant.ID != 0 && policy.Insider(s.caller, s.tenant.Path) {
		reach.Tenant = new(s.tree.Address(s.tenant.ID))
	}
	if s.person != "" {
		reach.Person = new(s.person)
	}
	filter := encoder.Filter{Access: &reach, Environment: &encoder.Environment{Commands: task.Commands}}
	if task.OS != "" {
		filter.Environment.OS = new(task.OS)
	}
	if s.subject {
		computed := policy.Filter(s.rules, s.audience, s.person)
		filter.Availability = &encoder.Availability{On: computed.On, Off: computed.Off, Defaults: encoder.Defaults{Public: computed.Defaults[policy.Public], Shared: computed.Defaults[policy.Shared]}}
	}
	return filter
}

func (s *scope) paths(coverage iam.Coverage) []string {
	var paths []string
	for _, path := range coverage.Nodes {
		id, _ := strconv.ParseInt(iam.Last(path), 10, 64)
		paths = append(paths, s.tree.Address(id))
	}
	for _, item := range coverage.Resources {
		id, _ := strconv.ParseInt(item.ID, 10, 64)
		if document, ok := s.index.Find(id); item.Type == policy.Skill && ok {
			paths = append(paths, skill.Path(document.URI))
		}
	}
	return paths
}
