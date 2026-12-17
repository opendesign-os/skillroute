package services

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/policy"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
)

const (
	approved  = "approved"
	rejected  = "rejected"
	automatic = "auto"
)

type Review struct {
	*base
	metadata *Metadata
	release  *Release
	encoder  *encoder.ClientWithResponses
	detector domain.Detector
}

type ruling struct {
	caller   iam.Caller
	platform bool
	approve  bool
	comment  string
}

func (r ruling) author() string {
	if r.caller.Principal().Type == iam.TypeSystem && r.caller.Account == "" {
		return domain.System
	}
	return author(r.caller)
}

func (s *Review) Annotate(ctx context.Context, in domain.Annotate) error {
	uri, id := in.URI, in.Version
	row, err := s.store.Skill(ctx, uri)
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
	generated, findings, err := s.metadata.generate(ctx, row, parsed)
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
		automated := schemas.InsertReviewParams{SkillURI: uri, VersionID: zeronull.Text(id), CreatedBy: domain.System}
		automated.Kind, automated.Verdict = "duplicates", verdict
		if err := record(ctx, tx, automated, similar); err != nil {
			return err
		}
		automated.Kind, automated.Verdict = "scan", scanned(findings)
		if err := record(ctx, tx, automated, map[string]any{"findings": findings}); err != nil {
			return err
		}
		if err := tx.Emit(ctx, domain.Event{Action: "annotate", URI: uri, Version: id, Node: current.NodeID}); err != nil {
			return err
		}
		exempt, err := s.exempt(ctx, current, findings)
		if err != nil || !exempt {
			return err
		}
		version.State = skill.Review
		return s.apply(ctx, tx, current, version, ruling{approve: true, comment: "Approved automatically by the review setting"})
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

func (s *Review) exempt(ctx context.Context, row schemas.Skill, findings []domain.Finding) (bool, error) {
	if row.Visibility == skill.Public || domain.Severe(findings) {
		return false, nil
	}
	var review string
	err := s.setting(ctx, row.NodeID, policy.Review, &review)
	return review == automatic, err
}

func (s *Review) apply(ctx context.Context, tx *repositories.Tx, row schemas.Skill, version schemas.Version, judgment ruling) error {
	state, verdict, action := skill.Rejected, rejected, "reject"
	if judgment.approve {
		state, verdict, action = skill.Published, approved, "approve"
	}
	kind := "decision"
	if judgment.platform {
		kind = "platform"
	}
	moved, err := tx.SetState(ctx, schemas.SetStateParams{State: state, SkillURI: row.URI, ID: version.ID, States: []string{skill.Review}})
	if err != nil {
		return err
	}
	if moved == 0 {
		return problem.Conflict("Version %s is not awaiting review", version.ID)
	}
	decision := schemas.InsertReviewParams{SkillURI: row.URI, VersionID: zeronull.Text(version.ID), Kind: kind, Verdict: verdict, CreatedBy: judgment.author()}
	detail := map[string]string{"comment": judgment.comment}
	if err := record(ctx, tx, decision, detail); err != nil {
		return err
	}
	if err := tx.Record(ctx, judgment.caller, "skills.versions."+action, row.NodeID, reference(row, version.ID), detail); err != nil {
		return err
	}
	if err := tx.Emit(ctx, domain.Event{Action: action, URI: row.URI, Version: version.ID, Node: row.NodeID}); err != nil {
		return err
	}
	if !judgment.approve {
		return nil
	}
	return s.advance(ctx, tx, judgment.caller, row, version)
}

func (s *Review) advance(ctx context.Context, tx *repositories.Tx, caller iam.Caller, row schemas.Skill, version schemas.Version) error {
	channel := origin(version).Channel
	current, err := tx.Channel(ctx, schemas.ChannelParams{SkillURI: row.URI, Name: channel})
	if err != nil {
		return err
	}
	if current != "" && current != version.ID {
		newer, err := tx.Version(ctx, schemas.VersionParams{SkillURI: row.URI, ID: current})
		if err != nil {
			return err
		}
		if newer.CreatedAt.After(version.CreatedAt) {
			return nil
		}
	}
	return s.release.move(ctx, tx, caller, row, schemas.Channel{Name: channel, VersionID: version.ID})
}

func (s *Review) certify(ctx context.Context, tx *repositories.Tx, row schemas.Skill, version schemas.Version, judgment ruling) error {
	reviewed, err := tx.PlatformApproved(ctx, schemas.PlatformApprovedParams{SkillURI: row.URI, VersionID: version.ID})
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
	platform := schemas.InsertReviewParams{SkillURI: row.URI, VersionID: zeronull.Text(version.ID), Kind: "platform", Verdict: verdict, CreatedBy: judgment.author()}
	detail := map[string]string{"comment": judgment.comment, "verdict": verdict}
	if err := record(ctx, tx, platform, detail); err != nil {
		return err
	}
	if err := tx.Record(ctx, judgment.caller, "skills.versions.certify", row.NodeID, reference(row, version.ID), detail); err != nil {
		return err
	}
	return tx.Emit(ctx, domain.Event{Action: "certify", URI: row.URI, Version: version.ID, Node: row.NodeID, Detail: map[string]string{"verdict": verdict}})
}

func (s *Review) publicize(ctx context.Context, tx *repositories.Tx, judgment ruling, row schemas.Skill, versions []string) ([]string, error) {
	channels, err := tx.Channels(ctx, row.URI)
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
		version, err := tx.Version(ctx, schemas.VersionParams{SkillURI: row.URI, ID: id})
		if postgres.Missing(err) {
			return nil, problem.Invalid("Skill %s has no version %s", row.URI, id)
		}
		if err != nil {
			return nil, err
		}
		if version.State != skill.Published {
			return nil, problem.Conflict("Version %s is %s; only published versions can be reviewed with a public request", id, version.State)
		}
		if version.CreatedBy == judgment.author() {
			return nil, problem.Forbidden("The uploader of version %s cannot give it platform review", id)
		}
		reviewed, err := tx.PlatformApproved(ctx, schemas.PlatformApprovedParams{SkillURI: row.URI, VersionID: id})
		if err != nil {
			return nil, err
		}
		if reviewed {
			continue
		}
		platform := schemas.InsertReviewParams{SkillURI: row.URI, VersionID: zeronull.Text(id), Kind: "platform", Verdict: approved, CreatedBy: judgment.author()}
		if err := record(ctx, tx, platform, map[string]string{"comment": "Reviewed with the public request"}); err != nil {
			return nil, err
		}
	}
	next := row
	next.Visibility, next.Requested = skill.Public, ""
	if err := save(ctx, tx, next); err != nil {
		return nil, err
	}
	return covered, tx.Emit(ctx, domain.Event{Action: "visibility", URI: row.URI, Node: row.NodeID, Detail: map[string]string{"visibility": skill.Public, "previous": row.Visibility}})
}

func (s *Review) Queue(ctx context.Context, caller iam.Caller) (models.Approvals, error) {
	found, err := s.scope(ctx, caller, policy.Approve)
	if err != nil {
		return models.Approvals{}, err
	}
	reviewer, err := s.can(ctx, caller, policy.Certify, s.iam.Node(s.root()))
	if err != nil {
		return models.Approvals{}, err
	}
	rows, err := s.store.Pending(ctx, schemas.PendingParams{Certify: reviewer, Space: found.space, Platform: found.platform, Everything: found.everything, Allow: found.allow, Resources: found.resources, Deny: found.deny, Denied: found.denied})
	if err != nil {
		return models.Approvals{}, err
	}
	queue := models.Approvals{Approvals: []models.Approval{}}
	for _, row := range rows {
		queue.Approvals = append(queue.Approvals, models.Approval{URI: row.SkillURI, Version: row.ID, Label: row.Label, Visibility: row.Visibility, Scan: row.Scan, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt})
	}
	if !reviewer {
		return queue, nil
	}
	requested, err := s.store.Requested(ctx, "")
	for _, row := range requested {
		queue.Approvals = append(queue.Approvals, models.Approval{URI: row.Skill.URI, Visibility: string(row.Skill.Requested), CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt})
	}
	return queue, err
}

func (s *Review) Decide(ctx context.Context, caller iam.Caller, in models.DecideVersionInput) (models.Version, error) {
	uri := s.canonical(in.URI())
	found, err := s.find(ctx, caller, uri)
	if err != nil {
		return models.Version{}, err
	}
	public := found.Visibility == skill.Public
	if public {
		err = s.authorize(ctx, caller, policy.Certify, s.iam.Node(s.root()), "skills.versions.certify", found.NodeID, reference(found, in.Version))
	} else {
		err = s.allow(ctx, caller, found, policy.Approve, "skills.versions.approve")
	}
	if err != nil {
		return models.Version{}, err
	}
	judgment := ruling{caller: caller, platform: public, approve: in.Body.Decision == approved, comment: in.Body.Comment}
	personal := skill.Space(uri)
	var decided schemas.Version
	err = s.change(ctx, uri, func(tx *repositories.Tx, row schemas.Skill) error {
		version, err := s.lookup(ctx, tx.Queries, schemas.VersionParams{SkillURI: uri, ID: in.Version})
		if err != nil {
			return err
		}
		if row.Visibility == skill.Public != public {
			return problem.Conflict("Visibility of skill %s changed; review again", uri)
		}
		if !personal && version.CreatedBy == judgment.author() {
			return problem.Forbidden("The uploader of version %s cannot approve it", version.ID)
		}
		decided = version
		if version.State == skill.Published && public {
			return s.certify(ctx, tx, row, version, judgment)
		}
		decided.State = skill.Rejected
		if judgment.approve {
			decided.State = skill.Published
		}
		return s.apply(ctx, tx, row, version, judgment)
	})
	if err != nil {
		return models.Version{}, err
	}
	return s.version(decided), nil
}

func (s *Review) SetVisibility(ctx context.Context, caller iam.Caller, in models.VisibilityInput) (models.Skill, error) {
	uri, target := s.canonical(in.URI()), in.Body.Visibility
	if err := skill.CheckVisibility(target); err != nil {
		return models.Skill{}, problem.Invalid("%v", err)
	}
	if skill.Space(uri) && target != skill.Private {
		return models.Skill{}, problem.Invalid("Personal skills can only be private")
	}
	if _, err := s.permit(ctx, caller, uri, policy.Manage, "skills.visibility.update"); err != nil {
		return models.Skill{}, err
	}
	var updated schemas.Skill
	err := s.change(ctx, uri, func(tx *repositories.Tx, row schemas.Skill) error {
		next, action := row, ""
		switch {
		case target == row.Visibility && row.Requested == "":
			updated = row
			return nil
		case target == row.Visibility:
			next.Requested, action = "", "withdraw"
		case target != skill.Public:
			next.Visibility, next.Requested, action = target, "", "update"
		default:
			next.Requested, action = zeronull.Text(skill.Public), "request"
		}
		updated = next
		if err := save(ctx, tx, next); err != nil {
			return err
		}
		detail := map[string]string{"visibility": next.Visibility, "previous": row.Visibility, "requested": string(next.Requested)}
		if err := tx.Record(ctx, caller, "skills.visibility."+action, row.NodeID, reference(row, ""), detail); err != nil {
			return err
		}
		event := "request"
		if action == "update" {
			event = "visibility"
		}
		return tx.Emit(ctx, domain.Event{Action: event, URI: uri, Node: row.NodeID, Detail: detail})
	})
	return s.skill(updated), err
}

func (s *Review) DecideVisibility(ctx context.Context, caller iam.Caller, in models.DecideSkillInput) (models.Skill, error) {
	uri, clearance := s.canonical(in.URI()), in.Body
	found, err := s.find(ctx, caller, uri)
	if err != nil {
		return models.Skill{}, err
	}
	if err := s.authorize(ctx, caller, policy.Certify, s.iam.Node(s.root()), "skills.visibility.approve", found.NodeID, reference(found, "")); err != nil {
		return models.Skill{}, err
	}
	judgment := ruling{caller: caller, platform: true, approve: clearance.Decision == approved, comment: clearance.Comment}
	var updated schemas.Skill
	err = s.change(ctx, uri, func(tx *repositories.Tx, row schemas.Skill) error {
		if row.Requested == "" {
			return problem.Conflict("Skill %s has no pending visibility request", uri)
		}
		requests, err := tx.Requested(ctx, uri)
		if err != nil {
			return err
		}
		if len(requests) > 0 && requests[0].CreatedBy == judgment.author() {
			return problem.Forbidden("The requester cannot decide their own request")
		}
		detail := map[string]any{"visibility": string(row.Requested), "comment": clearance.Comment}
		verdict, action := rejected, "reject"
		updated = row
		if judgment.approve {
			verdict, action = approved, "approve"
			versions, err := s.publicize(ctx, tx, judgment, row, clearance.Versions)
			if err != nil {
				return err
			}
			detail["versions"] = versions
			updated.Visibility, updated.Requested = skill.Public, ""
		} else {
			updated.Requested = ""
			if err := save(ctx, tx, updated); err != nil {
				return err
			}
			if err := tx.Emit(ctx, domain.Event{Action: "request", URI: uri, Node: row.NodeID, Detail: map[string]string{"visibility": string(row.Requested), "verdict": rejected}}); err != nil {
				return err
			}
		}
		if err := tx.Record(ctx, caller, "skills.visibility."+action, row.NodeID, reference(row, ""), detail); err != nil {
			return err
		}
		return record(ctx, tx, schemas.InsertReviewParams{SkillURI: uri, Kind: "visibility", Verdict: verdict, CreatedBy: judgment.author()}, detail)
	})
	return s.skill(updated), err
}
