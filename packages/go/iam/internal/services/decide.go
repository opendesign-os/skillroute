package services

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
)

func (s *Services) Subject(member domain.Member, groups []string) domain.Subject {
	subject := domain.Subject{Member: member.ID, Chain: member.Path, Guest: member.Type == domain.Guest, Groups: groups}
	if node, ok := s.Tree().Node(member.NodeID); ok {
		subject.Node, subject.Tenant = node.Path, node.Tenant()
	}
	return subject
}

func (s *Services) principals(subject domain.Subject) []string {
	if subject.Guest || subject.Node == "" {
		return []string{domain.Root}
	}
	labels := strings.Split(subject.Node, ".")
	return labels
}

func (s *Services) bindings(ctx context.Context, subject domain.Subject, key string) ([]domain.Binding, error) {
	nodes := []string{}
	if subject.Member != "" {
		nodes = s.principals(subject)
	}
	signature := strings.Join([]string{"bindings", subject.Member, strings.Join(subject.Groups, ","), key, strings.Join(nodes, ",")}, "|")
	return remember(s, signature, 10*time.Minute, func() ([]domain.Binding, time.Time, error) {
		rows, err := s.store.Queries().SubjectBindings(ctx, schemas.SubjectBindingsParams{Member: subject.Member, Groups: append([]string{}, subject.Groups...), Key: key, Nodes: nodes})
		if err != nil {
			return nil, time.Time{}, err
		}
		var expires time.Time
		bindings := make([]domain.Binding, 0, len(rows))
		for _, row := range rows {
			binding := domain.Binding{
				ID:         row.ID,
				Principal:  domain.Reference{Type: row.PrincipalType, ID: row.PrincipalID},
				Role:       domain.Reference{Type: row.RoleType, ID: row.RoleID},
				Scope:      domain.Reference{Type: row.ScopeType, ID: row.ScopeID},
				Path:       row.Path,
				Effect:     row.Effect,
				Exceptions: row.Exceptions,
				Expires:    time.Time(row.ExpiresAt),
			}
			binding.Permissions = s.permissions(binding.Role, row.Permissions)
			if !binding.Expires.IsZero() && (expires.IsZero() || binding.Expires.Before(expires)) {
				expires = binding.Expires
			}
			bindings = append(bindings, binding)
		}
		return bindings, expires, nil
	})
}

func (s *Services) permissions(role domain.Reference, custom []string) []string {
	if role.Type == domain.TypeRole {
		return custom
	}
	preset, _ := s.registry.Role(role.ID)
	return preset.Permissions
}

func (s *Services) Decide(ctx context.Context, caller domain.Caller, permission string) (domain.Decision, error) {
	if caller.Token {
		if !s.registry.Allowed(caller.Scopes)[permission] {
			return domain.Decision{Capped: true}, nil
		}
		allowed, err := s.client(ctx, caller)
		if err != nil || !allowed {
			return domain.Decision{Capped: err == nil}, err
		}
	}
	return s.uncapped(ctx, caller, permission)
}

func (s *Services) uncapped(ctx context.Context, caller domain.Caller, permission string) (domain.Decision, error) {
	now := time.Now()
	var decision domain.Decision
	var tenant string
	if caller.Member != nil {
		subject := s.Subject(*caller.Member, caller.Groups)
		tenant = subject.Tenant
		bindings, err := s.bindings(ctx, subject, "")
		if err != nil {
			return decision, err
		}
		decision = s.registry.Evaluate(subject, bindings, permission, now)
	}
	if caller.Key == nil {
		return decision, nil
	}
	chain := strings.Split(caller.Key.Path, ".")
	for index := len(chain) - 1; index >= 0; index-- {
		bindings, err := s.bindings(ctx, domain.Subject{}, chain[index])
		if err != nil {
			return decision, err
		}
		limit := s.registry.Evaluate(domain.Subject{}, bindings, permission, now)
		if limit.Empty() {
			return domain.Decision{Capped: true}, nil
		}
		if index == len(chain)-1 && caller.Member == nil {
			decision = limit
			continue
		}
		decision = intersect(decision, limit, tenant)
	}
	return decision, nil
}

func intersect(decision, limit domain.Decision, tenant string) domain.Decision {
	if limit.Platform {
		return decision
	}
	allow := decision.Allow
	if decision.Platform {
		allow = domain.Coverage{All: true}
	}
	return domain.Decision{Allow: allow.Intersect(limit.Allow, tenant), Deny: decision.Deny}
}

func (s *Services) client(ctx context.Context, caller domain.Caller) (bool, error) {
	if caller.Client == "" || slices.Contains(s.firstParty(), caller.Client) {
		return true, nil
	}
	value, err := s.Setting(ctx, caller.Tenant, "iam.clients")
	if err != nil {
		return false, err
	}
	var allowed []string
	if err := json.Unmarshal(value, &allowed); err != nil {
		return false, err
	}
	return slices.ContainsFunc(allowed, func(entry string) bool {
		return entry == domain.Everyone || entry == caller.Client || strings.HasSuffix(entry, "/") && strings.HasPrefix(caller.Client, entry)
	}), nil
}

func (s *Services) firstParty() []string {
	ids := make([]string, 0, len(s.registry.Clients))
	for _, client := range s.registry.Clients {
		ids = append(ids, client.ID)
	}
	return ids
}

func (s *Services) Can(ctx context.Context, caller domain.Caller, permission string, target domain.Target) (bool, error) {
	decision, err := s.Decide(ctx, caller, permission)
	return decision.Covers(target), err
}

func (s *Services) Insufficient(ctx context.Context, caller domain.Caller, permission string, target domain.Target) []string {
	if !caller.Token || s.registry.Allowed(caller.Scopes)[permission] {
		return nil
	}
	decision, err := s.uncapped(ctx, caller, permission)
	if err != nil || !decision.Covers(target) {
		return nil
	}
	return s.registry.Needed(permission)
}

func (s *Services) Node(id int64) domain.Target {
	node, _ := s.Tree().Node(id)
	return domain.Target{Path: node.Path, Personal: node.Personal()}
}

func (s *Services) Personal(caller domain.Caller, node domain.Node) domain.Target {
	target := domain.Target{Path: node.Path, Personal: true}
	if caller.Member != nil && caller.Username != "" && node.Slug == "~"+caller.Username && node.Tenant() == domain.Head(s.Path(caller.Tenant), 2) {
		target.Owner = caller.Member.ID
	}
	return target
}

func (s *Services) Resource(caller domain.Caller, kind, id string, node int64) domain.Target {
	located, _ := s.Tree().Node(node)
	if located.Personal() {
		target := s.Personal(caller, located)
		target.Type, target.ID = kind, id
		return target
	}
	return domain.Target{Path: located.Path, Type: kind, ID: id}
}

func (s *Services) Path(id int64) string {
	node, _ := s.Tree().Node(id)
	return node.Path
}

func FormatID(id int64) string {
	return strconv.FormatInt(id, 10)
}
