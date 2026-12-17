package services

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/problem"
)

func (s *Services) role(row schemas.Role) models.Role {
	return models.Role{ID: row.ID, NodeID: row.NodeID, Slug: row.Slug, Name: row.Name, Permissions: row.Permissions}
}

func (s *Services) custom(ctx context.Context, caller domain.Caller, id int64, permissions ...string) (schemas.Role, error) {
	missing := problem.NotFound("Role %d not found", id)
	row, err := s.store.Queries().GetRole(ctx, id)
	if err != nil {
		return schemas.Role{}, absent(err, missing)
	}
	return row, s.see(ctx, caller, s.Node(row.NodeID), missing, permissions...)
}

func (s *Services) compose(ctx context.Context, caller domain.Caller, node int64, names, current []string, record Record) error {
	for index, name := range names {
		if _, ok := s.registry.Permission(name); !ok {
			return invalid(fmt.Sprintf("body.permissions[%d]", index), name, "unknown permission %s", name)
		}
	}
	for _, name := range names {
		if !slices.Contains(current, name) {
			if err := s.require(ctx, caller, name, s.Node(node), record); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Services) ListRoles(ctx context.Context, caller domain.Caller, query models.RoleQuery) (models.Roles, error) {
	node, err := s.container(cmp.Or(query.NodeID, caller.Tenant), "query.node_id")
	if err != nil {
		return models.Roles{}, err
	}
	if err := s.require(ctx, caller, domain.RolesRead, s.Node(node.ID), Record{}); err != nil {
		return models.Roles{}, err
	}
	rows, err := s.store.Queries().ListRoles(ctx, node.ID)
	if err != nil {
		return models.Roles{}, err
	}
	var result models.Roles
	for _, row := range rows {
		result.Roles = append(result.Roles, s.role(row))
	}
	return result, nil
}

func (s *Services) CreateRole(ctx context.Context, caller domain.Caller, input models.RoleInput) (models.Role, error) {
	draft := input.Body
	node, err := s.container(cmp.Or(draft.NodeID, caller.Tenant), "body.node_id")
	if err != nil {
		return models.Role{}, err
	}
	record := Record{Action: "iam.roles.create", Node: node.ID, Object: reference(domain.TypeNode, node.ID), Event: true}
	if err := s.authorize(ctx, caller, domain.RolesWrite, s.Node(node.ID), record); err != nil {
		return models.Role{}, err
	}
	if err := s.compose(ctx, caller, node.ID, draft.Permissions, nil, record); err != nil {
		return models.Role{}, err
	}
	var row schemas.Role
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		var err error
		if row, err = queries.CreateRole(ctx, schemas.CreateRoleParams{NodeID: node.ID, Slug: draft.Slug, Name: draft.Name, Permissions: draft.Permissions}); err != nil {
			return err
		}
		record.Object, record.Details = reference(domain.TypeRole, row.ID), change{After: s.role(row)}
		return Write(ctx, queries, caller, record)
	})
	if postgres.Duplicate(err) {
		return models.Role{}, problem.Conflict("Role %s already exists", draft.Slug)
	}
	if err != nil {
		return models.Role{}, err
	}
	return s.role(row), nil
}

func (s *Services) UpdateRole(ctx context.Context, caller domain.Caller, input models.UpdateRoleInput) (models.Role, error) {
	row, err := s.custom(ctx, caller, input.Role, domain.RolesRead, domain.RolesWrite)
	if err != nil {
		return models.Role{}, err
	}
	record := Record{Action: "iam.roles.update", Node: row.NodeID, Object: reference(domain.TypeRole, row.ID), Event: true}
	if err := s.authorize(ctx, caller, domain.RolesWrite, s.Node(row.NodeID), record); err != nil {
		return models.Role{}, err
	}
	name, permissions := row.Name, row.Permissions
	if input.Body.Name != nil {
		name = *input.Body.Name
	}
	if input.Body.Permissions != nil {
		if err := s.compose(ctx, caller, row.NodeID, input.Body.Permissions, row.Permissions, record); err != nil {
			return models.Role{}, err
		}
		permissions = input.Body.Permissions
	}
	var updated schemas.Role
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		var err error
		if updated, err = queries.UpdateRole(ctx, schemas.UpdateRoleParams{Name: name, Permissions: permissions, ID: row.ID}); err != nil {
			return err
		}
		record.Details = change{Before: s.role(row), After: s.role(updated)}
		return Write(ctx, queries, caller, record)
	})
	if err != nil {
		return models.Role{}, err
	}
	s.changed(ctx)
	return s.role(updated), nil
}

func (s *Services) DeleteRole(ctx context.Context, caller domain.Caller, input models.RolePath) error {
	row, err := s.custom(ctx, caller, input.Role, domain.RolesRead, domain.RolesWrite)
	if err != nil {
		return err
	}
	record := Record{Action: "iam.roles.delete", Node: row.NodeID, Object: reference(domain.TypeRole, row.ID), Details: change{Before: s.role(row)}, Event: true}
	if err := s.authorize(ctx, caller, domain.RolesWrite, s.Node(row.NodeID), record); err != nil {
		return err
	}
	return s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		used, err := queries.CountRoleBindings(ctx, FormatID(row.ID))
		if err != nil {
			return err
		}
		if used > 0 {
			return problem.Conflict("Role %d is used by %d bindings", row.ID, used)
		}
		if err := queries.DeleteRole(ctx, row.ID); err != nil {
			return err
		}
		return Write(ctx, queries, caller, record)
	})
}
