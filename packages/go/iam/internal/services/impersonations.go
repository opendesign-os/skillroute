package services

import (
	"context"
	"crypto/rand"
	"net/url"
	"slices"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/problem"
)

const (
	typeImpersonation = "impersonation"
	session           = time.Hour
)

func (s *Services) impersonation(row schemas.Impersonation) models.Impersonation {
	return models.Impersonation{ID: row.ID, MemberID: row.MemberID, ActorID: row.ActorID, CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt, EndsAt: row.CreatedAt.Add(session)}
}

func (s *Services) elevated(ctx context.Context, row schemas.Member) (bool, error) {
	member := person(row)
	groups, err := s.groups(ctx, member)
	if err != nil {
		return false, err
	}
	bindings, err := s.bindings(ctx, s.Subject(member, groups), "")
	return slices.ContainsFunc(bindings, func(binding domain.Binding) bool {
		return binding.Path == domain.Root && binding.Effect != domain.Deny && binding.Principal.Type != domain.TypeNode
	}), err
}

func (s *Services) Impersonate(ctx context.Context, caller domain.Caller, input models.ImpersonationInput) (models.Impersonation, error) {
	if err := s.human(caller); err != nil {
		return models.Impersonation{}, err
	}
	missing := problem.NotFound("Member %s not found", input.Body.MemberID)
	target, err := s.store.Queries().GetMember(ctx, input.Body.MemberID)
	if err != nil {
		return models.Impersonation{}, absent(err, missing)
	}
	record := Record{Action: "iam.impersonations.create", Node: target.TenantID, Object: domain.Reference{Type: domain.TypeMember, ID: target.ID}}
	if err := s.require(ctx, caller, domain.Impersonate, s.Node(root), record); err != nil {
		return models.Impersonation{}, err
	}
	switch {
	case target.Status != domain.Active || target.AccountID == "":
		return models.Impersonation{}, problem.Conflict("Only active members who signed in are impersonated")
	case string(target.AccountID) == caller.Account:
		return models.Impersonation{}, problem.Conflict("Members do not impersonate themselves")
	}
	elevated, err := s.elevated(ctx, target)
	if err != nil {
		return models.Impersonation{}, err
	}
	if elevated {
		return models.Impersonation{}, problem.Conflict("Members with platform bindings are not impersonated")
	}
	secret := rand.Text()
	var row schemas.Impersonation
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		var err error
		if row, err = queries.CreateImpersonation(ctx, schemas.CreateImpersonationParams{ID: uuid.New().String(), Digest: domain.Hash(secret), MemberID: target.ID, ActorID: caller.Member.ID, ExpiresAt: time.Now().Add(time.Minute)}); err != nil {
			return err
		}
		record.Object, record.Details = domain.Reference{Type: typeImpersonation, ID: row.ID}, change{After: s.impersonation(row)}
		return Write(ctx, queries, caller, record)
	})
	if err != nil {
		return models.Impersonation{}, err
	}
	result := s.impersonation(row)
	result.URL = s.issuer + "/impersonate?grant=" + url.QueryEscape(secret)
	return result, nil
}

func (s *Services) EndImpersonation(ctx context.Context, caller domain.Caller, input models.ImpersonationPath) error {
	missing := problem.NotFound("Impersonation %s not found", input.Impersonation)
	row, err := s.store.Queries().GetImpersonation(ctx, input.Impersonation)
	if err != nil {
		return absent(err, missing)
	}
	actor := caller.MemberID()
	if caller.Actor != nil {
		actor = caller.Actor.ID
	}
	if actor != row.ActorID {
		return missing
	}
	target, err := s.store.Queries().GetMember(ctx, row.MemberID)
	if err != nil {
		return err
	}
	return s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		if err := queries.DeleteImpersonation(ctx, row.ID); err != nil {
			return err
		}
		return Write(ctx, queries, caller, Record{Action: "iam.impersonations.end", Node: target.TenantID, Object: domain.Reference{Type: typeImpersonation, ID: row.ID}, Details: change{Before: s.impersonation(row)}})
	})
}
