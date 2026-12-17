package services

import (
	"context"
	"slices"
	"strconv"
	"time"
	"uuid"

	"github.com/opendesign-os/skillroute/packages/go/iam/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/iam/internal/models"
	"github.com/opendesign-os/skillroute/packages/go/problem"
)

func (s *Services) examinee(ctx context.Context, caller domain.Caller, check models.Check) (domain.Caller, bool, error) {
	queries := s.store.Queries()
	subject := domain.Caller{Scopes: check.Scopes, Client: check.Client, Token: len(check.Scopes) > 0 || check.Client != ""}
	active := true
	member := check.SubjectID
	if check.SubjectType == domain.TypeKey {
		missing := problem.NotFound("Key %s not found", check.SubjectID)
		id, err := strconv.ParseInt(check.SubjectID, 10, 64)
		if err != nil {
			return domain.Caller{}, false, missing
		}
		row, err := queries.GetKey(ctx, id)
		if err != nil {
			return domain.Caller{}, false, absent(err, missing)
		}
		if err := s.see(ctx, caller, s.Node(row.NodeID), missing, domain.KeysRead); err != nil {
			return domain.Caller{}, false, err
		}
		key := credential(row.ID, row.NodeID, string(row.MemberID), row.Path, row.Name, row.Suffix, row.CreatedAt, row.ExpiresAt)
		subject = domain.Caller{Key: &key}
		active = time.Time(row.RevokedAt).IsZero() && row.ExpiresAt.After(time.Now())
		if row.MemberID == "" {
			if row.NodeID != root {
				subject.Tenant = row.NodeID
			}
			return subject, active, nil
		}
		member = string(row.MemberID)
	}
	missing := problem.NotFound("Member %s not found", member)
	if _, err := uuid.Parse(member); err != nil {
		return domain.Caller{}, false, missing
	}
	row, err := queries.GetMember(ctx, member)
	if err != nil {
		return domain.Caller{}, false, absent(err, missing)
	}
	if err := s.see(ctx, caller, s.target(row), missing, domain.MembersRead); err != nil {
		return domain.Caller{}, false, err
	}
	found := person(row)
	subject.Member, subject.Tenant, subject.Account = &found, row.TenantID, string(row.AccountID)
	if row.AccountID != "" {
		account, err := s.account(ctx, string(row.AccountID))
		if err != nil {
			return domain.Caller{}, false, err
		}
		subject.Username = account.Username
	}
	if subject.Groups, err = s.groups(ctx, found, nil); err != nil {
		return domain.Caller{}, false, err
	}
	return subject, active && row.Status == domain.Active, nil
}

func (s *Services) examined(ctx context.Context, caller, subject domain.Caller, check models.Check) (domain.Target, error) {
	var target, seen domain.Target
	var visible []string
	switch check.ObjectType {
	case domain.TypeNode:
		id, err := strconv.ParseInt(check.ObjectID, 10, 64)
		node, ok := s.Tree().Node(id)
		if err != nil || !ok {
			return domain.Target{}, problem.NotFound("Node %s not found", check.ObjectID)
		}
		target, seen, visible = s.Node(node.ID), s.Node(node.ID), []string{domain.NodesRead}
		if node.Personal() {
			target, seen = s.Personal(subject, node), s.Personal(caller, node)
		}
	case domain.TypeMember:
		missing := problem.NotFound("Member %s not found", check.ObjectID)
		if _, err := uuid.Parse(check.ObjectID); err != nil {
			return domain.Target{}, missing
		}
		row, err := s.store.Queries().GetMember(ctx, check.ObjectID)
		if err != nil {
			return domain.Target{}, absent(err, missing)
		}
		target, seen, visible = s.target(row), s.target(row), []string{domain.MembersRead}
	default:
		node, id, err := s.resolve(ctx, domain.Reference{Type: check.ObjectType, ID: check.ObjectID}, "body.object_type")
		if err != nil {
			return domain.Target{}, err
		}
		target, seen = s.Resource(subject, check.ObjectType, id, node.ID), s.Resource(caller, check.ObjectType, id, node.ID)
	}
	allowed, err := s.Can(ctx, caller, domain.BindingsRead, seen)
	if err != nil || allowed {
		return target, err
	}
	if visible != nil {
		if err := s.see(ctx, caller, seen, problem.NotFound("%s %s not found", check.ObjectType, check.ObjectID), visible...); err != nil {
			return domain.Target{}, err
		}
	}
	return domain.Target{}, s.Forbidden(ctx, caller, domain.BindingsRead, seen, problem.Forbidden("Permission %s is required", domain.BindingsRead))
}

func (s *Services) Check(ctx context.Context, caller domain.Caller, input models.CheckInput) (models.Explanation, error) {
	check := input.Body
	if _, ok := s.registry.Permission(check.Permission); !ok {
		return models.Explanation{}, invalid("body.permission", check.Permission, "unknown permission %s", check.Permission)
	}
	subject, active, err := s.examinee(ctx, caller, check)
	if err != nil {
		return models.Explanation{}, err
	}
	target, err := s.examined(ctx, caller, subject, check)
	if err != nil {
		return models.Explanation{}, err
	}
	decision, err := s.Decide(ctx, subject, check.Permission)
	if err != nil {
		return models.Explanation{}, err
	}
	now := time.Now()
	explanation := models.Explanation{Allowed: active && decision.Covers(target), Scopes: s.registry.Needed(check.Permission)}
	person, key := domain.Subject{}, ""
	if subject.Member != nil {
		person = s.Subject(*subject.Member, subject.Groups)
		explanation.Principals = append(explanation.Principals, domain.TypeMember+":"+person.Member)
		for _, group := range person.Groups {
			explanation.Principals = append(explanation.Principals, domain.TypeGroup+":"+group)
		}
		for _, node := range s.principals(person) {
			explanation.Principals = append(explanation.Principals, domain.TypeNode+":"+node)
		}
		explanation.Implicit = !person.Guest && slices.Contains(s.registry.Member, check.Permission) && domain.Coverage{Self: person.Member}.Covers(target)
	} else {
		key = FormatID(subject.Key.ID)
		explanation.Principals = []string{domain.TypeKey + ":" + key}
	}
	bindings, err := s.bindings(ctx, person, key)
	if err != nil {
		return models.Explanation{}, err
	}
	allows, denies := s.registry.Explain(person, bindings, check.Permission, now, target)
	if explanation.Allows, err = s.expose(ctx, allows); err != nil {
		return models.Explanation{}, err
	}
	if explanation.Denies, err = s.expose(ctx, denies); err != nil {
		return models.Explanation{}, err
	}
	own := s.registry.Evaluate(person, bindings, check.Permission, now)
	switch {
	case !active:
		explanation.Limit = "inactive"
	case explanation.Allowed || !own.Covers(target):
	case subject.Token && !s.registry.Allowed(subject.Scopes)[check.Permission]:
		explanation.Limit = "scope"
	case subject.Token:
		explanation.Limit = "client"
	default:
		explanation.Limit = "key"
	}
	if s.hooks.Explain != nil && check.ObjectType != domain.TypeNode && check.ObjectType != domain.TypeMember {
		if explanation.Product, err = s.hooks.Explain(ctx, subject, domain.Reference{Type: check.ObjectType, ID: check.ObjectID}); err != nil {
			return models.Explanation{}, err
		}
	}
	return explanation, nil
}

func (s *Services) expose(ctx context.Context, bindings []domain.Binding) ([]models.Binding, error) {
	if len(bindings) == 0 {
		return nil, nil
	}
	ids := make([]int64, 0, len(bindings))
	for _, binding := range bindings {
		ids = append(ids, binding.ID)
	}
	rows, err := s.store.Queries().GetBindings(ctx, ids)
	if err != nil {
		return nil, err
	}
	result := make([]models.Binding, 0, len(rows))
	for _, row := range rows {
		result = append(result, s.binding(row, false))
	}
	return result, nil
}
