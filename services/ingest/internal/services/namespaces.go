package services

import (
	"context"
	"slices"

	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

const (
	Manual    = "manual"
	Automatic = "auto"
)

type Namespaces struct {
	*base
}

func (s *Namespaces) check(ctx context.Context, caller access.Caller, namespace string, need access.Role) error {
	if err := skill.CheckNamespace(namespace); err != nil {
		return Invalid(err)
	}
	return s.require(ctx, caller, namespace, need)
}

func (s *Namespaces) policy(ctx context.Context, path string) (models.Policy, error) {
	found, err := s.store.Policy(ctx, skill.Path(path))
	if postgres.Missing(err) {
		return models.Policy{Review: Manual}, nil
	}
	return models.Policy(found), err
}

func (s *Namespaces) List(ctx context.Context, caller access.Caller) (models.Namespaces, error) {
	grants, err := s.grants(ctx, caller)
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
	list := models.Namespaces{Namespaces: make([]models.Namespace, len(counts))}
	for i, c := range counts {
		policy, err := s.policy(ctx, c.Prefix)
		if err != nil {
			return models.Namespaces{}, err
		}
		list.Namespaces[i] = models.Namespace{Prefix: c.Prefix, Role: caller.RoleOf(c.Prefix, grants).String(), Skills: c.Skills, Grants: c.Grants, Review: policy.Review, Inherited: policy.Prefix != c.Prefix}
	}
	return list, nil
}

func (s *Namespaces) Grants(ctx context.Context, caller access.Caller, in models.NamespacePath) (models.Grants, error) {
	if err := s.check(ctx, caller, in.Namespace, access.Admin); err != nil {
		return models.Grants{}, err
	}
	rows, err := s.store.GrantsAround(ctx, in.Namespace)
	list := models.Grants{Grants: make([]access.Grant, len(rows))}
	for i, g := range rows {
		list.Grants[i] = access.Grant(g)
	}
	return list, err
}

func (s *Namespaces) Grant(ctx context.Context, caller access.Caller, in models.GrantInput) error {
	grant := access.Grant{Prefix: in.Namespace, Principal: in.Principal, Role: in.Body.Role}
	if err := skill.CheckPrincipal(grant.Principal); err != nil {
		return Invalid(err)
	}
	if err := s.check(ctx, caller, grant.Prefix, access.Admin); err != nil {
		return err
	}
	return s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := tx.SetGrant(ctx, grant.Prefix, grant.Principal, grant.Role); err != nil {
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
		removed, err := tx.DeleteGrant(ctx, in.Namespace, in.Principal)
		if err != nil {
			return err
		}
		if removed == 0 {
			return missing("%s 在 %s 上没有授权", in.Principal, in.Namespace)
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
		if err := tx.SetPolicy(ctx, policy.Prefix, policy.Review); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Actor: caller.User, Action: "policy", Detail: policy})
	})
}
