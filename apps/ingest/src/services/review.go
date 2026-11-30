package services

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/events"
	domain "github.com/opendesign-os/skillroute/apps/ingest/src/domain/services"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/database"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/external"
	"github.com/opendesign-os/skillroute/apps/ingest/src/models"
	"github.com/opendesign-os/skillroute/apps/ingest/src/queries"
	"github.com/opendesign-os/skillroute/apps/ingest/src/repositories"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
)

const (
	approved = "approved"
	rejected = "rejected"
)

type Review struct {
	*base
	metadata   *Metadata
	namespaces *Namespaces
	release    *Release
	encoder    *external.Encoder
	personal   bool
}

type ruling struct {
	actor    string
	platform bool
	approve  bool
	comment  string
}

func (s *Review) Annotate(ctx context.Context, uri, id string) error {
	owner, err := s.store.Skill(ctx, uri)
	if database.Missing(err) {
		return nil
	}
	if err != nil {
		return err
	}
	v, err := s.store.Version(ctx, uri, id)
	if database.Missing(err) || err == nil && v.State != entities.Draft {
		return nil
	}
	if err != nil {
		return err
	}
	files, err := s.files(ctx, uri, id)
	if err != nil {
		return err
	}
	c, err := s.load(ctx, uri, files)
	if err != nil {
		return err
	}
	generated, findings, err := s.metadata.Generate(ctx, owner, c)
	if err != nil {
		return err
	}
	similar := external.Duplicates{Duplicates: []external.Duplicate{}}
	if s.encoder != nil {
		doc := c.Document
		similar, err = s.encoder.Duplicates(ctx, external.Draft{URI: uri, Name: doc.Name, Description: doc.Description, Body: doc.Body})
		if err != nil {
			return fmt.Errorf("查近似重复失败：%w", err)
		}
	}
	findings = append(domain.Scan(c), findings...)
	return s.change(ctx, uri, func(tx *repositories.Tx, current models.Skill) error {
		moved, err := tx.SetState(ctx, uri, id, entities.Review, entities.Draft)
		if err != nil || !moved {
			return err
		}
		encoded, _ := json.Marshal(generated)
		if err := tx.SetAnnotation(ctx, uri, id, encoded); err != nil {
			return err
		}
		verdict := "pass"
		if len(similar.Duplicates) > 0 {
			verdict = "warn"
		}
		if err := record(ctx, tx, uri, id, "duplicates", verdict, similar); err != nil {
			return err
		}
		if err := record(ctx, tx, uri, id, "scan", scanned(findings), map[string]any{"findings": empty(findings)}); err != nil {
			return err
		}
		if err := tx.Emit(ctx, events.Event{Actor: entities.System, Action: "annotate", URI: uri, Version: id}); err != nil {
			return err
		}
		automatic, err := s.automatic(ctx, current, findings)
		if err != nil || !automatic {
			return err
		}
		v.State = entities.Review
		return s.apply(ctx, tx, current, v, ruling{actor: entities.System, platform: s.personal, approve: true, comment: "按审核策略自动通过"})
	})
}

func record(ctx context.Context, tx *repositories.Tx, uri, version, kind, verdict string, detail any) error {
	encoded, _ := json.Marshal(detail)
	return tx.InsertReview(ctx, models.Review{SkillURI: uri, VersionID: zeronull.Text(version), Kind: kind, Verdict: verdict, Detail: encoded, Actor: entities.System})
}

func scanned(findings []value_objects.Finding) string {
	switch {
	case value_objects.Severe(findings):
		return "fail"
	case len(findings) > 0:
		return "warn"
	}
	return "pass"
}

func empty[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

func (s *Review) automatic(ctx context.Context, owner models.Skill, findings []value_objects.Finding) (bool, error) {
	if s.personal {
		return true, nil
	}
	if owner.Visibility == entities.Public || value_objects.Severe(findings) {
		return false, nil
	}
	policy, err := s.namespaces.policy(ctx, owner.URI)
	return policy.Review == Automatic, err
}

func (s *Review) apply(ctx context.Context, tx *repositories.Tx, owner models.Skill, v models.Version, r ruling) error {
	state, verdict, action := entities.Rejected, rejected, "reject"
	if r.approve {
		state, verdict, action = entities.Published, approved, "approve"
	}
	kind := "decision"
	if r.platform {
		kind = "platform"
	}
	moved, err := tx.SetState(ctx, owner.URI, v.ID, state, entities.Review)
	if err != nil {
		return err
	}
	if !moved {
		return conflict("版本 %s 不在待审核状态", v.ID)
	}
	detail, _ := json.Marshal(map[string]string{"comment": r.comment})
	err = tx.InsertReview(ctx, models.Review{SkillURI: owner.URI, VersionID: zeronull.Text(v.ID), Kind: kind, Verdict: verdict, Detail: detail, Actor: r.actor})
	if err != nil {
		return err
	}
	if err := tx.Emit(ctx, events.Event{Actor: r.actor, Action: action, URI: owner.URI, Version: v.ID}); err != nil {
		return err
	}
	if !r.approve {
		return nil
	}
	return s.advance(ctx, tx, r.actor, owner, v)
}

func (s *Review) advance(ctx context.Context, tx *repositories.Tx, actor string, owner models.Skill, v models.Version) error {
	channel := origin(v).Channel
	current, err := tx.Channel(ctx, owner.URI, channel)
	if err != nil {
		return err
	}
	if current != "" && current != v.ID {
		newer, err := tx.Version(ctx, owner.URI, current)
		if err != nil {
			return err
		}
		if newer.CreatedAt.After(v.CreatedAt) {
			return nil
		}
	}
	return s.release.Move(ctx, tx, actor, owner, v.ID, channel)
}

func (s *Review) publicize(ctx context.Context, tx *repositories.Tx, actor string, owner models.Skill) ([]string, error) {
	channels, err := tx.Channels(ctx, owner.URI)
	if err != nil {
		return nil, err
	}
	detail, _ := json.Marshal(map[string]string{"comment": "随 public 请求一并审核"})
	covered := []string{}
	for _, c := range channels {
		if slices.Contains(covered, c.VersionID) {
			continue
		}
		v, err := tx.Version(ctx, owner.URI, c.VersionID)
		if err != nil {
			return nil, err
		}
		if v.State != entities.Published {
			continue
		}
		reviewed, err := tx.PlatformApproved(ctx, owner.URI, v.ID)
		if err != nil {
			return nil, err
		}
		if !reviewed {
			err := tx.InsertReview(ctx, models.Review{SkillURI: owner.URI, VersionID: zeronull.Text(v.ID), Kind: "platform", Verdict: approved, Detail: detail, Actor: actor})
			if err != nil {
				return nil, err
			}
		}
		covered = append(covered, v.ID)
	}
	if err := tx.UpdateSkill(ctx, owner.URI, map[string]any{"visibility": entities.Public, "requested": nil}); err != nil {
		return nil, err
	}
	return covered, tx.Emit(ctx, events.Event{Actor: actor, Action: "visibility", URI: owner.URI, Detail: map[string]string{"visibility": entities.Public, "previous": owner.Visibility}})
}

func (s *Review) Queue(ctx context.Context, caller entities.Caller) (schemas.Approvals, error) {
	prefixes, err := s.prefixes(ctx, caller, value_objects.Admin)
	if err != nil {
		return schemas.Approvals{}, err
	}
	rows, err := s.store.Pending(ctx, queries.Deciders{Reviewer: caller.Reviewer, Caller: caller.User, Prefixes: prefixes})
	if err != nil {
		return schemas.Approvals{}, err
	}
	queue := schemas.Approvals{Approvals: []schemas.Approval{}}
	for _, r := range rows {
		queue.Approvals = append(queue.Approvals, schemas.Approval{URI: r.SkillURI, Version: r.ID, Visibility: r.Visibility, CreatedAt: r.CreatedAt})
	}
	if !caller.Reviewer {
		return queue, nil
	}
	requested, err := s.store.Requested(ctx)
	for _, r := range requested {
		queue.Approvals = append(queue.Approvals, schemas.Approval{URI: r.URI, Visibility: string(r.Requested)})
	}
	return queue, err
}

func (s *Review) Decide(ctx context.Context, caller entities.Caller, uri, id string, decision schemas.Decision) (schemas.Version, error) {
	_, role, err := s.visible(ctx, caller, uri)
	if err != nil {
		return schemas.Version{}, err
	}
	v, err := s.version(ctx, s.store.Queries, uri, id)
	if err != nil {
		return schemas.Version{}, err
	}
	approve := decision.Decision == approved
	err = s.change(ctx, uri, func(tx *repositories.Tx, owner models.Skill) error {
		switch {
		case owner.Visibility == entities.Public:
			if !caller.Reviewer {
				return forbidden("public 技能的每个版本都要平台审核员审批")
			}
		case role < value_objects.Admin:
			return forbidden("审批需要 %s 的 admin 权限", value_objects.Path(uri))
		}
		return s.apply(ctx, tx, owner, v, ruling{actor: caller.User, platform: caller.Reviewer, approve: approve, comment: decision.Comment})
	})
	if err != nil {
		return schemas.Version{}, err
	}
	v.State = entities.Rejected
	if approve {
		v.State = entities.Published
	}
	return versionOf(v), nil
}

func (s *Review) SetVisibility(ctx context.Context, caller entities.Caller, uri, target string) (schemas.Skill, error) {
	if err := entities.CheckVisibility(target); err != nil {
		return schemas.Skill{}, Invalid(err)
	}
	if _, err := s.permit(ctx, caller, uri, value_objects.Admin, "修改可见性"); err != nil {
		return schemas.Skill{}, err
	}
	err := s.change(ctx, uri, func(tx *repositories.Tx, owner models.Skill) error {
		request := func(requested, verdict string) error {
			if err := tx.UpdateSkill(ctx, uri, map[string]any{"requested": zeronull.Text(requested)}); err != nil {
				return err
			}
			return tx.Emit(ctx, events.Event{Actor: caller.User, Action: "request", URI: uri, Detail: map[string]string{"visibility": entities.Public, "verdict": verdict}})
		}
		switch {
		case target == owner.Visibility && owner.Requested == "":
			return nil
		case target == owner.Visibility:
			return request("", "withdrawn")
		case target != entities.Public:
			if err := tx.UpdateSkill(ctx, uri, map[string]any{"visibility": target, "requested": nil}); err != nil {
				return err
			}
			return tx.Emit(ctx, events.Event{Actor: caller.User, Action: "visibility", URI: uri, Detail: map[string]string{"visibility": target, "previous": owner.Visibility}})
		case caller.Reviewer:
			_, err := s.publicize(ctx, tx, caller.User, owner)
			return err
		}
		return request(entities.Public, "requested")
	})
	if err != nil {
		return schemas.Skill{}, err
	}
	updated, err := s.store.Skill(ctx, uri)
	return skillOf(updated), err
}

func (s *Review) DecideVisibility(ctx context.Context, caller entities.Caller, uri string, decision schemas.Decision) (schemas.Skill, error) {
	if !caller.Reviewer {
		return schemas.Skill{}, forbidden("只有平台审核员能审批 public 请求")
	}
	err := s.change(ctx, uri, func(tx *repositories.Tx, owner models.Skill) error {
		if owner.Requested == "" {
			return conflict("技能 %s 没有待审核的可见性请求", uri)
		}
		detail := map[string]any{"visibility": string(owner.Requested), "comment": decision.Comment}
		verdict := rejected
		if decision.Decision == approved {
			verdict = approved
			versions, err := s.publicize(ctx, tx, caller.User, owner)
			if err != nil {
				return err
			}
			detail["versions"] = versions
		} else {
			if err := tx.UpdateSkill(ctx, uri, map[string]any{"requested": nil}); err != nil {
				return err
			}
			if err := tx.Emit(ctx, events.Event{Actor: caller.User, Action: "request", URI: uri, Detail: map[string]string{"visibility": string(owner.Requested), "verdict": rejected}}); err != nil {
				return err
			}
		}
		encoded, _ := json.Marshal(detail)
		return tx.InsertReview(ctx, models.Review{SkillURI: uri, Kind: "visibility", Verdict: verdict, Detail: encoded, Actor: caller.User})
	})
	if err != nil {
		return schemas.Skill{}, err
	}
	updated, err := s.store.Skill(ctx, uri)
	return skillOf(updated), err
}
