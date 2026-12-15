package services

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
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
	encoder    *encoder.ClientWithResponses
	detector   domain.Detector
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
	version, err := s.store.Version(ctx, schemas.VersionParams{SkillURI: uri, ID: id})
	if postgres.Missing(err) || err == nil && version.State != skill.Draft {
		return nil
	}
	if err != nil {
		return err
	}
	files, err := s.files(ctx, schemas.FilesParams{SkillURI: uri, VersionID: id})
	if err != nil {
		return err
	}
	parsed, err := s.load(ctx, uri, files)
	if err != nil {
		return err
	}
	generated, findings, err := s.metadata.generate(ctx, owner, parsed)
	if err != nil {
		return err
	}
	similar := encoder.Duplicates{}
	if s.encoder != nil {
		document := parsed.Document
		response, err := s.encoder.FindDuplicatesWithResponse(ctx, encoder.Draft{URI: uri, Name: document.Name, Description: document.Description, Body: document.Body})
		switch {
		case err != nil:
			return fmt.Errorf("find duplicates: %w", err)
		case response.JSON200 == nil:
			return errors.New("find duplicates: the encoder returned no JSON body")
		}
		similar = *response.JSON200
	}
	scan, err := domain.Scan(ctx, parsed, s.detector)
	if err != nil {
		return err
	}
	findings = append(scan, findings...)
	return s.change(ctx, uri, func(tx *repositories.Tx, current schemas.Skill) error {
		moved, err := tx.SetState(ctx, schemas.SetStateParams{State: skill.Review, SkillURI: uri, ID: id, States: []string{skill.Draft}})
		if err != nil || moved == 0 {
			return err
		}
		encoded, _ := json.Marshal(generated)
		if err := tx.SetAnnotation(ctx, schemas.SetAnnotationParams{SkillURI: uri, ID: id, Annotation: encoded}); err != nil {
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
		if err := record(ctx, tx, automated, map[string]any{"findings": findings}); err != nil {
			return err
		}
		if err := tx.Emit(ctx, domain.Event{Actor: domain.System, Action: "annotate", URI: uri, Version: id}); err != nil {
			return err
		}
		exempt, err := s.exempt(ctx, current, findings)
		if err != nil || !exempt {
			return err
		}
		version.State = skill.Review
		return s.apply(ctx, tx, current, version, ruling{actor: domain.System, approve: true, comment: "Approved automatically by the review policy"})
	})
}

func record(ctx context.Context, tx *repositories.Tx, review schemas.InsertReviewParams, detail any) error {
	review.Detail, _ = json.Marshal(detail)
	return tx.InsertReview(ctx, review)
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

func (s *Review) exempt(ctx context.Context, owner schemas.Skill, findings []domain.Finding) (bool, error) {
	if owner.Visibility == skill.Public || domain.Severe(findings) {
		return false, nil
	}
	policy, err := s.namespaces.policy(ctx, owner.URI)
	return policy.Review == automatic, err
}

func (s *Review) apply(ctx context.Context, tx *repositories.Tx, owner schemas.Skill, version schemas.Version, judgment ruling) error {
	state, verdict, action := skill.Rejected, rejected, "reject"
	if judgment.approve {
		state, verdict, action = skill.Published, approved, "approve"
	}
	kind := "decision"
	if judgment.platform {
		kind = "platform"
	}
	moved, err := tx.SetState(ctx, schemas.SetStateParams{State: state, SkillURI: owner.URI, ID: version.ID, States: []string{skill.Review}})
	if err != nil {
		return err
	}
	if moved == 0 {
		return problem.Conflict("Version %s is not awaiting review", version.ID)
	}
	decision := schemas.InsertReviewParams{SkillURI: owner.URI, VersionID: zeronull.Text(version.ID), Kind: kind, Verdict: verdict, Actor: judgment.actor}
	if err := record(ctx, tx, decision, map[string]string{"comment": judgment.comment}); err != nil {
		return err
	}
	if err := tx.Emit(ctx, domain.Event{Actor: judgment.actor, Action: action, URI: owner.URI, Version: version.ID}); err != nil {
		return err
	}
	if !judgment.approve {
		return nil
	}
	return s.advance(ctx, tx, judgment.actor, owner, version)
}

func (s *Review) advance(ctx context.Context, tx *repositories.Tx, actor string, owner schemas.Skill, version schemas.Version) error {
	channel := origin(version).Channel
	current, err := tx.Channel(ctx, schemas.ChannelParams{SkillURI: owner.URI, Name: channel})
	if err != nil {
		return err
	}
	if current != "" && current != version.ID {
		newer, err := tx.Version(ctx, schemas.VersionParams{SkillURI: owner.URI, ID: current})
		if err != nil {
			return err
		}
		if newer.CreatedAt.After(version.CreatedAt) {
			return nil
		}
	}
	return s.release.move(ctx, tx, actor, owner, schemas.Channel{Name: channel, VersionID: version.ID})
}

func (s *Review) certify(ctx context.Context, tx *repositories.Tx, owner schemas.Skill, version schemas.Version, judgment ruling) error {
	reviewed, err := tx.PlatformApproved(ctx, schemas.PlatformApprovedParams{SkillURI: owner.URI, VersionID: version.ID})
	if err != nil {
		return err
	}
	if reviewed {
		return problem.Conflict("Version %s has already been reviewed by the platform", version.ID)
	}
	verdict := rejected
	if judgment.approve {
		verdict = approved
	}
	platform := schemas.InsertReviewParams{SkillURI: owner.URI, VersionID: zeronull.Text(version.ID), Kind: "platform", Verdict: verdict, Actor: judgment.actor}
	if err := record(ctx, tx, platform, map[string]string{"comment": judgment.comment}); err != nil {
		return err
	}
	return tx.Emit(ctx, domain.Event{Actor: judgment.actor, Action: "certify", URI: owner.URI, Version: version.ID, Detail: map[string]string{"verdict": verdict}})
}

func (s *Review) publicize(ctx context.Context, tx *repositories.Tx, actor string, owner schemas.Skill, versions []string) ([]string, error) {
	channels, err := tx.Channels(ctx, owner.URI)
	if err != nil {
		return nil, err
	}
	for _, channel := range channels {
		if !slices.Contains(versions, channel.VersionID) {
			return nil, problem.Conflict("Channel %s now points to version %s, which is not among the reviewed versions; review again before deciding", channel.Name, channel.VersionID)
		}
	}
	covered := slices.Compact(slices.Sorted(slices.Values(versions)))
	for _, id := range covered {
		version, err := tx.Version(ctx, schemas.VersionParams{SkillURI: owner.URI, ID: id})
		if postgres.Missing(err) {
			return nil, problem.Invalid("Skill %s has no version %s", owner.URI, id)
		}
		if err != nil {
			return nil, err
		}
		if version.State != skill.Published {
			return nil, problem.Conflict("Version %s is %s; only published versions can be reviewed with a public request", id, version.State)
		}
		reviewed, err := tx.PlatformApproved(ctx, schemas.PlatformApprovedParams{SkillURI: owner.URI, VersionID: id})
		if err != nil {
			return nil, err
		}
		if reviewed {
			continue
		}
		platform := schemas.InsertReviewParams{SkillURI: owner.URI, VersionID: zeronull.Text(id), Kind: "platform", Verdict: approved, Actor: actor}
		if err := record(ctx, tx, platform, map[string]string{"comment": "Reviewed with the public request"}); err != nil {
			return nil, err
		}
	}
	next := owner
	next.Visibility, next.Requested = skill.Public, ""
	if err := save(ctx, tx, next); err != nil {
		return nil, err
	}
	return covered, tx.Emit(ctx, domain.Event{Actor: actor, Action: "visibility", URI: owner.URI, Detail: map[string]string{"visibility": skill.Public, "previous": owner.Visibility}})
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
	queue := models.Approvals{}
	for _, row := range rows {
		queue.Approvals = append(queue.Approvals, models.Approval{URI: row.SkillURI, Version: row.ID, Label: row.Label, Visibility: row.Visibility, Scan: row.Scan, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt})
	}
	if !caller.Reviewer {
		return queue, nil
	}
	requested, err := s.store.Requested(ctx)
	for _, row := range requested {
		queue.Approvals = append(queue.Approvals, models.Approval{URI: row.URI, Visibility: row.Requested, CreatedBy: row.Actor, CreatedAt: row.At})
	}
	return queue, err
}

func (s *Review) Decide(ctx context.Context, caller access.Caller, in models.DecideVersionInput) (models.Version, error) {
	uri := in.URI()
	_, role, err := s.visible(ctx, caller, uri)
	if err != nil {
		return models.Version{}, err
	}
	judgment := ruling{actor: caller.User, platform: caller.Reviewer, approve: in.Body.Decision == approved, comment: in.Body.Comment}
	var decided schemas.Version
	err = s.change(ctx, uri, func(tx *repositories.Tx, owner schemas.Skill) error {
		version, err := s.version(ctx, tx.Queries, schemas.VersionParams{SkillURI: uri, ID: in.Version})
		if err != nil {
			return err
		}
		switch {
		case owner.Visibility == skill.Public:
			if !caller.Reviewer {
				return problem.Forbidden("Every version of a public skill must be approved by a platform reviewer")
			}
		case role < access.Admin:
			return problem.Forbidden("Approving requires admin permission on %s", skill.Path(uri))
		}
		decided = version
		if version.State == skill.Published && owner.Visibility == skill.Public {
			return s.certify(ctx, tx, owner, version, judgment)
		}
		decided.State = skill.Rejected
		if judgment.approve {
			decided.State = skill.Published
		}
		return s.apply(ctx, tx, owner, version, judgment)
	})
	if err != nil {
		return models.Version{}, err
	}
	return versionOf(decided), nil
}

func (s *Review) SetVisibility(ctx context.Context, caller access.Caller, in models.VisibilityInput) (models.Skill, error) {
	uri, target := in.URI(), in.Body.Visibility
	if err := skill.CheckVisibility(target); err != nil {
		return models.Skill{}, problem.Invalid("%v", err)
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
		return models.Skill{}, problem.Forbidden("Only platform reviewers can decide public requests")
	}
	err := s.change(ctx, uri, func(tx *repositories.Tx, owner schemas.Skill) error {
		if owner.Requested == "" {
			return problem.Conflict("Skill %s has no pending visibility request", uri)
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
