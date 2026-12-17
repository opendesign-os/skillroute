package services

import (
	"context"
	"errors"
	"strconv"

	"github.com/jackc/pgx/v5"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
)

func (s *Services) written(decision domain.Decision) []string {
	tree := s.Tree()
	var scopes []string
	if decision.Platform || decision.Allow.All {
		scopes = append(scopes, domain.TypeNode+":"+domain.Everyone)
	} else {
		for _, path := range decision.Allow.Nodes {
			if node, ok := tree.At(path); ok && !decision.Deny.Covers(domain.Target{Path: path}) {
				scopes = append(scopes, domain.TypeNode+":"+tree.Address(node.ID))
			}
		}
		if len(decision.Allow.Chains) > 0 {
			scopes = append(scopes, domain.TypeRelative+":"+domain.TypeMember)
		}
		for _, member := range decision.Allow.Members {
			scopes = append(scopes, domain.TypeMember+":"+member)
		}
		for _, item := range decision.Allow.Resources {
			if !decision.Deny.Covers(domain.Target{Path: item.Path, Type: item.Type, ID: item.ID}) {
				scopes = append(scopes, item.Type+":"+item.ID)
			}
		}
	}
	if decision.Allow.Self != "" {
		scopes = append(scopes, domain.TypeRelative+":"+domain.Self)
	}
	return scopes
}

func (s *Services) Me(ctx context.Context, caller domain.Caller) (models.Me, error) {
	queries := s.store.Queries()
	me := models.Me{Client: caller.Client, Scopes: caller.Scopes}
	if caller.Account != "" {
		found, err := s.account(ctx, caller.Account)
		if err != nil {
			return models.Me{}, err
		}
		me.Account = &models.Account{ID: found.ID, Email: found.Email, Name: found.Name, Username: found.Username}
	}
	if node, ok := s.Tree().Node(caller.Tenant); ok && caller.Tenant != 0 {
		tenant := s.node(node)
		me.Tenant = &tenant
	}
	if caller.Member != nil {
		row, err := queries.GetMember(ctx, caller.Member.ID)
		if err != nil {
			return models.Me{}, err
		}
		member := s.member(row, nil)
		me.Member = &member
	}
	ids := make([]int64, 0, len(caller.Groups))
	for _, group := range caller.Groups {
		if id, err := strconv.ParseInt(group, 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	if len(ids) > 0 {
		rows, err := queries.GetGroups(ctx, ids)
		if err != nil {
			return models.Me{}, err
		}
		me.Groups = mapped(rows, func(row schemas.Group) models.Group { return s.group(row, 0) })
	}
	if caller.Key != nil {
		row, err := queries.GetKey(ctx, caller.Key.ID)
		if err != nil {
			return models.Me{}, err
		}
		key := s.key(row)
		me.Key = &key
	}
	if caller.Actor != nil && caller.Member != nil {
		impersonation := models.Impersonation{MemberID: caller.Member.ID, ActorID: caller.Actor.ID}
		row, err := queries.LatestImpersonation(ctx, schemas.LatestImpersonationParams{MemberID: caller.Member.ID, ActorID: caller.Actor.ID})
		switch {
		case err == nil:
			impersonation = s.impersonation(row)
		case !errors.Is(err, pgx.ErrNoRows):
			return models.Me{}, err
		}
		actor, err := s.account(ctx, caller.Actor.AccountID)
		if err != nil {
			return models.Me{}, err
		}
		impersonation.Actor = &models.Account{ID: actor.ID, Email: actor.Email, Name: actor.Name, Username: actor.Username}
		me.Impersonation = &impersonation
	}
	for _, permission := range s.registry.Permissions {
		decision, err := s.Decide(ctx, caller, permission.Name)
		if err != nil {
			return models.Me{}, err
		}
		if scopes := s.written(decision); len(scopes) > 0 {
			me.Permissions = append(me.Permissions, models.Entitlement{Permission: permission.Name, Scopes: scopes})
		}
	}
	return me, nil
}
