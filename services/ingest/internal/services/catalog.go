package services

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/policy"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
)

type Catalog struct {
	*base
	availability *Availability
}

type scope struct {
	space      int64
	platform   bool
	everything bool
	tenant     string
	allow      []string
	resources  []int64
	deny       []string
	denied     []int64
}

func identifiers(items []iam.Item) []int64 {
	ids := []int64{}
	for _, item := range items {
		if item.Type != policy.Skill {
			continue
		}
		if id, err := strconv.ParseInt(item.ID, 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

func (b *base) address(caller iam.Caller) string {
	if caller.Member == nil || caller.Username == "" {
		return ""
	}
	return b.iam.Tree().Address(caller.Member.TenantID) + "/" + skill.Personal + caller.Username
}

func (b *base) home(caller iam.Caller) (iam.Node, bool) {
	address := b.address(caller)
	if address == "" {
		return iam.Node{}, false
	}
	return b.iam.Tree().Resolve(address)
}

func (b *base) scope(ctx context.Context, caller iam.Caller, permission string) (scope, error) {
	decision, err := b.iam.Decide(ctx, caller, permission)
	if err != nil {
		return scope{}, err
	}
	found := scope{
		platform: decision.Platform, everything: decision.Allow.All,
		allow: append([]string{}, decision.Allow.Nodes...), resources: identifiers(decision.Allow.Resources),
		deny: append([]string{}, decision.Deny.Nodes...), denied: identifiers(decision.Deny.Resources),
	}
	if node, ok := b.home(caller); ok && decision.Allow.Covers(b.iam.Personal(caller, node)) {
		found.space = node.ID
	}
	if tenant := iam.Root + "." + strconv.FormatInt(caller.Tenant, 10); policy.Insider(caller, tenant) {
		found.tenant = tenant
	}
	return found, nil
}

func (s *Catalog) List(ctx context.Context, caller iam.Caller, query models.SkillQuery) (models.Skills, error) {
	found, err := s.scope(ctx, caller, policy.Read)
	if err != nil {
		return models.Skills{}, err
	}
	prefix := ""
	if query.Namespace != "" {
		prefix = skill.Join(query.Namespace, "")
	}
	rows, err := s.store.ListSkills(ctx, schemas.ListSkillsParams{
		After: query.After, Space: found.space, Platform: found.platform, Everything: found.everything, Tenant: found.tenant,
		Allow: found.allow, Resources: found.resources, Deny: found.deny, Denied: found.denied,
		Prefix: prefix, Query: query.Q, Domain: query.Domain, Tag: query.Tag, Count: int64(query.Limit),
	})
	if err != nil {
		return models.Skills{}, err
	}
	judge, err := s.availability.judge(ctx, caller)
	if err != nil {
		return models.Skills{}, err
	}
	page := models.Skills{Skills: make([]models.Listing, len(rows))}
	for i, row := range rows {
		page.Skills[i] = models.Listing{Skill: s.skill(row.Skill), Stable: row.Stable, Label: row.Label, Description: row.Description, Domain: row.Domain, Tags: row.Tags, Trigger: row.Trigger, Availability: judge.verdict(row.Skill)}
	}
	if len(rows) == int(query.Limit) {
		page.Next = rows[len(rows)-1].Skill.URI
	}
	return page, nil
}

var granted = []string{policy.Inspect, policy.Write, policy.Approve, policy.Manage, policy.Certify, "iam.bindings.write"}

func (s *Catalog) Get(ctx context.Context, caller iam.Caller, in models.SkillPath) (models.SkillDetail, error) {
	uri := s.canonical(in.URI())
	found, err := s.find(ctx, caller, uri)
	if err != nil {
		return models.SkillDetail{}, err
	}
	rows, err := s.store.Channels(ctx, uri)
	if err != nil {
		return models.SkillDetail{}, err
	}
	channels := make([]models.Channel, len(rows))
	for i, channel := range rows {
		channels[i] = models.Channel{Name: channel.Name, Version: channel.VersionID}
	}
	certified, err := s.store.Certified(ctx, uri)
	if err != nil {
		return models.SkillDetail{}, err
	}
	permissions, err := s.permissions(ctx, caller, found)
	if err != nil {
		return models.SkillDetail{}, err
	}
	judge, err := s.availability.judge(ctx, caller)
	if err != nil {
		return models.SkillDetail{}, err
	}
	return models.SkillDetail{Skill: s.skill(found), Permissions: permissions, Availability: judge.verdict(found), Channels: channels, Certified: certified, Overrides: overrides(found)}, nil
}

func (s *Catalog) permissions(ctx context.Context, caller iam.Caller, row schemas.Skill) ([]string, error) {
	held := []string{policy.Read}
	skill, platform := s.target(caller, row), s.iam.Node(s.root())
	for _, permission := range granted {
		target := skill
		if permission == policy.Certify {
			target = platform
		}
		allowed, err := s.can(ctx, caller, permission, target)
		if err != nil {
			return nil, err
		}
		if allowed {
			held = append(held, permission)
		}
	}
	return held, nil
}

func (s *Catalog) Update(ctx context.Context, caller iam.Caller, in models.UpdateSkillInput) (models.Skill, error) {
	uri, change := s.canonical(in.URI()), in.Body
	const action = "skills.skills.update"
	if _, err := s.permit(ctx, caller, uri, policy.Manage, action); err != nil {
		return models.Skill{}, err
	}
	if target := change.Successor; target != nil && *target != "" {
		if *target == uri {
			return models.Skill{}, problem.Invalid("successor cannot point to the skill itself")
		}
		if _, err := s.find(ctx, caller, *target); err != nil {
			return models.Skill{}, err
		}
	}
	var updated schemas.Skill
	err := s.change(ctx, uri, func(tx *repositories.Tx, current schemas.Skill) error {
		next := current
		if target := change.Successor; target != nil {
			next.Successor = zeronull.Text(*target)
			if *target != "" && change.Status == nil {
				next.Status = skill.Deprecated
			}
		}
		if change.Status != nil {
			next.Status = *change.Status
		}
		if change.Listed != nil {
			next.Listed = *change.Listed
		}
		updated = next
		if next.Status == current.Status && next.Listed == current.Listed && next.Successor == current.Successor {
			return nil
		}
		if err := save(ctx, tx, next); err != nil {
			return err
		}
		if err := tx.Record(ctx, caller, action, current.NodeID, reference(current, ""), map[string]models.Skill{"before": s.skill(current), "after": s.skill(next)}); err != nil {
			return err
		}
		if next.Status != current.Status {
			if err := tx.Emit(ctx, domain.Event{Action: "status", URI: uri, Node: current.NodeID, Detail: map[string]string{"status": next.Status}}); err != nil {
				return err
			}
		}
		if next.Listed != current.Listed || next.Successor != current.Successor {
			return tx.Emit(ctx, domain.Event{Action: "update", URI: uri, Node: current.NodeID, Detail: s.skill(next)})
		}
		return nil
	})
	return s.skill(updated), err
}

func (s *Catalog) Delete(ctx context.Context, caller iam.Caller, in models.SkillPath) error {
	uri := s.canonical(in.URI())
	const action = "skills.skills.delete"
	if _, err := s.permit(ctx, caller, uri, policy.Manage, action); err != nil {
		return err
	}
	var owner string
	var digests []string
	err := s.change(ctx, uri, func(tx *repositories.Tx, current schemas.Skill) error {
		id := strconv.FormatInt(current.ID, 10)
		if err := tx.DeleteTargetRules(ctx, schemas.DeleteTargetRulesParams{TargetType: policy.Skill, TargetID: id}); err != nil {
			return err
		}
		if err := s.iam.Unbind(ctx, tx, caller, iam.Reference{Type: policy.Skill, ID: id}); err != nil {
			return err
		}
		used, err := tx.Digests(ctx, schemas.DigestsParams{SkillURI: uri})
		if err != nil {
			return err
		}
		owner, digests = current.Owner, used
		if err := tx.DeleteSkill(ctx, uri); err != nil {
			return err
		}
		if err := tx.Record(ctx, caller, action, current.NodeID, reference(current, ""), map[string]string{"uri": uri}); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Action: "delete", URI: uri, Node: current.NodeID, Detail: map[string]any{"id": current.ID, "visibility": current.Visibility}})
	})
	if err != nil {
		return err
	}
	s.purge(ctx, owner, digests)
	return nil
}

func (s *Catalog) Versions(ctx context.Context, caller iam.Caller, in models.SkillPath) (models.Versions, error) {
	uri := s.canonical(in.URI())
	found, err := s.find(ctx, caller, uri)
	if err != nil {
		return models.Versions{}, err
	}
	inspector, err := s.inspector(ctx, caller, found)
	if err != nil {
		return models.Versions{}, err
	}
	rows, err := s.store.Versions(ctx, uri)
	if err != nil {
		return models.Versions{}, err
	}
	list := models.Versions{Versions: []models.Version{}}
	for _, version := range rows {
		if inspector || skill.Released(version.State) {
			list.Versions = append(list.Versions, s.version(version))
		}
	}
	return list, nil
}

func (b *base) inspector(ctx context.Context, caller iam.Caller, row schemas.Skill) (bool, error) {
	allowed, err := b.can(ctx, caller, policy.Inspect, b.target(caller, row))
	if err != nil || allowed || row.Visibility != skill.Public && row.Requested == "" {
		return allowed, err
	}
	return b.can(ctx, caller, policy.Certify, b.iam.Node(b.root()))
}

func (s *Catalog) Version(ctx context.Context, caller iam.Caller, in models.VersionPath) (models.VersionDetail, error) {
	uri := s.canonical(in.URI())
	found, err := s.find(ctx, caller, uri)
	if err != nil {
		return models.VersionDetail{}, err
	}
	version, err := s.lookup(ctx, s.store.Queries, schemas.VersionParams{SkillURI: uri, ID: in.Version})
	if err != nil {
		return models.VersionDetail{}, err
	}
	if !skill.Released(version.State) {
		inspector, err := s.inspector(ctx, caller, found)
		if err != nil {
			return models.VersionDetail{}, err
		}
		if !inspector {
			return models.VersionDetail{}, problem.NotFound("Skill %s has no version %s", uri, in.Version)
		}
	}
	reviews, err := s.store.Reviews(ctx, schemas.ReviewsParams{SkillURI: uri, VersionID: version.ID})
	if err != nil {
		return models.VersionDetail{}, err
	}
	detail := models.VersionDetail{Version: s.version(version), Manifest: []skill.File{}, Channels: []string{}, Conflicts: []string{}, Reviews: make([]models.Review, len(reviews))}
	for i, review := range reviews {
		detail.Reviews[i] = models.Review{Kind: review.Kind, Verdict: review.Verdict, Detail: review.Detail, CreatedBy: review.CreatedBy, CreatedAt: review.CreatedAt}
	}
	if version.State == skill.Revoked {
		return detail, nil
	}
	files, err := s.files(ctx, schemas.FilesParams{SkillURI: uri, VersionID: version.ID})
	if err != nil {
		return models.VersionDetail{}, err
	}
	spec, err := s.spec(ctx, uri, files)
	if err != nil {
		return models.VersionDetail{}, err
	}
	channels, err := s.store.Channels(ctx, uri)
	if err != nil {
		return models.VersionDetail{}, err
	}
	detail.Frontmatter, detail.Manifest, detail.Annotation = spec.Document.Frontmatter, files, annotation(version)
	for _, channel := range channels {
		if channel.VersionID == version.ID {
			detail.Channels = append(detail.Channels, channel.Name)
		}
	}
	corrections := overrides(found)
	generated := domain.Annotation{}
	if detail.Annotation != nil {
		generated = *detail.Annotation
		detail.Conflicts = domain.Conflicts(generated, corrections)
	}
	detail.Effective = domain.Effect(generated, corrections)
	return detail, nil
}

func (s *Catalog) History(ctx context.Context, caller iam.Caller, in models.HistoryInput) (iam.Audits, error) {
	row, err := s.find(ctx, caller, s.canonical(in.URI()))
	if err != nil {
		return iam.Audits{}, err
	}
	if allowed, err := s.can(ctx, caller, policy.Write, s.target(caller, row)); err != nil || !allowed {
		if err == nil {
			err = s.iam.Forbidden(ctx, caller, policy.Write, s.target(caller, row), problem.Forbidden("Permission %s is required", policy.Write))
		}
		return iam.Audits{}, err
	}
	return s.iam.History(ctx, reference(row, ""), in.HistoryQuery)
}
