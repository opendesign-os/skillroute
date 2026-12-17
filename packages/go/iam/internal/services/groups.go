package services

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/problem"
)

func (s *Services) group(row schemas.Group, size int64) models.Group {
	return models.Group{ID: row.ID, NodeID: row.NodeID, Slug: row.Slug, Name: row.Name, Source: row.Source, Size: size}
}

func (s *Services) container(id int64, location string) (domain.Node, error) {
	node, ok := s.Tree().Node(id)
	switch {
	case id == 0:
		return domain.Node{}, invalid(location, nil, "required")
	case !ok:
		return domain.Node{}, invalid(location, id, "node %d does not exist", id)
	case domain.Depth(node.Path) > 2:
		return domain.Node{}, invalid(location, id, "node %d is neither a tenant nor the platform", id)
	}
	return node, nil
}

func (s *Services) team(ctx context.Context, caller domain.Caller, id int64, permissions ...string) (schemas.Group, error) {
	missing := problem.NotFound("Group %d not found", id)
	row, err := s.store.Queries().GetGroup(ctx, id)
	if err != nil {
		return schemas.Group{}, absent(err, missing)
	}
	return row, s.see(ctx, caller, s.Node(row.NodeID), missing, permissions...)
}

func (s *Services) delegate(ctx context.Context, caller domain.Caller, group schemas.Group, record Record) error {
	if err := s.authorize(ctx, caller, domain.GroupsWrite, s.Node(group.NodeID), record); err != nil {
		return err
	}
	rows, err := s.store.Queries().PrincipalBindings(ctx, schemas.PrincipalBindingsParams{PrincipalType: domain.TypeGroup, PrincipalID: FormatID(group.ID)})
	if err != nil {
		return err
	}
	for _, row := range rows {
		if err := s.permit(ctx, caller, s.stored(row.Binding, row.Path, row.Permissions), record); err != nil {
			return err
		}
	}
	return nil
}

func (s *Services) joinable(ctx context.Context, caller domain.Caller, ids []int64, tenant int64, record Record) ([]schemas.Group, error) {
	var groups []schemas.Group
	for index, id := range ids {
		group, err := s.store.Queries().GetGroup(ctx, id)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		if err != nil || group.NodeID != tenant {
			return nil, invalid(fmt.Sprintf("body.group_ids[%d]", index), id, "group %d does not exist in this tenant", id)
		}
		if err := s.delegate(ctx, caller, group, record); err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	return groups, nil
}

func (s *Services) ListGroups(ctx context.Context, caller domain.Caller, query models.GroupQuery) (models.Groups, error) {
	node, err := s.container(cmp.Or(query.NodeID, caller.Tenant), "query.node_id")
	if err != nil {
		return models.Groups{}, err
	}
	if err := s.require(ctx, caller, domain.GroupsRead, s.Node(node.ID), Record{}); err != nil {
		return models.Groups{}, err
	}
	rows, err := s.store.Queries().ListGroups(ctx, node.ID)
	if err != nil {
		return models.Groups{}, err
	}
	var result models.Groups
	for _, row := range rows {
		result.Groups = append(result.Groups, s.group(row.Group, row.Size))
	}
	return result, nil
}

func (s *Services) CreateGroup(ctx context.Context, caller domain.Caller, input models.GroupInput) (models.Group, error) {
	draft := input.Body
	node, err := s.container(cmp.Or(draft.NodeID, caller.Tenant), "body.node_id")
	if err != nil {
		return models.Group{}, err
	}
	record := Record{Action: "iam.groups.create", Node: node.ID, Object: reference(domain.TypeNode, node.ID), Event: true}
	if err := s.authorize(ctx, caller, domain.GroupsWrite, s.Node(node.ID), record); err != nil {
		return models.Group{}, err
	}
	var row schemas.Group
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		var err error
		if row, err = queries.CreateGroup(ctx, schemas.CreateGroupParams{NodeID: node.ID, Slug: draft.Slug, Name: draft.Name}); err != nil {
			return err
		}
		record.Object, record.Details = reference(domain.TypeGroup, row.ID), change{After: s.group(row, 0)}
		return Write(ctx, queries, caller, record)
	})
	if postgres.Duplicate(err) {
		return models.Group{}, problem.Conflict("Group %s already exists", draft.Slug)
	}
	if err != nil {
		return models.Group{}, err
	}
	return s.group(row, 0), nil
}

func (s *Services) UpdateGroup(ctx context.Context, caller domain.Caller, input models.UpdateGroupInput) (models.Group, error) {
	row, err := s.team(ctx, caller, input.Group, domain.GroupsRead, domain.GroupsWrite)
	if err != nil {
		return models.Group{}, err
	}
	record := Record{Action: "iam.groups.update", Node: row.NodeID, Object: reference(domain.TypeGroup, row.ID), Event: true}
	if err := s.authorize(ctx, caller, domain.GroupsWrite, s.Node(row.NodeID), record); err != nil {
		return models.Group{}, err
	}
	var updated schemas.Group
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		var err error
		if updated, err = queries.UpdateGroup(ctx, schemas.UpdateGroupParams{Name: input.Body.Name, ID: row.ID}); err != nil {
			return err
		}
		record.Details = change{Before: s.group(row, 0), After: s.group(updated, 0)}
		return Write(ctx, queries, caller, record)
	})
	if err != nil {
		return models.Group{}, err
	}
	return s.group(updated, 0), nil
}

func (s *Services) DeleteGroup(ctx context.Context, caller domain.Caller, input models.GroupPath) error {
	row, err := s.team(ctx, caller, input.Group, domain.GroupsRead, domain.GroupsWrite)
	if err != nil {
		return err
	}
	record := Record{Action: "iam.groups.delete", Node: row.NodeID, Object: reference(domain.TypeGroup, row.ID), Details: change{Before: s.group(row, 0)}, Event: true}
	if err := s.delegate(ctx, caller, row, record); err != nil {
		return err
	}
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		removed, err := queries.DeletePrincipalBindings(ctx, schemas.DeletePrincipalBindingsParams{PrincipalType: domain.TypeGroup, PrincipalID: FormatID(row.ID)})
		if err != nil {
			return err
		}
		if err := queries.DeleteGroup(ctx, row.ID); err != nil {
			return err
		}
		return Write(ctx, queries, caller, append([]Record{record}, s.removals(removed)...)...)
	})
	if err != nil {
		return err
	}
	s.changed(ctx)
	return nil
}

func (s *Services) ListMemberships(ctx context.Context, caller domain.Caller, input models.GroupPath) (models.Memberships, error) {
	row, err := s.team(ctx, caller, input.Group, domain.GroupsRead)
	if err != nil {
		return models.Memberships{}, err
	}
	rows, err := s.store.Queries().ListMemberships(ctx, row.ID)
	if err != nil {
		return models.Memberships{}, err
	}
	var result models.Memberships
	for _, membership := range rows {
		result.Memberships = append(result.Memberships, models.Membership{GroupID: membership.GroupID, MemberID: membership.MemberID, Source: membership.Source, Email: membership.Email, Name: membership.Name})
	}
	return result, nil
}

func (s *Services) enrollment(ctx context.Context, caller domain.Caller, input models.MembershipPath, action string) (Record, error) {
	group, err := s.team(ctx, caller, input.Group, domain.GroupsRead, domain.GroupsWrite)
	if err != nil {
		return Record{}, err
	}
	missing := problem.NotFound("Member %s not found", input.Member)
	member, err := s.store.Queries().GetMember(ctx, input.Member)
	if err != nil {
		return Record{}, absent(err, missing)
	}
	if member.TenantID != group.NodeID {
		return Record{}, missing
	}
	record := Record{Action: action, Node: group.NodeID, Object: reference(domain.TypeGroup, group.ID), Details: models.Membership{GroupID: group.ID, MemberID: member.ID, Source: "manual", Email: member.Email}, Event: true}
	return record, s.delegate(ctx, caller, group, record)
}

func (s *Services) AddMembership(ctx context.Context, caller domain.Caller, input models.MembershipPath) error {
	record, err := s.enrollment(ctx, caller, input, "iam.memberships.create")
	if err != nil {
		return err
	}
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		if err := queries.AddMembership(ctx, schemas.AddMembershipParams{GroupID: input.Group, MemberID: input.Member}); err != nil {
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

func (s *Services) RemoveMembership(ctx context.Context, caller domain.Caller, input models.MembershipPath) error {
	record, err := s.enrollment(ctx, caller, input, "iam.memberships.delete")
	if err != nil {
		return err
	}
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		removed, err := queries.RemoveMembership(ctx, schemas.RemoveMembershipParams{GroupID: input.Group, MemberID: input.Member})
		if err != nil {
			return err
		}
		if removed == 0 {
			return problem.NotFound("Member %s is not in group %d", input.Member, input.Group)
		}
		return Write(ctx, queries, caller, record)
	})
	if err != nil {
		return err
	}
	s.changed(ctx)
	return nil
}

func (s *Services) Group(ctx context.Context, id int64) (models.Group, error) {
	row, err := s.store.Queries().GetGroup(ctx, id)
	if err != nil {
		return models.Group{}, absent(err, problem.NotFound("Group %d not found", id))
	}
	return s.group(row, 0), nil
}
