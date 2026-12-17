package services

import (
	"context"
	"errors"
	"strings"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/problem"
)

func (s *Services) Session(ctx context.Context, token string) (models.Account, error) {
	row, err := s.store.Queries().SessionAccount(ctx, token)
	if err != nil {
		return models.Account{}, absent(err, problem.Unauthorized("Sign in to the login service first"))
	}
	if !row.EmailVerified {
		return models.Account{}, problem.Forbidden("Verify your email first")
	}
	return models.Account{ID: row.ID, Email: strings.ToLower(row.Email), Name: row.Name, Username: row.Username}, nil
}

func (s *Services) ListTenants(ctx context.Context, account models.Account) (models.Tenants, error) {
	queries := s.store.Queries()
	installation, err := queries.GetInstallation(ctx)
	if err != nil {
		return models.Tenants{}, err
	}
	rows, err := queries.Entrances(ctx, schemas.EntrancesParams{AccountID: account.ID, Email: account.Email})
	if err != nil {
		return models.Tenants{}, err
	}
	result := models.Tenants{Installed: installation.TenantID != 0}
	for _, row := range rows {
		result.Tenants = append(result.Tenants, models.Tenant{ID: row.TenantID, Slug: row.Slug, Name: row.Name, MemberID: row.ID, Status: row.Status})
	}
	return result, nil
}

func (s *Services) CreateTenant(ctx context.Context, account models.Account, address string, input models.TenantInput) (models.Tenant, error) {
	draft := input.Body
	id := uuid.New().String()
	first := false
	var tenant schemas.CreateNodeRow
	err := s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		installation, err := queries.GetInstallation(ctx)
		if err != nil {
			return err
		}
		if first = installation.TenantID == 0; first && draft.Token == "" {
			return invalid("body.token", nil, "required")
		}
		if tenant, err = queries.CreateNode(ctx, schemas.CreateNodeParams{Type: domain.KindTenant, Slug: draft.Slug, Name: draft.Name, Parent: domain.Root}); err != nil {
			return err
		}
		row, err := queries.CreateMember(ctx, schemas.CreateMemberParams{ID: id, TenantID: tenant.ID, NodeID: tenant.ID, AccountID: zeronull.Text(account.ID), Email: account.Email, Path: id, Type: "member", Status: domain.Active})
		if err != nil {
			return err
		}
		member := person(row)
		caller := domain.Caller{Account: account.ID, Username: account.Username, Tenant: tenant.ID, Member: &member, Address: address}
		records := []Record{
			{Action: "iam.nodes.create", Node: tenant.ID, Object: reference(domain.TypeNode, tenant.ID), Details: change{After: models.Node{ID: tenant.ID, Type: tenant.Type, Slug: tenant.Slug, Name: tenant.Name, Path: tenant.Path, Address: tenant.Slug, Status: tenant.Status}}, Event: true},
			{Action: "iam.members.create", Node: tenant.ID, Object: domain.Reference{Type: domain.TypeMember, ID: id}, Details: change{After: s.member(row, nil)}, Event: true},
		}
		owner := schemas.Binding{NodeID: tenant.ID, PrincipalType: domain.TypeMember, PrincipalID: id, RoleType: domain.TypePreset, ScopeType: domain.TypeNode, ScopeID: FormatID(tenant.ID), Effect: domain.Allow}
		var grants []grant
		for _, slug := range s.registry.Admins() {
			owner.RoleID = slug
			grants = append(grants, grant{row: owner})
		}
		if first {
			if _, err := queries.ClaimInstallation(ctx, schemas.ClaimInstallationParams{TenantID: zeronull.Int8(tenant.ID), Digest: domain.Hash(draft.Token)}); err != nil {
				return absent(err, problem.Forbidden("The installation token is invalid; use the one in the latest server log"))
			}
			owner.NodeID, owner.RoleID, owner.ScopeID = root, domain.PlatformAdmin, domain.Root
			grants = append(grants, grant{row: owner})
		}
		for _, g := range grants {
			_, bound, err := s.put(ctx, queries, g)
			if err != nil {
				return err
			}
			records = append(records, bound)
		}
		return Write(ctx, queries, caller, records...)
	})
	if postgres.Duplicate(err) {
		return models.Tenant{}, problem.Conflict("Slug %s is taken", draft.Slug)
	}
	if err != nil {
		return models.Tenant{}, err
	}
	if first {
		s.system.Store(tenant.ID)
	}
	s.changed(ctx)
	return models.Tenant{ID: tenant.ID, Slug: tenant.Slug, Name: tenant.Name, MemberID: id, Status: domain.Active}, nil
}

func (s *Services) SelectTenant(ctx context.Context, account models.Account, address string, input models.TenantPath) (models.Tenant, error) {
	missing := problem.NotFound("Tenant %d not found", input.Tenant)
	node, ok := s.Tree().Node(input.Tenant)
	if !ok || domain.Depth(node.Path) != 2 || node.Status != domain.Active {
		return models.Tenant{}, missing
	}
	queries := s.store.Queries()
	row, err := queries.FindMember(ctx, schemas.FindMemberParams{TenantID: node.ID, AccountID: account.ID})
	switch {
	case err == nil && row.Status == domain.Active:
		return models.Tenant{ID: node.ID, Slug: node.Slug, Name: node.Name, MemberID: row.ID, Status: row.Status}, nil
	case err == nil:
		return models.Tenant{}, problem.Forbidden("Your membership in this tenant is inactive")
	case !errors.Is(err, pgx.ErrNoRows):
		return models.Tenant{}, err
	}
	if row, err = queries.MatchMember(ctx, schemas.MatchMemberParams{TenantID: node.ID, Email: account.Email}); err != nil {
		return models.Tenant{}, absent(err, missing)
	}
	if row.AccountID != "" || row.Status == domain.Inactive {
		return models.Tenant{}, missing
	}
	var linked schemas.Member
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		var err error
		if linked, err = queries.LinkMember(ctx, schemas.LinkMemberParams{AccountID: account.ID, ID: row.ID}); err != nil {
			return err
		}
		member := person(linked)
		caller := domain.Caller{Account: account.ID, Username: account.Username, Tenant: node.ID, Member: &member, Address: address}
		return Write(ctx, queries, caller, Record{Action: "iam.members.join", Node: node.ID, Object: domain.Reference{Type: domain.TypeMember, ID: row.ID}, Details: change{Before: s.member(row, nil), After: s.member(linked, nil)}, Event: true})
	})
	if err != nil {
		return models.Tenant{}, err
	}
	s.changed(ctx)
	return models.Tenant{ID: node.ID, Slug: node.Slug, Name: node.Name, MemberID: linked.ID, Status: linked.Status}, nil
}
