package services

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/problem"
)

var levels = map[string]string{domain.SystemKey: "system", domain.TenantKey: "tenant", domain.UserKey: "user"}

func level(row schemas.Key) string {
	return domain.Key{NodeID: row.NodeID, MemberID: string(row.MemberID)}.Level()
}

func (s *Services) key(row schemas.Key) models.Key {
	return models.Key{ID: row.ID, NodeID: row.NodeID, MemberID: text(row.MemberID), Type: levels[level(row)], Path: row.Path, Name: row.Name, Suffix: row.Suffix, CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt, UsedAt: moment(row.UsedAt), RevokedAt: moment(row.RevokedAt)}
}

func (s *Services) lifetime(ctx context.Context, node int64) (time.Time, int, error) {
	value, err := s.Setting(ctx, node, domain.Lifetime)
	if err != nil {
		return time.Time{}, 0, err
	}
	var days int
	if err := json.Unmarshal(value, &days); err != nil {
		return time.Time{}, 0, err
	}
	return time.Now().AddDate(0, 0, days), days, nil
}

func (s *Services) owns(caller domain.Caller, row schemas.Key) bool {
	return caller.Member != nil && row.MemberID != "" && caller.Member.ID == string(row.MemberID)
}

func (s *Services) issued(ctx context.Context, caller domain.Caller, id int64) (schemas.Key, error) {
	missing := problem.NotFound("Key %d not found", id)
	row, err := s.store.Queries().GetKey(ctx, id)
	if err != nil {
		return schemas.Key{}, absent(err, missing)
	}
	if s.owns(caller, row) {
		return row, nil
	}
	return row, s.see(ctx, caller, s.Node(row.NodeID), missing, domain.KeysRead, domain.KeysWrite)
}

func (s *Services) issue(ctx context.Context, caller domain.Caller, row schemas.Key, record Record) error {
	switch level(row) {
	case domain.SystemKey:
		return s.require(ctx, caller, domain.PlatformWrite, s.Node(root), record)
	case domain.TenantKey:
		if caller.Key != nil && caller.Key.Level() != domain.SystemKey {
			return problem.Forbidden("Only people and system keys manage tenant keys")
		}
		return s.authorize(ctx, caller, domain.KeysWrite, s.Node(row.NodeID), record)
	}
	if caller.Key == nil {
		if !s.owns(caller, row) {
			return problem.Forbidden("Only the member signed in creates and rotates their user keys")
		}
		return nil
	}
	if caller.Key.Level() != domain.SystemKey {
		return problem.Forbidden("Only people and system keys manage user keys")
	}
	target, err := s.store.Queries().GetMember(ctx, string(row.MemberID))
	if err != nil {
		return absent(err, problem.NotFound("Member %s not found", row.MemberID))
	}
	if target.Status != domain.Active || target.AccountID == "" {
		return problem.Conflict("Only active members who signed in get user keys")
	}
	elevated, err := s.elevated(ctx, target)
	if err != nil {
		return err
	}
	if elevated {
		return problem.Conflict("Members with platform bindings get no user keys from system keys")
	}
	return s.authorize(ctx, caller, domain.KeysWrite, s.Node(row.NodeID), record)
}

func (s *Services) ListKeys(ctx context.Context, caller domain.Caller, query models.KeyQuery) (models.Keys, error) {
	node, err := s.container(cmp.Or(query.NodeID, caller.Tenant, root), "query.node_id")
	if err != nil {
		return models.Keys{}, err
	}
	allowed, err := s.Can(ctx, caller, domain.KeysRead, s.Node(node.ID))
	if err != nil {
		return models.Keys{}, err
	}
	member := query.MemberID
	if !allowed {
		if caller.Member == nil || caller.Member.TenantID != node.ID {
			return models.Keys{}, s.Forbidden(ctx, caller, domain.KeysRead, s.Node(node.ID), problem.Forbidden("Permission %s is required", domain.KeysRead))
		}
		member = caller.Member.ID
	}
	rows, err := s.store.Queries().ListKeys(ctx, schemas.ListKeysParams{NodeID: node.ID, MemberID: member})
	if err != nil {
		return models.Keys{}, err
	}
	var result models.Keys
	for _, row := range rows {
		result.Keys = append(result.Keys, s.key(row))
	}
	return result, nil
}

func (s *Services) CreateKey(ctx context.Context, caller domain.Caller, input models.KeyInput) (models.KeySecret, error) {
	draft := input.Body
	if caller.Impersonated() {
		return models.KeySecret{}, problem.Forbidden("Not allowed while impersonating")
	}
	row := schemas.Key{NodeID: root}
	prefix := domain.SystemKey
	switch draft.Type {
	case "tenant":
		node, err := s.container(cmp.Or(draft.NodeID, caller.Tenant), "body.node_id")
		if err != nil {
			return models.KeySecret{}, err
		}
		if node.Root() {
			return models.KeySecret{}, invalid("body.node_id", draft.NodeID, "tenant keys belong to a tenant")
		}
		row.NodeID, prefix = node.ID, domain.TenantKey
	case "user":
		if len(draft.Grants) == 0 {
			return models.KeySecret{}, invalid("body.grants", nil, "required")
		}
		member := cmp.Or(draft.MemberID, caller.MemberID())
		if member == "" {
			return models.KeySecret{}, invalid("body.member_id", nil, "required")
		}
		target, err := s.store.Queries().GetMember(ctx, member)
		if err != nil {
			return models.KeySecret{}, absent(err, problem.NotFound("Member %s not found", member))
		}
		row.NodeID, row.MemberID, prefix = target.TenantID, zeronull.Text(target.ID), domain.UserKey
	}
	record := Record{Action: "iam.keys.create", Node: row.NodeID, Object: reference(domain.TypeNode, row.NodeID), Event: true}
	if err := s.issue(ctx, caller, row, record); err != nil {
		return models.KeySecret{}, err
	}
	limit, days, err := s.lifetime(ctx, row.NodeID)
	if err != nil {
		return models.KeySecret{}, err
	}
	row.ExpiresAt = limit
	if draft.ExpiresAt != nil {
		switch {
		case !draft.ExpiresAt.After(time.Now()):
			return models.KeySecret{}, invalid("body.expires_at", draft.ExpiresAt, "must be in the future")
		case draft.ExpiresAt.After(limit):
			return models.KeySecret{}, invalid("body.expires_at", draft.ExpiresAt, "must be at most %d days from now", days)
		}
		row.ExpiresAt = *draft.ExpiresAt
	}
	owner := s.Path(row.NodeID)
	grants := make([]grant, 0, len(draft.Grants))
	for index, item := range draft.Grants {
		g, err := s.prepare(ctx, models.BindingDraft{PrincipalType: domain.TypeKey, Grant: item}, owner, fmt.Sprintf("body.grants[%d].", index))
		if err != nil {
			return models.KeySecret{}, err
		}
		check := s.permit
		if prefix == domain.UserKey {
			check = s.hold
		}
		if err := check(ctx, caller, g, record); err != nil {
			return models.KeySecret{}, err
		}
		grants = append(grants, g)
	}
	secret := domain.NewKey(prefix)
	parent := ""
	if caller.Key != nil {
		parent = caller.Key.Path
	}
	var created schemas.Key
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		var err error
		if created, err = queries.CreateKey(ctx, schemas.CreateKeyParams{NodeID: row.NodeID, MemberID: row.MemberID, Parent: parent, Name: draft.Name, Digest: domain.Hash(secret), Suffix: secret[len(secret)-4:], ExpiresAt: row.ExpiresAt}); err != nil {
			return err
		}
		record.Object, record.Details = reference(domain.TypeKey, created.ID), change{After: s.key(created)}
		records := []Record{record}
		for _, g := range grants {
			g.row.PrincipalID = FormatID(created.ID)
			_, bound, err := s.put(ctx, queries, g)
			if err != nil {
				return err
			}
			records = append(records, bound)
		}
		return Write(ctx, queries, caller, records...)
	})
	if err != nil {
		return models.KeySecret{}, err
	}
	s.changed(ctx)
	return models.KeySecret{Key: s.key(created), Secret: secret}, nil
}

func (s *Services) RotateKey(ctx context.Context, caller domain.Caller, input models.KeyPath) (models.KeySecret, error) {
	row, err := s.issued(ctx, caller, input.Key)
	if err != nil {
		return models.KeySecret{}, err
	}
	if caller.Impersonated() {
		return models.KeySecret{}, problem.Forbidden("Not allowed while impersonating")
	}
	record := Record{Action: "iam.keys.rotate", Node: row.NodeID, Object: reference(domain.TypeKey, row.ID), Event: true}
	if err := s.issue(ctx, caller, row, record); err != nil {
		return models.KeySecret{}, err
	}
	if !time.Time(row.RevokedAt).IsZero() {
		return models.KeySecret{}, problem.Conflict("Key %d is revoked", row.ID)
	}
	expires, _, err := s.lifetime(ctx, row.NodeID)
	if err != nil {
		return models.KeySecret{}, err
	}
	secret := domain.NewKey(level(row))
	var rotated schemas.Key
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		var err error
		if rotated, err = queries.RotateKey(ctx, schemas.RotateKeyParams{Digest: domain.Hash(secret), Suffix: secret[len(secret)-4:], ExpiresAt: expires, ID: row.ID}); err != nil {
			return absent(err, problem.Conflict("Key %d is revoked", row.ID))
		}
		record.Details = change{Before: s.key(row), After: s.key(rotated)}
		return Write(ctx, queries, caller, record)
	})
	if err != nil {
		return models.KeySecret{}, err
	}
	s.changed(ctx)
	return models.KeySecret{Key: s.key(rotated), Secret: secret}, nil
}

func (s *Services) RevokeKey(ctx context.Context, caller domain.Caller, input models.KeyPath) (models.Key, error) {
	row, err := s.issued(ctx, caller, input.Key)
	if err != nil {
		return models.Key{}, err
	}
	if caller.Impersonated() {
		return models.Key{}, problem.Forbidden("Not allowed while impersonating")
	}
	record := Record{Action: "iam.keys.revoke", Node: row.NodeID, Object: reference(domain.TypeKey, row.ID), Event: true}
	if level(row) != domain.UserKey || !s.owns(caller, row) {
		permission := domain.KeysWrite
		if level(row) == domain.SystemKey {
			permission = domain.PlatformWrite
		}
		if err := s.authorize(ctx, caller, permission, s.Node(row.NodeID), record); err != nil {
			return models.Key{}, err
		}
	}
	var revoked schemas.Key
	err = s.transact(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		var err error
		if revoked, err = queries.RevokeKey(ctx, row.ID); err != nil {
			return absent(err, problem.Conflict("Key %d is revoked", row.ID))
		}
		record.Details = change{Before: s.key(row), After: s.key(revoked)}
		return Write(ctx, queries, caller, record)
	})
	if err != nil {
		return models.Key{}, err
	}
	s.changed(ctx)
	return s.key(revoked), nil
}
