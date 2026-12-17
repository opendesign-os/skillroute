package services

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/policy"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
)

type Availability struct {
	*base
}

type judge struct {
	rules    []policy.Rule
	audience policy.Audience
	tenant   iam.Node
	tree     *iam.Tree
}

func (s *Availability) judge(ctx context.Context, caller iam.Caller) (*judge, error) {
	tree := s.iam.Tree()
	tenant, ok := tree.Node(caller.Tenant)
	if !ok || tenant.Root() {
		return nil, nil
	}
	audience := policy.Audience{}
	if caller.Member != nil {
		audience.Member, audience.Groups = caller.Member.ID, caller.Groups
	}
	if err := s.setting(ctx, tenant.ID, policy.Space, &audience.Personal); err != nil {
		return nil, err
	}
	rows, err := s.store.Rules(ctx, schemas.RulesParams{Tenant: tenant.ID, Member: audience.Member})
	if err != nil {
		return nil, err
	}
	found := &judge{audience: audience, tenant: tenant, tree: tree}
	for _, row := range rows {
		found.rules = append(found.rules, found.decode(row))
	}
	return found, nil
}

func (j *judge) decode(row schemas.RulesRow) policy.Rule {
	stored := row.Availability
	rule := policy.Rule{ID: stored.ID, Principal: iam.Reference{Type: stored.PrincipalType, ID: stored.PrincipalID}, Target: iam.Reference{Type: stored.TargetType, ID: stored.TargetID}, Tier: stored.Tier}
	switch stored.TargetType {
	case policy.Skill:
		rule.Path, rule.Source = skill.Path(row.URI), j.source(row.URI, row.Path, row.Visibility)
	case iam.TypeNode:
		id, _ := strconv.ParseInt(stored.TargetID, 10, 64)
		rule.Path = j.tree.Address(id)
	}
	return rule
}

func (j *judge) source(uri, path, visibility string) string {
	switch {
	case skill.Space(uri):
		return policy.Personal
	case iam.Head(path, 2) == j.tenant.Path:
		return policy.Tenant
	case visibility == skill.Public:
		return policy.Public
	}
	return policy.Shared
}

func (j *judge) verdict(row schemas.Skill) *models.Verdict {
	if j == nil {
		return nil
	}
	node, _ := j.tree.Node(row.NodeID)
	verdict := policy.Decide(j.rules, j.audience, policy.Item{Path: skill.Path(row.URI), Source: j.source(row.URI, node.Path, row.Visibility)})
	shown := &models.Verdict{Tier: verdict.Tier, On: verdict.On}
	if verdict.Rule != nil {
		rule := j.rule(*verdict.Rule)
		shown.Rule = &rule
	}
	if verdict.Choice != nil {
		choice := j.rule(*verdict.Choice)
		shown.Choice = &choice
	}
	return shown
}

func (j *judge) rule(rule policy.Rule) models.Rule {
	shown := models.Rule{ID: rule.ID, Principal: rule.Principal.String(), Target: rule.Target.Type + ":" + rule.Path, Tier: rule.Tier}
	if rule.Target.Type == policy.TypeSource {
		shown.Target = rule.Target.String()
	}
	return shown
}

func (s *Availability) List(ctx context.Context, caller iam.Caller) (models.Rules, error) {
	found, err := s.judge(ctx, caller)
	list := models.Rules{Rules: []models.Rule{}}
	if err != nil || found == nil {
		return list, err
	}
	for _, rule := range found.rules {
		list.Rules = append(list.Rules, found.rule(rule))
	}
	return list, nil
}

type placement struct {
	tenant    iam.Node
	principal iam.Reference
	target    iam.Reference
	self      bool
}

func (s *Availability) place(ctx context.Context, caller iam.Caller, rule models.Rule) (placement, error) {
	tree := s.iam.Tree()
	tenant, ok := tree.Node(caller.Tenant)
	if !ok || tenant.Root() {
		return placement{}, problem.Forbidden("Availability rules belong to a tenant; the caller has none")
	}
	found := placement{tenant: tenant}
	kind, value, _ := strings.Cut(rule.Principal, ":")
	switch kind {
	case iam.TypeNode:
		if value != strconv.FormatInt(tenant.ID, 10) {
			return found, problem.Invalid("principal node must be the caller's tenant %d", tenant.ID)
		}
		found.principal = iam.Reference{Type: iam.TypeNode, ID: value}
	case iam.TypeGroup:
		id, _ := strconv.ParseInt(value, 10, 64)
		group, err := s.iam.Group(ctx, id)
		if problem.Status(err) == http.StatusNotFound {
			return found, problem.Invalid("group %s not found", value)
		}
		if err != nil {
			return found, err
		}
		if group.NodeID != tenant.ID {
			return found, problem.Invalid("group %s is not in the caller's tenant", value)
		}
		found.principal = iam.Reference{Type: iam.TypeGroup, ID: value}
	case iam.TypeMember:
		if caller.Member == nil || value != caller.Member.ID {
			return found, problem.Invalid("a member rule can only be the caller's own choice")
		}
		found.principal, found.self = iam.Reference{Type: iam.TypeMember, ID: value}, true
	default:
		return found, problem.Invalid("principal must be node:<tenant id>, group:<group id> or member:<member id>")
	}
	kind, value, _ = strings.Cut(rule.Target, ":")
	switch kind {
	case policy.Skill:
		row, err := s.find(ctx, caller, skill.URI(value))
		if err != nil {
			return found, err
		}
		found.target = iam.Reference{Type: policy.Skill, ID: strconv.FormatInt(row.ID, 10)}
	case iam.TypeNode:
		node, ok := tree.Resolve(value)
		if !ok || node.Root() || node.Personal() {
			return found, problem.Invalid("namespace %s not found", value)
		}
		found.target = iam.Reference{Type: iam.TypeNode, ID: strconv.FormatInt(node.ID, 10)}
	case policy.TypeSource:
		if value != policy.Public && value != policy.Shared {
			return found, problem.Invalid("source must be public or shared")
		}
		found.target = iam.Reference{Type: policy.TypeSource, ID: value}
	default:
		return found, problem.Invalid("target must be skill:<path>, node:<path> or source:public|shared")
	}
	if found.self && (found.target.Type != policy.Skill || rule.Tier != policy.Enabled && rule.Tier != policy.Blocked) {
		return found, problem.Invalid("a member's own choice targets a skill and is enabled or blocked")
	}
	return found, nil
}

func (s *Availability) authorize(ctx context.Context, caller iam.Caller, found placement, action string, object iam.Reference) error {
	target := s.iam.Node(found.tenant.ID)
	if found.self {
		target = iam.Target{Member: caller.Member.ID}
	}
	return s.base.authorize(ctx, caller, policy.Enable, target, action, found.tenant.ID, object)
}

func (s *Availability) Put(ctx context.Context, caller iam.Caller, in models.RuleInput) (models.Rule, error) {
	if !policy.CheckTier(in.Body.Tier) {
		return models.Rule{}, problem.Invalid("tier must be blocked, optional, enabled or required")
	}
	found, err := s.place(ctx, caller, in.Body)
	if err != nil {
		return models.Rule{}, err
	}
	const action = "skills.availability.update"
	if err := s.authorize(ctx, caller, found, action, iam.Reference{Type: "availability"}); err != nil {
		return models.Rule{}, err
	}
	shown := in.Body
	err = s.store.Tx(ctx, func(tx *repositories.Tx) error {
		row, err := tx.PutRule(ctx, schemas.PutRuleParams{NodeID: found.tenant.ID, PrincipalType: found.principal.Type, PrincipalID: found.principal.ID, TargetType: found.target.Type, TargetID: found.target.ID, Tier: in.Body.Tier})
		if err != nil {
			return err
		}
		shown.ID = row.ID
		object := iam.Reference{Type: "availability", ID: strconv.FormatInt(row.ID, 10)}
		if err := tx.Record(ctx, caller, action, found.tenant.ID, object, shown); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Action: "availability", Node: found.tenant.ID, Detail: shown})
	})
	return shown, err
}

func (s *Availability) Delete(ctx context.Context, caller iam.Caller, in models.RulePath) error {
	row, err := s.store.Rule(ctx, in.ID)
	if postgres.Missing(err) || err == nil && row.NodeID != caller.Tenant {
		return problem.NotFound("Rule %d not found", in.ID)
	}
	if err != nil {
		return err
	}
	tenant, _ := s.iam.Tree().Node(row.NodeID)
	found := placement{tenant: tenant, self: row.PrincipalType == iam.TypeMember}
	if found.self && (caller.Member == nil || caller.Member.ID != row.PrincipalID) {
		return problem.NotFound("Rule %d not found", in.ID)
	}
	const action = "skills.availability.delete"
	object := iam.Reference{Type: "availability", ID: strconv.FormatInt(row.ID, 10)}
	if err := s.authorize(ctx, caller, found, action, object); err != nil {
		return err
	}
	return s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := tx.DeleteRule(ctx, row.ID); err != nil {
			return err
		}
		if err := tx.Record(ctx, caller, action, row.NodeID, object, row); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Action: "availability", Node: row.NodeID, Detail: map[string]int64{"deleted": row.ID}})
	})
}
