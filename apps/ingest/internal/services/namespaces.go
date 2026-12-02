package services

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/models"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/repositories"
)

const (
	Manual    = "manual"
	Automatic = "auto"
)

type Namespaces struct {
	*base
}

func (s *Namespaces) check(ctx context.Context, caller domain.Caller, namespace string, need domain.Role) error {
	if err := domain.CheckNamespace(namespace); err != nil {
		return Invalid(err)
	}
	return s.require(ctx, caller, namespace, need)
}

func (s *Namespaces) policy(ctx context.Context, path string) (models.Policy, error) {
	found, err := s.store.Policy(ctx, domain.Path(path))
	if repositories.Missing(err) {
		return models.Policy{Review: Manual}, nil
	}
	return models.Policy(found), err
}

func (s *Namespaces) Grants(ctx context.Context, caller domain.Caller, in models.NamespacePath) (models.Grants, error) {
	if err := s.check(ctx, caller, in.Namespace, domain.Admin); err != nil {
		return models.Grants{}, err
	}
	rows, err := s.store.GrantsAround(ctx, in.Namespace)
	list := models.Grants{Grants: make([]domain.Grant, len(rows))}
	for i, g := range rows {
		list.Grants[i] = domain.Grant(g)
	}
	return list, err
}

func (s *Namespaces) Grant(ctx context.Context, caller domain.Caller, in models.GrantInput) error {
	grant := domain.Grant{Prefix: in.Namespace, Principal: in.Principal, Role: in.Body.Role}
	if err := domain.CheckPrincipal(grant.Principal); err != nil {
		return Invalid(err)
	}
	if err := s.check(ctx, caller, grant.Prefix, domain.Admin); err != nil {
		return err
	}
	return s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := tx.SetGrant(ctx, grant.Prefix, grant.Principal, grant.Role); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Actor: caller.User, Action: "grant", Detail: grant})
	})
}

func (s *Namespaces) Revoke(ctx context.Context, caller domain.Caller, in models.GrantPath) error {
	if err := s.check(ctx, caller, in.Namespace, domain.Admin); err != nil {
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
		return tx.Emit(ctx, domain.Event{Actor: caller.User, Action: "grant", Detail: domain.Grant{Prefix: in.Namespace, Principal: in.Principal}})
	})
}

func (s *Namespaces) Policy(ctx context.Context, caller domain.Caller, in models.NamespacePath) (models.Policy, error) {
	if err := s.check(ctx, caller, in.Namespace, domain.Write); err != nil {
		return models.Policy{}, err
	}
	return s.policy(ctx, in.Namespace)
}

func (s *Namespaces) SetPolicy(ctx context.Context, caller domain.Caller, in models.PolicyInput) (models.Policy, error) {
	if err := s.check(ctx, caller, in.Namespace, domain.Admin); err != nil {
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
