package services

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/skill"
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
	encoder    *encoder.Client
}

type ruling struct {
	actor    string
	platform bool
	approve  bool
	comment  string
}

func (s *Review) Annotate(ctx context.Context, in domain.Annotate) error {
	uri, id := in.URI, in.Version
	owner, err := s.store.Skill(ctx, uri)
	if postgres.Missing(err) {
		return nil
	}
	if err != nil {
		return err
	}
	v, err := s.store.Version(ctx, uri, id)
	if postgres.Missing(err) || err == nil && v.State != skill.Draft {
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
	similar := encoder.Duplicates{Duplicates: []encoder.Duplicate{}}
	if s.encoder != nil {
		doc := c.Document
		similar, err = s.encoder.Duplicates(ctx, encoder.Draft{URI: uri, Name: doc.Name, Description: doc.Description, Body: doc.Body})
		if err != nil {
			return fmt.Errorf("查近似重复失败：%w", err)
		}
	}
	findings = append(domain.Scan(c), findings...)
	return s.change(ctx, uri, func(tx *repositories.Tx, current schemas.Skill) error {
		moved, err := tx.SetState(ctx, schemas.SetStateParams{State: skill.Review, SkillURI: uri, ID: id, States: []string{skill.Draft}})
		if err != nil || moved == 0 {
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
		automated := schemas.InsertReviewParams{SkillURI: uri, VersionID: zeronull.Text(id), Actor: domain.System}
		automated.Kind, automated.Verdict = "duplicates", verdict
		if err := record(ctx, tx, automated, similar); err != nil {
			return err
		}
		automated.Kind, automated.Verdict = "scan", scanned(findings)
		if err := record(ctx, tx, automated, map[string]any{"findings": empty(findings)}); err != nil {
			return err
		}
		if err := tx.Emit(ctx, domain.Event{Actor: domain.System, Action: "annotate", URI: uri, Version: id}); err != nil {
			return err
		}
		automatic, err := s.automatic(ctx, current, findings)
		if err != nil || !automatic {
			return err
		}
		v.State = skill.Review
		return s.apply(ctx, tx, current, v, ruling{actor: domain.System, approve: true, comment: "按审核策略自动通过"})
	})
}

func record(ctx context.Context, tx *repositories.Tx, r schemas.InsertReviewParams, detail any) error {
	r.Detail, _ = json.Marshal(detail)
	return tx.InsertReview(ctx, r)
}

func scanned(findings []domain.Finding) string {
	switch {
	case domain.Severe(findings):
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

func (s *Review) automatic(ctx context.Context, owner schemas.Skill, findings []domain.Finding) (bool, error) {
	if owner.Visibility == skill.Public || domain.Severe(findings) {
		return false, nil
	}
	policy, err := s.namespaces.policy(ctx, owner.URI)
	return policy.Review == Automatic, err
}

func (s *Review) apply(ctx context.Context, tx *repositories.Tx, owner schemas.Skill, v schemas.Version, r ruling) error {
	state, verdict, action := skill.Rejected, rejected, "reject"
	if r.approve {
		state, verdict, action = skill.Published, approved, "approve"
	}
	kind := "decision"
	if r.platform {
		kind = "platform"
	}
	moved, err := tx.SetState(ctx, schemas.SetStateParams{State: state, SkillURI: owner.URI, ID: v.ID, States: []string{skill.Review}})
	if err != nil {
		return err
	}
	if moved == 0 {
		return conflict("版本 %s 不在待审核状态", v.ID)
	}
	decision := schemas.InsertReviewParams{SkillURI: owner.URI, VersionID: zeronull.Text(v.ID), Kind: kind, Verdict: verdict, Actor: r.actor}
	if err := record(ctx, tx, decision, map[string]string{"comment": r.comment}); err != nil {
		return err
	}
	if err := tx.Emit(ctx, domain.Event{Actor: r.actor, Action: action, URI: owner.URI, Version: v.ID}); err != nil {
		return err
	}
	if !r.approve {
		return nil
	}
	return s.advance(ctx, tx, r.actor, owner, v)
}

func (s *Review) advance(ctx context.Context, tx *repositories.Tx, actor string, owner schemas.Skill, v schemas.Version) error {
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
	return s.release.Move(ctx, tx, actor, owner, schemas.Channel{Name: channel, VersionID: v.ID})
}

func (s *Review) certify(ctx context.Context, tx *repositories.Tx, owner schemas.Skill, v schemas.Version, r ruling) error {
	reviewed, err := tx.PlatformApproved(ctx, owner.URI, v.ID)
	if err != nil {
		return err
	}
	if reviewed {
		return conflict("版本 %s 已经过平台审核", v.ID)
	}
	verdict := rejected
	if r.approve {
		verdict = approved
	}
	platform := schemas.InsertReviewParams{SkillURI: owner.URI, VersionID: zeronull.Text(v.ID), Kind: "platform", Verdict: verdict, Actor: r.actor}
	if err := record(ctx, tx, platform, map[string]string{"comment": r.comment}); err != nil {
		return err
	}
	return tx.Emit(ctx, domain.Event{Actor: r.actor, Action: "certify", URI: owner.URI, Version: v.ID, Detail: map[string]string{"verdict": verdict}})
}

func (s *Review) publicize(ctx context.Context, tx *repositories.Tx, actor string, owner schemas.Skill, versions []string) ([]string, error) {
	channels, err := tx.Channels(ctx, owner.URI)
	if err != nil {
		return nil, err
	}
	for _, c := range channels {
		if !slices.Contains(versions, c.VersionID) {
			return nil, conflict("通道 %s 现在指向版本 %s，不在这次审核的版本里，请重新查看后再审批", c.Name, c.VersionID)
		}
	}
	covered := slices.Compact(slices.Sorted(slices.Values(versions)))
	for _, id := range covered {
		v, err := tx.Version(ctx, owner.URI, id)
		if postgres.Missing(err) {
			return nil, unprocessable("技能 %s 没有版本 %s", owner.URI, id)
		}
		if err != nil {
			return nil, err
		}
		if v.State != skill.Published {
			return nil, conflict("版本 %s 是 %s，只有已发布的版本能随 public 请求审核", id, v.State)
		}
		reviewed, err := tx.PlatformApproved(ctx, owner.URI, id)
		if err != nil {
			return nil, err
		}
		if reviewed {
			continue
		}
		platform := schemas.InsertReviewParams{SkillURI: owner.URI, VersionID: zeronull.Text(id), Kind: "platform", Verdict: approved, Actor: actor}
		if err := record(ctx, tx, platform, map[string]string{"comment": "随 public 请求一并审核"}); err != nil {
			return nil, err
		}
	}
	next := owner
	next.Visibility, next.Requested = skill.Public, ""
	if err := save(ctx, tx, next); err != nil {
		return nil, err
	}
	return empty(covered), tx.Emit(ctx, domain.Event{Actor: actor, Action: "visibility", URI: owner.URI, Detail: map[string]string{"visibility": skill.Public, "previous": owner.Visibility}})
}

func (s *Review) Queue(ctx context.Context, caller access.Caller) (models.Approvals, error) {
	prefixes, err := s.prefixes(ctx, caller, access.Admin)
	if err != nil {
		return models.Approvals{}, err
	}
	everything, paths := access.Coverage(prefixes)
	rows, err := s.store.Pending(ctx, schemas.PendingParams{Caller: caller.User, Everything: everything, Paths: paths, Reviewer: caller.Reviewer})
	if err != nil {
		return models.Approvals{}, err
	}
	queue := models.Approvals{Approvals: []models.Approval{}}
	for _, r := range rows {
		queue.Approvals = append(queue.Approvals, models.Approval{URI: r.SkillURI, Version: r.ID, Label: r.Label, Visibility: r.Visibility, Scan: r.Scan, CreatedBy: r.CreatedBy, CreatedAt: r.CreatedAt})
	}
	if !caller.Reviewer {
		return queue, nil
	}
	requested, err := s.store.Requested(ctx)
	for _, r := range requested {
		queue.Approvals = append(queue.Approvals, models.Approval{URI: r.URI, Visibility: r.Requested, CreatedBy: r.Actor, CreatedAt: r.At})
	}
	return queue, err
}

func (s *Review) Decide(ctx context.Context, caller access.Caller, in models.DecideVersionInput) (models.Version, error) {
	uri := in.URI()
	_, role, err := s.visible(ctx, caller, uri)
	if err != nil {
		return models.Version{}, err
	}
	r := ruling{actor: caller.User, platform: caller.Reviewer, approve: in.Body.Decision == approved, comment: in.Body.Comment}
	var decided schemas.Version
	err = s.change(ctx, uri, func(tx *repositories.Tx, owner schemas.Skill) error {
		v, err := s.version(ctx, tx.Queries, uri, in.Version)
		if err != nil {
			return err
		}
		switch {
		case owner.Visibility == skill.Public:
			if !caller.Reviewer {
				return forbidden("public 技能的每个版本都要平台审核员审批")
			}
		case role < access.Admin:
			return forbidden("审批需要 %s 的 admin 权限", skill.Path(uri))
		}
		decided = v
		if v.State == skill.Published && owner.Visibility == skill.Public {
			return s.certify(ctx, tx, owner, v, r)
		}
		decided.State = skill.Rejected
		if r.approve {
			decided.State = skill.Published
		}
		return s.apply(ctx, tx, owner, v, r)
	})
	if err != nil {
		return models.Version{}, err
	}
	return versionOf(decided), nil
}

func (s *Review) SetVisibility(ctx context.Context, caller access.Caller, in models.VisibilityInput) (models.Skill, error) {
	uri, target := in.URI(), in.Body.Visibility
	if err := skill.CheckVisibility(target); err != nil {
		return models.Skill{}, Invalid(err)
	}
	if _, err := s.permit(ctx, caller, uri, access.Admin); err != nil {
		return models.Skill{}, err
	}
	err := s.change(ctx, uri, func(tx *repositories.Tx, owner schemas.Skill) error {
		request := func(requested, verdict string) error {
			next := owner
			next.Requested = zeronull.Text(requested)
			if err := save(ctx, tx, next); err != nil {
				return err
			}
			return tx.Emit(ctx, domain.Event{Actor: caller.User, Action: "request", URI: uri, Detail: map[string]string{"visibility": skill.Public, "verdict": verdict}})
		}
		switch {
		case target == owner.Visibility && owner.Requested == "":
			return nil
		case target == owner.Visibility:
			return request("", "withdrawn")
		case target != skill.Public:
			next := owner
			next.Visibility, next.Requested = target, ""
			if err := save(ctx, tx, next); err != nil {
				return err
			}
			return tx.Emit(ctx, domain.Event{Actor: caller.User, Action: "visibility", URI: uri, Detail: map[string]string{"visibility": target, "previous": owner.Visibility}})
		}
		return request(skill.Public, "requested")
	})
	if err != nil {
		return models.Skill{}, err
	}
	updated, err := s.store.Skill(ctx, uri)
	return skillOf(updated), err
}

func (s *Review) DecideVisibility(ctx context.Context, caller access.Caller, in models.DecideSkillInput) (models.Skill, error) {
	uri, clearance := in.URI(), in.Body
	if !caller.Reviewer {
		return models.Skill{}, forbidden("只有平台审核员能审批 public 请求")
	}
	err := s.change(ctx, uri, func(tx *repositories.Tx, owner schemas.Skill) error {
		if owner.Requested == "" {
			return conflict("技能 %s 没有待审核的可见性请求", uri)
		}
		detail := map[string]any{"visibility": string(owner.Requested), "comment": clearance.Comment}
		verdict := rejected
		if clearance.Decision == approved {
			verdict = approved
			versions, err := s.publicize(ctx, tx, caller.User, owner, clearance.Versions)
			if err != nil {
				return err
			}
			detail["versions"] = versions
		} else {
			next := owner
			next.Requested = ""
			if err := save(ctx, tx, next); err != nil {
				return err
			}
			if err := tx.Emit(ctx, domain.Event{Actor: caller.User, Action: "request", URI: uri, Detail: map[string]string{"visibility": string(owner.Requested), "verdict": rejected}}); err != nil {
				return err
			}
		}
		return record(ctx, tx, schemas.InsertReviewParams{SkillURI: uri, Kind: "visibility", Verdict: verdict, Actor: caller.User}, detail)
	})
	if err != nil {
		return models.Skill{}, err
	}
	updated, err := s.store.Skill(ctx, uri)
	return skillOf(updated), err
}
