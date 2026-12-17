package services

import (
	"cmp"
	"context"
	"slices"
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

var wildcards = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func (s *Services) member(row schemas.Member, account *models.Account) models.Member {
	return models.Member{ID: row.ID, NodeID: row.NodeID, AccountID: text(row.AccountID), Account: account, Email: row.Email, Path: row.Path, Type: row.Type, Status: row.Status, Source: row.Source, CreatedAt: row.CreatedAt}
}

func (s *Services) expand(ctx context.Context, row schemas.Member) (models.Member, error) {
	if row.AccountID == "" {
		return s.member(row, nil), nil
	}
	found, err := s.account(ctx, string(row.AccountID))
	if err != nil {
		return models.Member{}, err
	}
	return s.member(row, &models.Account{ID: found.ID, Email: found.Email, Name: found.Name, Username: found.Username}), nil
}

func (s *Services) seat(id int64, location string) (domain.Node, error) {
	node, ok := s.Tree().Node(id)
	switch {
	case id == 0:
		return domain.Node{}, invalid(location, nil, "required")
	case !ok:
		return domain.Node{}, invalid(location, id, "node %d does not exist", id)
	case domain.Depth(node.Path) < 2:
		return domain.Node{}, invalid(location, id, "members sit in a tenant or the nodes below it")
	case node.Personal():
		return domain.Node{}, problem.Conflict("Personal spaces take no members")
	case node.Status != domain.Active:
		return domain.Node{}, problem.Conflict("Node %s is archived", s.Tree().Address(node.ID))
	}
	return node, nil
}

func (s *Services) occupant(ctx context.Context, caller domain.Caller, id string, permissions ...string) (schemas.Member, error) {
	missing := problem.NotFound("Member %s not found", id)
	row, err := s.store.Queries().GetMember(ctx, id)
	if err != nil {
		return schemas.Member{}, absent(err, missing)
	}
	return row, s.see(ctx, caller, s.target(row), missing, permissions...)
}

func (s *Services) ListMembers(ctx context.Context, caller domain.Caller, query models.MemberQuery) (models.Members, error) {
	branch := domain.Root
	switch {
	case query.NodeID != 0:
		node, ok := s.Tree().Node(query.NodeID)
		if !ok {
			return models.Members{}, invalid("query.node_id", query.NodeID, "node %d does not exist", query.NodeID)
		}
		branch = node.Path
	case caller.Tenant != 0:
		branch = s.Path(caller.Tenant)
	}
	decision, err := s.Decide(ctx, caller, domain.MembersRead)
	if err != nil {
		return models.Members{}, err
	}
	members := decision.Allow.Members
	if decision.Allow.Self != "" {
		members = append(slices.Clone(members), decision.Allow.Self)
	}
	rows, err := s.store.Queries().ListMembers(ctx, schemas.ListMembersParams{
		Branch:     branch,
		Everything: decision.Platform || decision.Allow.All,
		Nodes:      decision.Allow.Nodes,
		Chains:     decision.Allow.Chains,
		Members:    members,
		Status:     query.Status,
		Type:       query.Type,
		Search:     wildcards.Replace(query.Q),
		After:      query.After,
		Count:      query.Limit,
	})
	if err != nil {
		return models.Members{}, err
	}
	var result models.Members
	for _, row := range rows {
		var account *models.Account
		if row.Member.AccountID != "" {
			account = &models.Account{ID: string(row.Member.AccountID), Email: row.Address, Name: row.Name, Username: row.Username}
		}
		result.Members = append(result.Members, s.member(row.Member, account))
	}
	if len(rows) == int(query.Limit) {
		result.Next = rows[len(rows)-1].Member.ID
	}
	return result, nil
}

func (s *Services) GetMember(ctx context.Context, caller domain.Caller, input models.MemberPath) (models.Member, error) {
	row, err := s.occupant(ctx, caller, input.Member, domain.MembersRead)
	if err != nil {
		return models.Member{}, err
	}
	return s.expand(ctx, row)
}

func (s *Services) InviteMember(ctx context.Context, caller domain.Caller, input models.InviteInput) (models.Member, error) {
	draft := input.Body
	email := strings.ToLower(strings.TrimSpace(draft.Email))
	node, err := s.seat(cmp.Or(draft.NodeID, caller.Tenant), "body.node_id")
	if err != nil {
		return models.Member{}, err
	}
	tenant := s.tenant(node.Path)
	record := Record{Action: "iam.members.invite", Node: tenant, Object: reference(domain.TypeNode, node.ID), Event: true}
	if err := s.authorize(ctx, caller, domain.MembersWrite, s.Node(node.ID), record); err != nil {
		return models.Member{}, err
	}
	groups, err := s.joinable(ctx, caller, draft.GroupIDs, tenant, record)
	if err != nil {
		return models.Member{}, err
	}
	id := uuid.New().String()
	var row schemas.Member
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		var err error
		if row, err = queries.CreateMember(ctx, schemas.CreateMemberParams{ID: id, TenantID: tenant, NodeID: node.ID, Email: email, Path: id, Type: cmp.Or(draft.Type, "member"), Status: domain.Invited}); err != nil {
			return err
		}
		record.Object, record.Details = domain.Reference{Type: domain.TypeMember, ID: id}, change{After: s.member(row, nil)}
		records := []Record{record}
		for _, group := range groups {
			if err := queries.AddMembership(ctx, schemas.AddMembershipParams{GroupID: group.ID, MemberID: id}); err != nil {
				return err
			}
			records = append(records, Record{Action: "iam.memberships.create", Node: tenant, Object: reference(domain.TypeGroup, group.ID), Details: models.Membership{GroupID: group.ID, MemberID: id, Source: "manual", Email: email}, Event: true})
		}
		return Write(ctx, queries, caller, records...)
	})
	if postgres.Duplicate(err) {
		return models.Member{}, problem.Conflict("A member with email %s already exists in the tenant", email)
	}
	if err != nil {
		return models.Member{}, err
	}
	s.changed(ctx)
	return s.member(row, nil), nil
}

func (s *Services) UpdateMember(ctx context.Context, caller domain.Caller, input models.UpdateMemberInput) (models.Member, error) {
	row, err := s.occupant(ctx, caller, input.Member, domain.MembersRead, domain.MembersWrite)
	if err != nil {
		return models.Member{}, err
	}
	record := Record{Action: "iam.members.update", Node: row.TenantID, Object: domain.Reference{Type: domain.TypeMember, ID: row.ID}, Event: true}
	if err := s.authorize(ctx, caller, domain.MembersWrite, s.target(row), record); err != nil {
		return models.Member{}, err
	}
	edit := input.Body
	after := row
	if edit.NodeID != nil && *edit.NodeID != row.NodeID {
		node, err := s.seat(*edit.NodeID, "body.node_id")
		if err != nil {
			return models.Member{}, err
		}
		if s.tenant(node.Path) != row.TenantID {
			return models.Member{}, problem.Conflict("Members move only inside their tenant")
		}
		if err := s.authorize(ctx, caller, domain.MembersWrite, s.Node(node.ID), record); err != nil {
			return models.Member{}, err
		}
		after.NodeID = node.ID
	}
	if edit.Type != nil {
		after.Type = *edit.Type
	}
	if edit.Status != nil {
		after.Status = *edit.Status
	}
	chain, err := s.manager(ctx, row, edit.ManagerID)
	if err != nil {
		return models.Member{}, err
	}
	var updated schemas.Member
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		if _, err := queries.UpdateMember(ctx, schemas.UpdateMemberParams{NodeID: after.NodeID, Type: after.Type, Status: after.Status, ID: row.ID}); err != nil {
			return err
		}
		if chain != nil {
			if err := queries.MoveChains(ctx, schemas.MoveChainsParams{Target: *chain, Source: row.Path, TenantID: row.TenantID}); err != nil {
				return err
			}
		}
		records := []Record{record}
		if after.Status == domain.Inactive && row.Status != domain.Inactive {
			revoked, err := queries.RevokeMemberKeys(ctx, zeronull.Text(row.ID))
			if err != nil {
				return err
			}
			for _, key := range revoked {
				records = append(records, Record{Action: "iam.keys.revoke", Node: row.TenantID, Object: reference(domain.TypeKey, key), Event: true})
			}
		}
		var err error
		if updated, err = queries.GetMember(ctx, row.ID); err != nil {
			return err
		}
		records[0].Details = change{Before: s.member(row, nil), After: s.member(updated, nil)}
		return Write(ctx, queries, caller, records...)
	})
	if err != nil {
		return models.Member{}, err
	}
	s.changed(ctx)
	return s.expand(ctx, updated)
}

func (s *Services) manager(ctx context.Context, row schemas.Member, id *string) (*string, error) {
	if id == nil {
		return nil, nil
	}
	chain := ""
	if *id != "" {
		missing := invalid("body.manager_id", *id, "member %s does not exist in this tenant", *id)
		if _, err := uuid.Parse(*id); err != nil {
			return nil, missing
		}
		found, err := s.store.Queries().GetMember(ctx, *id)
		if err != nil {
			return nil, absent(err, missing)
		}
		if found.TenantID != row.TenantID {
			return nil, missing
		}
		if domain.Below(found.Path, row.Path) {
			return nil, problem.Conflict("A manager cannot be the member or one of their reports")
		}
		chain = found.Path
	}
	if chain == domain.Head(row.Path, domain.Depth(row.Path)-1) {
		return nil, nil
	}
	return &chain, nil
}

func (s *Services) DeleteMember(ctx context.Context, caller domain.Caller, input models.MemberPath) error {
	row, err := s.occupant(ctx, caller, input.Member, domain.MembersRead, domain.MembersWrite)
	if err != nil {
		return err
	}
	record := Record{Action: "iam.members.delete", Node: row.TenantID, Object: domain.Reference{Type: domain.TypeMember, ID: row.ID}, Details: change{Before: s.member(row, nil)}, Event: true}
	if err := s.authorize(ctx, caller, domain.MembersWrite, s.target(row), record); err != nil {
		return err
	}
	if row.Status != domain.Invited {
		return problem.Conflict("Only invitations are deleted; deactivate members instead")
	}
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		if err := queries.DeleteMember(ctx, row.ID); err != nil {
			return err
		}
		return Write(ctx, queries, caller, record)
	})
	if err != nil {
		return err
	}
	s.changed(ctx)
	return nil
}
