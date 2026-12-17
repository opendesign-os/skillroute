package services

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/problem"
)

const typeBinding = "binding"

type grant struct {
	row         schemas.Binding
	path        string
	permissions []string
}

func (g grant) binding() domain.Binding {
	return domain.Binding{
		ID:         g.row.ID,
		Principal:  domain.Reference{Type: g.row.PrincipalType, ID: g.row.PrincipalID},
		Role:       domain.Reference{Type: g.row.RoleType, ID: g.row.RoleID},
		Scope:      domain.Reference{Type: g.row.ScopeType, ID: g.row.ScopeID},
		Path:       g.path,
		Effect:     g.row.Effect,
		Exceptions: g.row.Exceptions,
		Expires:    time.Time(g.row.ExpiresAt),
	}
}

func (s *Services) binding(row schemas.Binding, inherited bool) models.Binding {
	return models.Binding{
		ID:            row.ID,
		NodeID:        row.NodeID,
		PrincipalType: row.PrincipalType,
		PrincipalID:   row.PrincipalID,
		RoleType:      row.RoleType,
		RoleID:        row.RoleID,
		ScopeType:     row.ScopeType,
		ScopeID:       row.ScopeID,
		Effect:        row.Effect,
		Exceptions:    row.Exceptions,
		ExpiresAt:     moment(row.ExpiresAt),
		CreatedAt:     row.CreatedAt,
		Inherited:     inherited,
	}
}

func (s *Services) stored(row schemas.Binding, path string, custom []string) grant {
	g := grant{row: row, path: path}
	g.permissions = s.effective(g.binding(), s.permissions(domain.Reference{Type: row.RoleType, ID: row.RoleID}, custom))
	return g
}

func (s *Services) effective(binding domain.Binding, names []string) []string {
	var effective []string
	for _, name := range names {
		if permission, ok := s.registry.Permission(name); ok && s.registry.Applies(permission, binding) {
			effective = append(effective, name)
		}
	}
	return effective
}

func (s *Services) scope(caller domain.Caller, g grant) domain.Target {
	if g.row.ScopeType == domain.TypeNode || g.row.ScopeType == domain.TypeRelative {
		return s.Node(g.row.NodeID)
	}
	return s.Resource(caller, g.row.ScopeType, g.row.ScopeID, g.row.NodeID)
}

func (s *Services) manage(ctx context.Context, caller domain.Caller, g grant, record Record) error {
	if err := s.require(ctx, caller, domain.BindingsWrite, s.scope(caller, g), record); err != nil {
		return err
	}
	if g.path == domain.Root || g.row.PrincipalType == domain.TypeNode && g.row.PrincipalID == domain.Root {
		if err := s.require(ctx, caller, domain.PlatformWrite, s.Node(root), record); err != nil {
			return err
		}
	}
	return s.guard(ctx, caller, g.path, record)
}

func (s *Services) hold(ctx context.Context, caller domain.Caller, g grant, record Record) error {
	if g.row.Effect == domain.Deny {
		return nil
	}
	target := s.scope(caller, g)
	for _, permission := range g.permissions {
		if err := s.require(ctx, caller, permission, target, record); err != nil {
			return err
		}
	}
	return nil
}

func (s *Services) permit(ctx context.Context, caller domain.Caller, g grant, record Record) error {
	if err := s.manage(ctx, caller, g, record); err != nil {
		return err
	}
	return s.hold(ctx, caller, g, record)
}

func (s *Services) resolve(ctx context.Context, reference domain.Reference, location string) (domain.Node, string, error) {
	if !s.registry.Resource(reference.Type) || s.hooks.Resolve == nil {
		return domain.Node{}, "", invalid(location, reference.Type, "unknown type %s", reference.Type)
	}
	located, id, err := s.hooks.Resolve(ctx, reference)
	if err != nil {
		return domain.Node{}, "", err
	}
	node, ok := s.Tree().Node(located)
	if !ok {
		return domain.Node{}, "", problem.NotFound("Resource %s not found", reference.String())
	}
	return node, id, nil
}

func (s *Services) owner(ctx context.Context, kind, id, location string) (string, error) {
	queries := s.store.Queries()
	missing := invalid(location, id, "%s %s does not exist", kind, id)
	number, malformed := strconv.ParseInt(id, 10, 64)
	switch kind {
	case domain.TypeMember:
		if _, err := uuid.Parse(id); err != nil {
			return "", missing
		}
		member, err := queries.GetMember(ctx, id)
		if err != nil {
			return "", absent(err, missing)
		}
		return s.Path(member.TenantID), nil
	case domain.TypeGroup:
		if malformed != nil {
			return "", missing
		}
		group, err := queries.GetGroup(ctx, number)
		if err != nil {
			return "", absent(err, missing)
		}
		return s.Path(group.NodeID), nil
	case domain.TypeKey:
		if malformed != nil {
			return "", missing
		}
		key, err := queries.GetKey(ctx, number)
		if err != nil {
			return "", absent(err, missing)
		}
		if !time.Time(key.RevokedAt).IsZero() {
			return "", problem.Conflict("Key %s is revoked", id)
		}
		return s.Path(key.NodeID), nil
	case domain.TypeNode:
		node, ok := s.Tree().Node(number)
		switch {
		case malformed != nil || !ok:
			return "", missing
		case node.Personal():
			return "", invalid(location, id, "personal spaces cannot be principals")
		}
		return domain.Head(node.Path, 2), nil
	}
	return "", invalid(location, kind, "unknown principal type %s", kind)
}

func (s *Services) rights(ctx context.Context, kind, id string, tenant int64, prefix string) ([]string, error) {
	switch kind {
	case domain.TypePreset:
		if preset, ok := s.registry.Role(id); ok {
			return preset.Permissions, nil
		}
	case domain.TypeRole:
		if number, err := strconv.ParseInt(id, 10, 64); err == nil {
			role, err := s.store.Queries().GetRole(ctx, number)
			switch {
			case err == nil && role.NodeID == tenant:
				return role.Permissions, nil
			case err != nil && !errors.Is(err, pgx.ErrNoRows):
				return nil, err
			}
		}
	default:
		return nil, invalid(prefix+"role_type", kind, "unknown role type %s", kind)
	}
	return nil, invalid(prefix+"role_id", id, "role %s does not exist here", id)
}

func (s *Services) prepare(ctx context.Context, draft models.BindingDraft, owner, prefix string) (grant, error) {
	g := grant{row: schemas.Binding{
		PrincipalType: draft.PrincipalType,
		PrincipalID:   draft.PrincipalID,
		RoleType:      draft.RoleType,
		RoleID:        draft.RoleID,
		ScopeType:     draft.ScopeType,
		ScopeID:       draft.ScopeID,
		Effect:        cmp.Or(draft.Effect, domain.Allow),
		Exceptions:    draft.Exceptions,
	}}
	if draft.ExpiresAt != nil {
		if !draft.ExpiresAt.After(time.Now()) {
			return grant{}, invalid(prefix+"expires_at", draft.ExpiresAt, "must be in the future")
		}
		g.row.ExpiresAt = zeronull.Timestamptz(*draft.ExpiresAt)
	}
	if g.row.Effect == domain.Allow && len(g.row.Exceptions) > 0 {
		return grant{}, invalid(prefix+"exceptions", g.row.Exceptions, "only deny rules take exceptions")
	}
	switch g.row.ScopeType {
	case domain.TypeNode:
		id, err := strconv.ParseInt(g.row.ScopeID, 10, 64)
		node, ok := s.Tree().Node(id)
		switch {
		case err != nil || !ok:
			return grant{}, invalid(prefix+"scope_id", g.row.ScopeID, "node %s does not exist", g.row.ScopeID)
		case node.Personal():
			return grant{}, problem.Conflict("Personal spaces take no bindings")
		}
		g.row.NodeID, g.path = node.ID, node.Path
	case domain.TypeRelative:
		switch {
		case !slices.Contains([]string{domain.Self, domain.TypeNode, domain.TypeMember}, g.row.ScopeID):
			return grant{}, invalid(prefix+"scope_id", g.row.ScopeID, "relative scopes are self, node or member")
		case owner == domain.Root:
			return grant{}, invalid(prefix+"scope_type", g.row.ScopeType, "relative scopes need a principal inside a tenant")
		}
		g.row.NodeID, g.path = s.tenant(owner), owner
	default:
		node, id, err := s.resolve(ctx, domain.Reference{Type: g.row.ScopeType, ID: g.row.ScopeID}, prefix+"scope_type")
		if err != nil {
			return grant{}, err
		}
		if node.Personal() {
			return grant{}, problem.Conflict("Personal spaces take no bindings")
		}
		g.row.ScopeID, g.row.NodeID, g.path = id, node.ID, node.Path
	}
	return s.settle(ctx, g, owner, prefix)
}

func (s *Services) settle(ctx context.Context, g grant, owner, prefix string) (grant, error) {
	tenant := domain.Head(g.path, 2)
	names, err := s.rights(ctx, g.row.RoleType, g.row.RoleID, s.tenant(tenant), prefix)
	if err != nil {
		return grant{}, err
	}
	if g.permissions = s.effective(g.binding(), names); len(g.permissions) == 0 {
		return grant{}, invalid(prefix+"role_id", g.row.RoleID, "role %s grants no permission that takes effect on this scope for this principal", g.row.RoleID)
	}
	return g, s.confine(ctx, g, owner, tenant, prefix)
}

func (s *Services) confine(ctx context.Context, g grant, owner, tenant, prefix string) error {
	system, err := s.System(ctx)
	if err != nil {
		return err
	}
	kind := g.row.PrincipalType
	switch {
	case tenant == domain.Root:
		human := (kind == domain.TypeMember || kind == domain.TypeGroup) && system != 0 && owner == s.Path(system)
		if g.row.Effect == domain.Deny || !human && (kind != domain.TypeKey || owner != domain.Root) {
			return problem.Conflict("Platform bindings only allow, and go only to members and groups of the system tenant and to system keys")
		}
	case g.row.Effect == domain.Deny:
		if owner != tenant {
			return problem.Conflict("Deny rules apply only to principals of their own tenant")
		}
		for index, exception := range g.row.Exceptions {
			location := fmt.Sprintf("%sexceptions[%d]", prefix, index)
			parsed, err := domain.Parse(exception)
			if err != nil || parsed.Type != domain.TypeMember && parsed.Type != domain.TypeGroup {
				return invalid(location, exception, "exceptions are written as member:<id> or group:<id>")
			}
			home, err := s.owner(ctx, parsed.Type, parsed.ID, location)
			if err != nil {
				return err
			}
			if home != tenant {
				return invalid(location, exception, "%s belongs to another tenant", exception)
			}
		}
	case owner == tenant:
	case kind != domain.TypeNode:
		return problem.Conflict("Principal %s:%s belongs to another tenant", kind, g.row.PrincipalID)
	case g.row.ScopeType == domain.TypeNode || g.row.ScopeType == domain.TypeRelative:
		return problem.Conflict("Nodes of other tenants are granted resources only")
	default:
		for _, name := range g.permissions {
			if permission, _ := s.registry.Permission(name); !permission.Shared {
				return problem.Conflict("Permission %s cannot be granted outside its tenant", name)
			}
		}
		if owner == domain.Root {
			return nil
		}
		sharing := s.registry.Sharing(g.row.ScopeType)
		if sharing == nil {
			return problem.Conflict("Resources of type %s are not shared with other tenants", g.row.ScopeType)
		}
		value, err := s.Setting(ctx, g.row.NodeID, sharing.Setting)
		if err != nil {
			return err
		}
		if !same(value, sharing.Value) {
			return problem.Conflict("Setting %s does not allow sharing with other tenants", sharing.Setting)
		}
	}
	return nil
}

func (s *Services) put(ctx context.Context, queries *schemas.Queries, g grant) (schemas.Binding, Record, error) {
	before, err := queries.FindBinding(ctx, schemas.FindBindingParams{PrincipalType: g.row.PrincipalType, PrincipalID: g.row.PrincipalID, RoleType: g.row.RoleType, RoleID: g.row.RoleID, ScopeType: g.row.ScopeType, ScopeID: g.row.ScopeID, Effect: g.row.Effect})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return schemas.Binding{}, Record{}, err
	}
	row, err := queries.PutBinding(ctx, schemas.PutBindingParams{
		NodeID:        g.row.NodeID,
		PrincipalType: g.row.PrincipalType,
		PrincipalID:   g.row.PrincipalID,
		RoleType:      g.row.RoleType,
		RoleID:        g.row.RoleID,
		ScopeType:     g.row.ScopeType,
		ScopeID:       g.row.ScopeID,
		Effect:        g.row.Effect,
		Exceptions:    g.row.Exceptions,
		ExpiresAt:     g.row.ExpiresAt,
	})
	if err != nil {
		return schemas.Binding{}, Record{}, err
	}
	record := Record{Action: "iam.bindings.create", Node: row.NodeID, Object: reference(typeBinding, row.ID), Details: change{After: s.binding(row, false)}, Event: true}
	if before.ID != 0 {
		record.Action, record.Details = "iam.bindings.update", change{Before: s.binding(before, false), After: s.binding(row, false)}
	}
	return row, record, nil
}

func (s *Services) removals(rows []schemas.Binding) []Record {
	records := make([]Record, 0, len(rows))
	for _, row := range rows {
		records = append(records, Record{Action: "iam.bindings.delete", Node: row.NodeID, Object: reference(typeBinding, row.ID), Details: change{Before: s.binding(row, false)}, Event: true})
	}
	return records
}

func (s *Services) ListBindings(ctx context.Context, caller domain.Caller, query models.BindingQuery) (models.Bindings, error) {
	scope := query.ScopeID
	if query.ScopeType != "" && query.ScopeType != domain.TypeNode && query.ScopeType != domain.TypeRelative && scope != "" {
		node, id, err := s.resolve(ctx, domain.Reference{Type: query.ScopeType, ID: scope}, "query.scope_type")
		if err != nil {
			return models.Bindings{}, err
		}
		if query.Inherited {
			return s.inherited(ctx, caller, query.ScopeType, id, s.Resource(caller, query.ScopeType, id, node.ID), node.Path)
		}
		scope = id
	}
	if query.Inherited {
		id, err := strconv.ParseInt(scope, 10, 64)
		node, ok := s.Tree().Node(id)
		if query.ScopeType != domain.TypeNode || err != nil || !ok {
			return models.Bindings{}, invalid("query.inherited", query.Inherited, "inherited needs scope_type and scope_id of an existing node or resource")
		}
		return s.inherited(ctx, caller, domain.TypeNode, scope, s.Node(node.ID), node.Path)
	}
	decision, err := s.Decide(ctx, caller, domain.BindingsRead)
	if err != nil {
		return models.Bindings{}, err
	}
	params := schemas.ListBindingsParams{
		Everything:    decision.Platform || decision.Allow.All,
		Nodes:         decision.Allow.Nodes,
		PrincipalType: query.PrincipalType,
		PrincipalID:   query.PrincipalID,
		RoleType:      query.RoleType,
		RoleID:        query.RoleID,
		ScopeType:     query.ScopeType,
		ScopeID:       scope,
		Effect:        query.Effect,
		ExpiresBefore: zeronull.Timestamptz(query.ExpiresBefore),
		After:         query.After,
		Count:         query.Limit,
	}
	for _, item := range decision.Allow.Resources {
		params.Resources = append(params.Resources, item.Type+":"+item.ID)
	}
	rows, err := s.store.Queries().ListBindings(ctx, params)
	if err != nil {
		return models.Bindings{}, err
	}
	var result models.Bindings
	for _, row := range rows {
		result.Bindings = append(result.Bindings, s.binding(row.Binding, false))
	}
	if len(rows) == int(query.Limit) {
		result.Next = rows[len(rows)-1].Binding.ID
	}
	return result, nil
}

func (s *Services) inherited(ctx context.Context, caller domain.Caller, kind, id string, target domain.Target, path string) (models.Bindings, error) {
	if err := s.require(ctx, caller, domain.BindingsRead, target, Record{}); err != nil {
		return models.Bindings{}, err
	}
	rows, err := s.store.Queries().ScopeBindings(ctx, schemas.ScopeBindingsParams{ScopeType: kind, ScopeID: id, Path: path})
	if err != nil {
		return models.Bindings{}, err
	}
	var result models.Bindings
	for _, row := range rows {
		result.Bindings = append(result.Bindings, s.binding(row.Binding, row.Binding.ScopeType != kind || row.Binding.ScopeID != id))
	}
	return result, nil
}

func (s *Services) CreateBinding(ctx context.Context, caller domain.Caller, input models.BindingInput) (models.Binding, error) {
	draft := input.Body
	owner, err := s.owner(ctx, draft.PrincipalType, draft.PrincipalID, "body.principal_id")
	if err != nil {
		return models.Binding{}, err
	}
	g, err := s.prepare(ctx, draft, owner, "body.")
	if err != nil {
		return models.Binding{}, err
	}
	denial := Record{Action: "iam.bindings.create", Node: g.row.NodeID, Object: domain.Reference{Type: g.row.ScopeType, ID: g.row.ScopeID}}
	if err := s.permit(ctx, caller, g, denial); err != nil {
		return models.Binding{}, err
	}
	var row schemas.Binding
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		var record Record
		var err error
		if row, record, err = s.put(ctx, queries, g); err != nil {
			return err
		}
		return Write(ctx, queries, caller, record)
	})
	if err != nil {
		return models.Binding{}, err
	}
	s.changed(ctx)
	return s.binding(row, false), nil
}

func (s *Services) DeleteBinding(ctx context.Context, caller domain.Caller, input models.BindingPath) error {
	missing := problem.NotFound("Binding %d not found", input.Binding)
	found, err := s.store.Queries().GetBinding(ctx, input.Binding)
	if err != nil {
		return absent(err, missing)
	}
	g := s.stored(found.Binding, found.Path, found.Permissions)
	if err := s.see(ctx, caller, s.scope(caller, g), missing, domain.BindingsRead, domain.BindingsWrite); err != nil {
		return err
	}
	record := s.removals([]schemas.Binding{found.Binding})[0]
	if err := s.manage(ctx, caller, g, record); err != nil {
		return err
	}
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		if err := queries.DeleteBinding(ctx, input.Binding); err != nil {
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

func (s *Services) Unbind(ctx context.Context, tx pgx.Tx, caller domain.Caller, scope domain.Reference) error {
	queries := schemas.New(tx)
	removed, err := queries.DeleteScopeBindings(ctx, schemas.DeleteScopeBindingsParams{ScopeType: scope.Type, ScopeID: scope.ID})
	if err != nil || len(removed) == 0 {
		return err
	}
	return Write(ctx, queries, caller, s.removals(removed)...)
}

func (s *Services) Unshare(ctx context.Context, tx pgx.Tx, caller domain.Caller, tenant int64) error {
	queries := schemas.New(tx)
	removed, err := queries.DeleteForeignBindings(ctx, FormatID(tenant))
	if err != nil || len(removed) == 0 {
		return err
	}
	return Write(ctx, queries, caller, s.removals(removed)...)
}
