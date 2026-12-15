package services

import (
	"cmp"
	"context"
	"slices"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
)

const (
	manual    = "manual"
	automatic = "auto"
)

type Namespaces struct {
	*base
}

func (s *Namespaces) check(ctx context.Context, caller access.Caller, namespace string, need access.Role) error {
	if err := skill.CheckNamespace(namespace); err != nil {
		return problem.Invalid("%v", err)
	}
	return s.require(ctx, caller, namespace, need)
}

func (s *Namespaces) policies(ctx context.Context, paths []string) ([]models.Policy, error) {
	rows, err := s.store.Policies(ctx, paths)
	if err != nil {
		return nil, err
	}
	policies := make([]models.Policy, len(rows))
	for i, row := range rows {
		policies[i] = models.Policy{Prefix: row.Prefix, Review: cmp.Or(row.Review, manual)}
	}
	return policies, nil
}

func (s *Namespaces) policy(ctx context.Context, path string) (models.Policy, error) {
	policies, err := s.policies(ctx, []string{skill.Path(path)})
	if err != nil {
		return models.Policy{}, err
	}
	return policies[0], nil
}

func (s *Namespaces) List(ctx context.Context, caller access.Caller) (models.Namespaces, error) {
	grants, err := s.store.GrantsFor(ctx, caller.Principals())
	if err != nil {
		return models.Namespaces{}, err
	}
	prefixes := caller.Prefixes(grants, access.Write)
	if slices.Contains(prefixes, skill.Everything) {
		if prefixes, err = s.store.Prefixes(ctx); err != nil {
			return models.Namespaces{}, err
		}
	}
	if caller.User != "" {
		prefixes = append(prefixes, caller.User)
	}
	counts, err := s.store.Counts(ctx, slices.Compact(slices.Sorted(slices.Values(prefixes))))
	if err != nil {
		return models.Namespaces{}, err
	}
	paths := make([]string, len(counts))
	for i, count := range counts {
		paths[i] = count.Prefix
	}
	policies, err := s.policies(ctx, paths)
	if err != nil {
		return models.Namespaces{}, err
	}
	list := models.Namespaces{Namespaces: make([]models.Namespace, len(counts))}
	for i, count := range counts {
		policy := policies[i]
		list.Namespaces[i] = models.Namespace{Prefix: count.Prefix, Role: caller.RoleOf(count.Prefix, grants).String(), Skills: count.Skills, Grants: count.Grants, Review: policy.Review, Inherited: policy.Prefix != count.Prefix}
	}
	return list, nil
}

func (s *Namespaces) Grants(ctx context.Context, caller access.Caller, in models.NamespacePath) (models.Grants, error) {
	if err := s.check(ctx, caller, in.Namespace, access.Admin); err != nil {
		return models.Grants{}, err
	}
	grants, err := s.store.GrantsAround(ctx, in.Namespace)
	return models.Grants{Grants: grants}, err
}

func (s *Namespaces) Grant(ctx context.Context, caller access.Caller, in models.GrantInput) error {
	grant := access.Grant{Prefix: in.Namespace, Principal: in.Principal, Role: in.Body.Role}
	if err := skill.CheckPrincipal(grant.Principal); err != nil {
		return problem.Invalid("%v", err)
	}
	if err := s.check(ctx, caller, grant.Prefix, access.Admin); err != nil {
		return err
	}
	return s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := tx.SetGrant(ctx, schemas.SetGrantParams(grant)); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Actor: caller.User, Action: "grant", Detail: grant})
	})
}

func (s *Namespaces) Revoke(ctx context.Context, caller access.Caller, in models.GrantPath) error {
	if err := s.check(ctx, caller, in.Namespace, access.Admin); err != nil {
		return err
	}
	return s.store.Tx(ctx, func(tx *repositories.Tx) error {
		removed, err := tx.DeleteGrant(ctx, schemas.DeleteGrantParams{Prefix: in.Namespace, Principal: in.Principal})
		if err != nil {
			return err
		}
		if removed == 0 {
			return problem.NotFound("%s has no grant on %s", in.Principal, in.Namespace)
		}
		return tx.Emit(ctx, domain.Event{Actor: caller.User, Action: "grant", Detail: access.Grant{Prefix: in.Namespace, Principal: in.Principal}})
	})
}

func (s *Namespaces) Policy(ctx context.Context, caller access.Caller, in models.NamespacePath) (models.Policy, error) {
	if err := s.check(ctx, caller, in.Namespace, access.Write); err != nil {
		return models.Policy{}, err
	}
	return s.policy(ctx, in.Namespace)
}

func (s *Namespaces) SetPolicy(ctx context.Context, caller access.Caller, in models.PolicyInput) (models.Policy, error) {
	if err := s.check(ctx, caller, in.Namespace, access.Admin); err != nil {
		return models.Policy{}, err
	}
	policy := models.Policy{Prefix: in.Namespace, Review: in.Body.Review}
	return policy, s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := tx.SetPolicy(ctx, schemas.SetPolicyParams(policy)); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Actor: caller.User, Action: "policy", Detail: policy})
	})
}
