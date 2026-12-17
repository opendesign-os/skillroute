package services

import (
	"context"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/problem"
)

func (s *Services) node(node domain.Node) models.Node {
	return models.Node{ID: node.ID, Type: node.Type, Slug: node.Slug, Name: node.Name, Path: node.Path, Address: s.Tree().Address(node.ID), Status: node.Status}
}

func (s *Services) locate(address string) (domain.Node, error) {
	node, ok := s.Tree().Resolve(address)
	if !ok {
		return domain.Node{}, problem.NotFound("Node %s not found", address)
	}
	return node, nil
}

func (s *Services) see(ctx context.Context, caller domain.Caller, target domain.Target, missing error, permissions ...string) error {
	seen, err := s.visible(ctx, caller, target, permissions...)
	switch {
	case err != nil:
		return err
	case !seen:
		return missing
	}
	return nil
}

func (s *Services) join(parent domain.Node, slug string) string {
	if parent.Root() {
		return slug
	}
	return s.Tree().Address(parent.ID) + "/" + slug
}

func reserved(kind string) bool {
	return kind == domain.Personal || kind == domain.KindPlatform
}

func (s *Services) ListNodes(ctx context.Context, caller domain.Caller, query models.NodeQuery) (models.Nodes, error) {
	decision, err := s.Decide(ctx, caller, domain.NodesRead)
	if err != nil {
		return models.Nodes{}, err
	}
	var nodes []models.Node
	for _, node := range s.Tree().Subtree(domain.Root) {
		target := domain.Target{Path: node.Path}
		if node.Personal() {
			target = s.Personal(caller, node)
		}
		if decision.Covers(target) && (query.Status == "" || node.Status == query.Status) {
			nodes = append(nodes, s.node(node))
		}
	}
	slices.SortFunc(nodes, func(first, second models.Node) int { return strings.Compare(first.Address, second.Address) })
	return models.Nodes{Nodes: nodes}, nil
}

func (s *Services) CreateNode(ctx context.Context, caller domain.Caller, input models.NodeInput) (models.Node, error) {
	draft := input.Body
	parent, ok := s.Tree().Node(draft.ParentID)
	if !ok {
		return models.Node{}, invalid("body.parent_id", draft.ParentID, "node %d does not exist", draft.ParentID)
	}
	if reserved(draft.Type) {
		return models.Node{}, invalid("body.type", draft.Type, "type %s is reserved", draft.Type)
	}
	record := Record{Action: "iam.nodes.create", Node: s.tenant(parent.Path), Object: reference(domain.TypeNode, parent.ID), Event: true}
	if err := s.authorize(ctx, caller, domain.NodesWrite, s.Node(parent.ID), record); err != nil {
		return models.Node{}, err
	}
	switch {
	case parent.Personal():
		return models.Node{}, problem.Conflict("Personal spaces take no child nodes")
	case parent.Status != domain.Active:
		return models.Node{}, problem.Conflict("Node %s is archived", s.Tree().Address(parent.ID))
	}
	address := s.join(parent, draft.Slug)
	var created schemas.CreateNodeRow
	err := s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		var err error
		if created, err = queries.CreateNode(ctx, schemas.CreateNodeParams{Type: draft.Type, Slug: draft.Slug, Name: draft.Name, Parent: parent.Path}); err != nil {
			return err
		}
		if err := queries.DeleteAliases(ctx, []string{address}); err != nil {
			return err
		}
		record.Node, record.Object = s.tenant(created.Path), reference(domain.TypeNode, created.ID)
		record.Details = change{After: models.Node{ID: created.ID, Type: created.Type, Slug: created.Slug, Name: created.Name, Path: created.Path, Address: address, Status: created.Status}}
		return Write(ctx, queries, caller, record)
	})
	if postgres.Duplicate(err) {
		return models.Node{}, problem.Conflict("Slug %s is taken", address)
	}
	if err != nil {
		return models.Node{}, err
	}
	s.changed(ctx)
	node, _ := s.Tree().Node(created.ID)
	return s.node(node), nil
}

func (s *Services) UpdateNode(ctx context.Context, caller domain.Caller, input models.UpdateNodeInput) (models.Node, error) {
	tree := s.Tree()
	node, err := s.locate(input.Node)
	if err != nil {
		return models.Node{}, err
	}
	target := s.Node(node.ID)
	if err := s.see(ctx, caller, target, problem.NotFound("Node %s not found", input.Node), domain.NodesRead, domain.NodesWrite); err != nil {
		return models.Node{}, err
	}
	record := Record{Action: "iam.nodes.update", Node: s.tenant(node.Path), Object: reference(domain.TypeNode, node.ID), Event: true}
	if err := s.authorize(ctx, caller, domain.NodesWrite, target, record); err != nil {
		return models.Node{}, err
	}
	if node.Root() {
		return models.Node{}, problem.Conflict("The platform node does not change")
	}
	edit := input.Body
	after := node
	parent, _ := tree.At(node.Parent())
	renamed := edit.Slug != nil && *edit.Slug != node.Slug
	moved := edit.ParentID != nil && *edit.ParentID != parent.ID
	if (renamed || moved) && (domain.Depth(node.Path) == 2 || node.Personal()) {
		return models.Node{}, problem.Conflict("Tenants and personal spaces keep their slug and place")
	}
	if renamed {
		after.Slug = *edit.Slug
	}
	if moved {
		destination, ok := tree.Node(*edit.ParentID)
		switch {
		case !ok:
			return models.Node{}, invalid("body.parent_id", *edit.ParentID, "node %d does not exist", *edit.ParentID)
		case destination.Tenant() != node.Tenant():
			return models.Node{}, problem.Conflict("Nodes move only inside their tenant")
		case destination.Personal():
			return models.Node{}, problem.Conflict("Personal spaces take no child nodes")
		case domain.Below(destination.Path, node.Path):
			return models.Node{}, problem.Conflict("A node cannot move below itself")
		}
		if err := s.authorize(ctx, caller, domain.NodesWrite, s.Node(destination.ID), record); err != nil {
			return models.Node{}, err
		}
		parent = destination
	}
	if edit.Type != nil && *edit.Type != node.Type {
		if reserved(*edit.Type) || node.Personal() {
			return models.Node{}, invalid("body.type", *edit.Type, "type %s is reserved", *edit.Type)
		}
		after.Type = *edit.Type
	}
	if edit.Name != nil {
		after.Name = *edit.Name
	}
	if edit.Status != nil {
		system, err := s.System(ctx)
		if err != nil {
			return models.Node{}, err
		}
		if *edit.Status == domain.Archived && node.ID == system {
			return models.Node{}, problem.Conflict("The system tenant cannot be archived")
		}
		after.Status = *edit.Status
	}
	from, to := tree.Address(node.ID), s.join(parent, after.Slug)
	err = s.transact(ctx, func(tx pgx.Tx, queries *schemas.Queries) error {
		if renamed || moved {
			var names, addresses []string
			var ids []int64
			for _, descendant := range tree.Subtree(node.Path) {
				old := tree.Address(descendant.ID)
				names, ids, addresses = append(names, old), append(ids, descendant.ID), append(addresses, to+strings.TrimPrefix(old, from))
			}
			if renamed {
				if err := queries.RenameNode(ctx, schemas.RenameNodeParams{Slug: after.Slug, ID: node.ID}); err != nil {
					return err
				}
			}
			if moved {
				if err := queries.MoveNodes(ctx, schemas.MoveNodesParams{Target: parent.Path, Source: node.Path}); err != nil {
					return err
				}
			}
			if err := queries.PutAliases(ctx, schemas.PutAliasesParams{Names: names, NodeIds: ids}); err != nil {
				return err
			}
			if err := queries.DeleteAliases(ctx, addresses); err != nil {
				return err
			}
			if s.hooks.Relocate != nil {
				if err := s.hooks.Relocate(ctx, tx, from, to); err != nil {
					return err
				}
			}
		}
		if err := queries.UpdateNode(ctx, schemas.UpdateNodeParams{Type: after.Type, Name: after.Name, Status: after.Status, ID: node.ID}); err != nil {
			return err
		}
		updated := s.node(after)
		updated.Address = to
		record.Details = change{Before: s.node(node), After: updated}
		return Write(ctx, queries, caller, record)
	})
	if postgres.Duplicate(err) {
		return models.Node{}, problem.Conflict("Slug %s is taken", to)
	}
	if err != nil {
		return models.Node{}, err
	}
	s.changed(ctx)
	updated, _ := s.Tree().Node(node.ID)
	return s.node(updated), nil
}

func (s *Services) DeleteNode(ctx context.Context, caller domain.Caller, input models.NodePath) error {
	node, err := s.locate(input.Node)
	if err != nil {
		return err
	}
	target := s.Node(node.ID)
	if err := s.see(ctx, caller, target, problem.NotFound("Node %s not found", input.Node), domain.NodesRead, domain.NodesWrite); err != nil {
		return err
	}
	record := Record{Action: "iam.nodes.delete", Node: s.tenant(node.Path), Object: reference(domain.TypeNode, node.ID), Details: change{Before: s.node(node)}, Event: true}
	if err := s.authorize(ctx, caller, domain.NodesWrite, target, record); err != nil {
		return err
	}
	system, err := s.System(ctx)
	if err != nil {
		return err
	}
	if node.Root() || node.ID == system {
		return problem.Conflict("The platform and the system tenant cannot be deleted")
	}
	address := s.Tree().Address(node.ID)
	err = s.transact(ctx, func(tx pgx.Tx, queries *schemas.Queries) error {
		counts, err := queries.CountContents(ctx, schemas.CountContentsParams{Path: node.Path, ID: node.ID})
		if err != nil {
			return err
		}
		if counts.Children+counts.Members+counts.Groups+counts.Roles+counts.Keys > 0 {
			return problem.Conflict("Node %s still has %d child nodes, %d members, %d groups, %d custom roles and %d active keys", address, counts.Children, counts.Members, counts.Groups, counts.Roles, counts.Keys)
		}
		if s.hooks.Remove != nil {
			if err := s.hooks.Remove(ctx, tx, node.ID); err != nil {
				return err
			}
		}
		removed, err := queries.DeletePrincipalBindings(ctx, schemas.DeletePrincipalBindingsParams{PrincipalType: domain.TypeNode, PrincipalID: FormatID(node.ID)})
		if err != nil {
			return err
		}
		if err := queries.DeleteNode(ctx, node.ID); err != nil {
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

func (s *Services) CreateSpace(ctx context.Context, tx pgx.Tx, caller domain.Caller, tenant int64, slug string) (domain.Node, error) {
	parent, ok := s.Tree().Node(tenant)
	if !ok || domain.Depth(parent.Path) != 2 {
		return domain.Node{}, problem.NotFound("Tenant %d not found", tenant)
	}
	queries := schemas.New(tx)
	row, err := queries.CreateNode(ctx, schemas.CreateNodeParams{Type: domain.Personal, Slug: slug, Name: strings.TrimPrefix(slug, "~"), Parent: parent.Path})
	if err != nil {
		return domain.Node{}, err
	}
	node := domain.Node{ID: row.ID, Type: row.Type, Slug: row.Slug, Name: row.Name, Path: row.Path, Status: row.Status}
	after := models.Node{ID: row.ID, Type: row.Type, Slug: row.Slug, Name: row.Name, Path: row.Path, Address: parent.Slug + "/" + slug, Status: row.Status}
	return node, Write(ctx, queries, caller, Record{Action: "iam.nodes.create", Node: tenant, Object: reference(domain.TypeNode, row.ID), Details: change{After: after}, Event: true})
}
