package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
)

const install int64 = 0x696e7374616c6c

func (s *Services) Install(ctx context.Context) error {
	if err := s.Publish(ctx); err != nil {
		return fmt.Errorf("publish registry: %w", err)
	}
	connection, err := s.store.Acquire(ctx)
	if err != nil {
		return err
	}
	queries := schemas.New(connection)
	locked, err := queries.TryLock(ctx, install)
	if err != nil || !locked {
		connection.Release()
		return err
	}
	release := func() { _ = connection.Hijack().Close(context.WithoutCancel(ctx)) }
	installation, err := queries.GetInstallation(ctx)
	if err != nil || installation.TenantID != 0 {
		release()
		return err
	}
	token := rand.Text()
	if err := queries.SetInstallation(ctx, domain.Hash(token)); err != nil {
		release()
		return err
	}
	s.log.Warn("no tenant exists yet: create the first tenant with this installation token; a restart replaces it until then", "token", token)
	go func() {
		<-ctx.Done()
		release()
	}()
	return nil
}

func (s *Services) Maintain(ctx context.Context) error {
	expired := false
	err := s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		bindings, err := queries.DeleteExpiredBindings(ctx)
		if err != nil {
			return err
		}
		invitations, err := queries.ExpireInvitations(ctx)
		if err != nil {
			return err
		}
		requests, err := queries.ExpireRequests(ctx)
		if err != nil {
			return err
		}
		records := make([]Record, 0, len(bindings)+len(invitations)+len(requests))
		for _, binding := range bindings {
			records = append(records, Record{Action: "iam.bindings.expire", Node: binding.NodeID, Object: reference(typeBinding, binding.ID), Details: change{Before: s.binding(binding, false)}, Event: true})
		}
		for _, invitation := range invitations {
			records = append(records, Record{Action: "iam.members.expire", Node: invitation.TenantID, Object: domain.Reference{Type: domain.TypeMember, ID: invitation.ID}, Details: map[string]string{"email": invitation.Email}, Event: true})
		}
		for _, request := range requests {
			records = append(records, Record{Action: "iam.requests.expire", Node: request.NodeID, Object: reference(typeRequest, request.ID), Details: change{After: s.request(request)}, Event: true})
		}
		if expired = len(records) > 0; !expired {
			return nil
		}
		return Write(ctx, queries, domain.Caller{}, records...)
	})
	if err != nil {
		return err
	}
	queries := s.store.Queries()
	if err := queries.MaintainAudits(ctx); err != nil {
		return err
	}
	if err := queries.PruneOutbox(ctx); err != nil {
		return err
	}
	if err := queries.PruneImpersonations(ctx); err != nil {
		return err
	}
	if expired {
		s.changed(ctx)
	}
	return nil
}

func (s *Services) Recover(ctx context.Context, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	account, err := s.store.Queries().FindAccount(ctx, email)
	if err != nil {
		return absent(err, fmt.Errorf("no account has the email %s; sign up with it first", email))
	}
	system, err := s.System(ctx)
	if err != nil {
		return err
	}
	if system == 0 {
		return errors.New("no system tenant exists yet: create the first tenant with the installation token from the server log")
	}
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		var records []Record
		member, err := queries.FindMember(ctx, schemas.FindMemberParams{TenantID: system, AccountID: account.ID})
		if errors.Is(err, pgx.ErrNoRows) {
			member, records, err = s.admit(ctx, queries, system, account.ID, email)
		}
		if err != nil {
			return err
		}
		if member.Status != domain.Active {
			before := member
			if member, err = queries.UpdateMember(ctx, schemas.UpdateMemberParams{NodeID: member.NodeID, Type: member.Type, Status: domain.Active, ID: member.ID}); err != nil {
				return err
			}
			records = append(records, Record{Action: "iam.members.update", Node: system, Object: domain.Reference{Type: domain.TypeMember, ID: member.ID}, Details: change{Before: s.member(before, nil), After: s.member(member, nil)}, Event: true})
		}
		_, bound, err := s.put(ctx, queries, grant{row: schemas.Binding{NodeID: root, PrincipalType: domain.TypeMember, PrincipalID: member.ID, RoleType: domain.TypePreset, RoleID: domain.PlatformAdmin, ScopeType: domain.TypeNode, ScopeID: domain.Root, Effect: domain.Allow}})
		if err != nil {
			return err
		}
		return Write(ctx, queries, domain.Caller{}, append(records, bound)...)
	})
	if err != nil {
		return err
	}
	s.changed(ctx)
	return nil
}

func (s *Services) admit(ctx context.Context, queries *schemas.Queries, tenant int64, account, email string) (schemas.Member, []Record, error) {
	found, err := queries.MatchMember(ctx, schemas.MatchMemberParams{TenantID: tenant, Email: email})
	switch {
	case err == nil && found.AccountID != "":
		return schemas.Member{}, nil, fmt.Errorf("the member with email %s in the system tenant belongs to another account", email)
	case err == nil:
		linked, err := queries.LinkMember(ctx, schemas.LinkMemberParams{AccountID: account, ID: found.ID})
		return linked, []Record{{Action: "iam.members.join", Node: tenant, Object: domain.Reference{Type: domain.TypeMember, ID: found.ID}, Details: change{Before: s.member(found, nil), After: s.member(linked, nil)}, Event: true}}, err
	case !errors.Is(err, pgx.ErrNoRows):
		return schemas.Member{}, nil, err
	}
	id := uuid.New().String()
	created, err := queries.CreateMember(ctx, schemas.CreateMemberParams{ID: id, TenantID: tenant, NodeID: tenant, AccountID: zeronull.Text(account), Email: email, Path: id, Type: "member", Status: domain.Active})
	return created, []Record{{Action: "iam.members.create", Node: tenant, Object: domain.Reference{Type: domain.TypeMember, ID: id}, Details: change{After: s.member(created, nil)}, Event: true}}, err
}
