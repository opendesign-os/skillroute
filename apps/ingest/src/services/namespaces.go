package services

import (
	"context"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/events"
	domain "github.com/opendesign-os/skillroute/apps/ingest/src/domain/services"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/database"
	"github.com/opendesign-os/skillroute/apps/ingest/src/models"
	"github.com/opendesign-os/skillroute/apps/ingest/src/repositories"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
)

const (
	Manual    = "manual"
	Automatic = "auto"
)

type Namespaces struct {
	*base
}

func (s *Namespaces) check(ctx context.Context, caller entities.Caller, namespace string, need value_objects.Role) error {
	if err := value_objects.CheckNamespace(namespace); err != nil {
		return Invalid(err)
	}
	return s.require(ctx, caller, namespace, need)
}

func (s *Namespaces) policy(ctx context.Context, path string) (schemas.Policy, error) {
	found, err := s.store.Policy(ctx, value_objects.Path(path))
	if database.Missing(err) {
		return schemas.Policy{Review: Manual}, nil
	}
	return schemas.Policy(found), err
}

func (s *Namespaces) Grants(ctx context.Context, caller entities.Caller, namespace string) (schemas.Grants, error) {
	if err := s.check(ctx, caller, namespace, value_objects.Admin); err != nil {
		return schemas.Grants{}, err
	}
	rows, err := s.store.GrantsAround(ctx, namespace)
	list := schemas.Grants{Grants: make([]value_objects.Grant, len(rows))}
	for i, g := range rows {
		list.Grants[i] = value_objects.Grant(g)
	}
	return list, err
}

func (s *Namespaces) Grant(ctx context.Context, caller entities.Caller, grant value_objects.Grant) error {
	if err := domain.CheckPrincipal(grant.Principal); err != nil {
		return Invalid(err)
	}
	if err := s.check(ctx, caller, grant.Prefix, value_objects.Admin); err != nil {
		return err
	}
	return s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := tx.SetGrant(ctx, models.Grant(grant)); err != nil {
			return err
		}
		return tx.Emit(ctx, events.Event{Actor: caller.User, Action: "grant", Detail: grant})
	})
}

func (s *Namespaces) Revoke(ctx context.Context, caller entities.Caller, namespace, principal string) error {
	if err := s.check(ctx, caller, namespace, value_objects.Admin); err != nil {
		return err
	}
	return s.store.Tx(ctx, func(tx *repositories.Tx) error {
		removed, err := tx.DeleteGrant(ctx, namespace, principal)
		if err != nil {
			return err
		}
		if !removed {
			return missing("%s 在 %s 上没有授权", principal, namespace)
		}
		return tx.Emit(ctx, events.Event{Actor: caller.User, Action: "grant", Detail: value_objects.Grant{Prefix: namespace, Principal: principal}})
	})
}

func (s *Namespaces) Policy(ctx context.Context, caller entities.Caller, namespace string) (schemas.Policy, error) {
	if err := s.check(ctx, caller, namespace, value_objects.Write); err != nil {
		return schemas.Policy{}, err
	}
	return s.policy(ctx, namespace)
}

func (s *Namespaces) SetPolicy(ctx context.Context, caller entities.Caller, namespace, review string) (schemas.Policy, error) {
	if err := s.check(ctx, caller, namespace, value_objects.Admin); err != nil {
		return schemas.Policy{}, err
	}
	policy := schemas.Policy{Prefix: namespace, Review: review}
	return policy, s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := tx.SetPolicy(ctx, models.Policy(policy)); err != nil {
			return err
		}
		return tx.Emit(ctx, events.Event{Actor: caller.User, Action: "policy", Detail: policy})
	})
}
