package services

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/policy"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
)

func (s *Catalog) Resolve(ctx context.Context, reference iam.Reference) (int64, string, error) {
	if reference.Type != policy.Skill {
		return 0, "", problem.NotFound("Resource %s not found", reference.String())
	}
	row, err := s.find(ctx, iam.FromContext(ctx), skill.URI(reference.ID))
	if err != nil {
		return 0, "", err
	}
	return row.NodeID, strconv.FormatInt(row.ID, 10), nil
}

func (s *Catalog) Remove(ctx context.Context, raw pgx.Tx, node int64) error {
	tx := s.store.Bind(raw)
	occupied, err := tx.Occupied(ctx, node)
	if err != nil {
		return err
	}
	if occupied {
		return problem.Conflict("Namespace %s still holds skills or source bindings", s.iam.Tree().Address(node))
	}
	return tx.DeleteTargetRules(ctx, schemas.DeleteTargetRulesParams{TargetType: iam.TypeNode, TargetID: strconv.FormatInt(node, 10)})
}

func (s *Catalog) Relocate(ctx context.Context, raw pgx.Tx, from, to string) error {
	tx := s.store.Bind(raw)
	source, target := skill.Scheme+from, skill.Scheme+to
	rows, err := tx.Relocate(ctx, schemas.RelocateParams{Source: source, Target: target})
	if err != nil {
		return err
	}
	for _, row := range rows {
		previous := source + strings.TrimPrefix(row.URI, target)
		if err := tx.Emit(ctx, domain.Event{Action: "move", URI: row.URI, Node: row.NodeID, Detail: map[string]string{"from": previous}}); err != nil {
			return err
		}
		if err := tx.Enqueue(ctx, domain.Derive{URI: previous}); err != nil {
			return err
		}
		if err := tx.Enqueue(ctx, domain.Derive{URI: row.URI}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Availability) Changed(ctx context.Context, raw pgx.Tx, caller iam.Caller, node int64, name string, value json.RawMessage) error {
	var sharing string
	if name != policy.Sharing || json.Unmarshal(value, &sharing) != nil || sharing == policy.External {
		return nil
	}
	return s.iam.Unshare(ctx, raw, caller, node)
}

func (s *Availability) Explain(ctx context.Context, subject iam.Caller, reference iam.Reference) (any, error) {
	if reference.Type != policy.Skill {
		return nil, nil
	}
	row, err := s.store.Skill(ctx, s.canonical(skill.URI(reference.ID)))
	if postgres.Missing(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	judge, err := s.judge(ctx, subject)
	if err != nil {
		return nil, err
	}
	return judge.verdict(row), nil
}

type grant struct {
	Principal string `json:"principal"`
	Tier      string `json:"tier"`
}

func (s *Availability) Approve(ctx context.Context, raw pgx.Tx, caller iam.Caller, request iam.Request) error {
	if request.Type != policy.Request {
		return nil
	}
	tree := s.iam.Tree()
	located, ok := tree.Node(request.NodeID)
	if !ok {
		return problem.NotFound("Node %d not found", request.NodeID)
	}
	tenant, _ := tree.At(iam.Head(located.Path, 2))
	chosen := grant{Principal: iam.TypeNode + ":" + strconv.FormatInt(tenant.ID, 10), Tier: policy.Optional}
	if len(request.Details) > 0 {
		if err := json.Unmarshal(request.Details, &chosen); err != nil {
			return problem.Invalid("details must be {\"principal\": \"node:<tenant id>\" or \"group:<group id>\", \"tier\": \"optional\", \"enabled\" or \"required\"}")
		}
	}
	if chosen.Tier != policy.Optional && chosen.Tier != policy.Enabled && chosen.Tier != policy.Required {
		return problem.Invalid("tier must be optional, enabled or required")
	}
	kind, value, _ := strings.Cut(chosen.Principal, ":")
	if kind != iam.TypeNode && kind != iam.TypeGroup || kind == iam.TypeNode && value != strconv.FormatInt(tenant.ID, 10) {
		return problem.Invalid("principal must be node:<tenant id> or group:<group id>")
	}
	id, err := strconv.ParseInt(request.ObjectID, 10, 64)
	if err != nil {
		return problem.NotFound("Skill %s not found", request.ObjectID)
	}
	tx := s.store.Bind(raw)
	row, err := tx.SkillByID(ctx, id)
	if postgres.Missing(err) {
		return problem.NotFound("Skill %s not found", request.ObjectID)
	}
	if err != nil {
		return err
	}
	rules := []schemas.PutRuleParams{
		{NodeID: tenant.ID, PrincipalType: kind, PrincipalID: value, TargetType: policy.Skill, TargetID: request.ObjectID, Tier: chosen.Tier},
		{NodeID: tenant.ID, PrincipalType: iam.TypeMember, PrincipalID: request.MemberID, TargetType: policy.Skill, TargetID: request.ObjectID, Tier: policy.Enabled},
	}
	for _, rule := range rules {
		stored, err := tx.PutRule(ctx, rule)
		if err != nil {
			return err
		}
		reference := iam.Reference{Type: "availability", ID: strconv.FormatInt(stored.ID, 10)}
		if err := tx.Record(ctx, caller, "skills.availability.update", tenant.ID, reference, stored); err != nil {
			return err
		}
	}
	return tx.Emit(ctx, domain.Event{Action: "availability", Node: tenant.ID, Detail: map[string]string{"skill": row.URI}})
}
