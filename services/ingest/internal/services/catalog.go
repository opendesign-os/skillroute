package services

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
)

type Catalog struct {
	*base
}

func (s *Catalog) List(ctx context.Context, caller access.Caller, query models.SkillQuery) (models.Skills, error) {
	prefixes, err := s.prefixes(ctx, caller, access.Read)
	if err != nil {
		return models.Skills{}, err
	}
	everything, paths := access.Coverage(prefixes)
	namespace := ""
	if query.Namespace != "" {
		namespace = skill.Join(query.Namespace, "")
	}
	rows, err := s.store.ListSkills(ctx, schemas.ListSkillsParams{
		After: query.After, Caller: caller.User, Orgs: caller.Orgs, Everything: everything, Paths: paths,
		Namespace: namespace, Query: query.Q, Domain: query.Domain, Tag: query.Tag, Count: int64(query.Limit),
	})
	if err != nil {
		return models.Skills{}, err
	}
	page := models.Skills{Skills: make([]models.Listing, len(rows))}
	for i, row := range rows {
		page.Skills[i] = models.Listing{Skill: skillOf(row.Skill), Stable: row.Stable, Label: row.Label, Description: row.Description, Domain: row.Domain, Tags: row.Tags, Trigger: row.Trigger}
	}
	if len(rows) == int(query.Limit) {
		page.Next = rows[len(rows)-1].Skill.URI
	}
	return page, nil
}

func (s *Catalog) Get(ctx context.Context, caller access.Caller, in models.SkillPath) (models.SkillDetail, error) {
	uri := in.URI()
	found, role, err := s.visible(ctx, caller, uri)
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
	return models.SkillDetail{Skill: skillOf(found), Role: role.String(), Channels: channels, Certified: certified, Overrides: overrides(found)}, nil
}

func (s *Catalog) Update(ctx context.Context, caller access.Caller, in models.UpdateSkillInput) (models.Skill, error) {
	uri, change := in.URI(), in.Body
	if _, err := s.permit(ctx, caller, uri, access.Admin); err != nil {
		return models.Skill{}, err
	}
	if target := change.Successor; target != nil && *target != "" {
		if *target == uri {
			return models.Skill{}, problem.Invalid("successor cannot point to the skill itself")
		}
		if _, _, err := s.visible(ctx, caller, *target); err != nil {
			return models.Skill{}, err
		}
	}
	err := s.change(ctx, uri, func(tx *repositories.Tx, current schemas.Skill) error {
		next := current
		var events []domain.Event
		if target := change.Successor; target != nil {
			next.Successor = zeronull.Text(*target)
			if *target != "" && change.Status == nil {
				next.Status = skill.Deprecated
			}
			events = append(events, domain.Event{Actor: caller.User, Action: "successor", URI: uri, Detail: map[string]string{"successor": *target}})
		}
		if change.Status != nil {
			next.Status = *change.Status
		}
		if next.Status != current.Status {
			events = append(events, domain.Event{Actor: caller.User, Action: "status", URI: uri, Detail: map[string]string{"status": next.Status}})
		}
		if change.Listed != nil && *change.Listed != current.Listed {
			next.Listed = *change.Listed
			events = append(events, domain.Event{Actor: caller.User, Action: "listed", URI: uri, Detail: map[string]bool{"listed": next.Listed}})
		}
		if len(events) == 0 {
			return nil
		}
		if err := save(ctx, tx, next); err != nil {
			return err
		}
		for _, event := range events {
			if err := tx.Emit(ctx, event); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return models.Skill{}, err
	}
	updated, err := s.store.Skill(ctx, uri)
	return skillOf(updated), err
}

func (s *Catalog) Versions(ctx context.Context, caller access.Caller, in models.SkillPath) (models.Versions, error) {
	uri := in.URI()
	found, role, err := s.visible(ctx, caller, uri)
	if err != nil {
		return models.Versions{}, err
	}
	rows, err := s.store.Versions(ctx, uri)
	if err != nil {
		return models.Versions{}, err
	}
	inspector := caller.Inspects(found.Visibility, string(found.Requested))
	list := models.Versions{}
	for _, version := range rows {
		if inspector || access.Readable(version.State, role) {
			list.Versions = append(list.Versions, versionOf(version))
		}
	}
	return list, nil
}

func (s *Catalog) Version(ctx context.Context, caller access.Caller, in models.VersionPath) (models.VersionDetail, error) {
	uri := in.URI()
	found, role, err := s.visible(ctx, caller, uri)
	if err != nil {
		return models.VersionDetail{}, err
	}
	version, err := s.version(ctx, s.store.Queries, schemas.VersionParams{SkillURI: uri, ID: in.Version})
	if err == nil && !caller.Inspects(found.Visibility, string(found.Requested)) && !access.Readable(version.State, role) {
		err = problem.NotFound("Skill %s has no version %s", uri, in.Version)
	}
	if err != nil {
		return models.VersionDetail{}, err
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
	reviews, err := s.store.Reviews(ctx, schemas.ReviewsParams{SkillURI: uri, VersionID: zeronull.Text(version.ID)})
	if err != nil {
		return models.VersionDetail{}, err
	}
	detail := models.VersionDetail{Version: versionOf(version), Frontmatter: spec.Document.Frontmatter, Manifest: files,
		Annotation: annotation(version), Reviews: make([]models.Review, len(reviews))}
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
	for i, review := range reviews {
		detail.Reviews[i] = models.Review{Kind: review.Kind, Verdict: review.Verdict, Detail: review.Detail, Actor: review.Actor, At: review.At}
	}
	return detail, nil
}

func (s *Catalog) Events(ctx context.Context, caller access.Caller, in models.EventsInput) (models.Events, error) {
	uri := in.URI()
	if _, err := s.permit(ctx, caller, uri, access.Write); err != nil {
		return models.Events{}, err
	}
	rows, err := s.store.Events(ctx, schemas.EventsParams{URI: uri, After: in.After, Count: int64(in.Limit)})
	return events(rows, in.Limit), err
}

func (s *Catalog) Feed(ctx context.Context, caller access.Caller, in models.EventQuery) (models.Events, error) {
	prefixes, err := s.prefixes(ctx, caller, access.Read)
	if err != nil {
		return models.Events{}, err
	}
	everything, paths := access.Coverage(prefixes)
	rows, err := s.store.Feed(ctx, schemas.FeedParams{After: in.After, Everything: everything, Caller: caller.User, Paths: paths, Orgs: caller.Orgs, Count: int64(in.Limit)})
	return events(rows, in.Limit), err
}

func events[T schemas.EventsRow | schemas.FeedRow](rows []T, limit int32) models.Events {
	list := models.Events{Events: make([]models.Event, len(rows))}
	for i, row := range rows {
		entry := schemas.EventsRow(row)
		event := entry.Event
		list.Events[i] = models.Event{ID: event.ID, At: event.At, Actor: event.Actor, Action: event.Action, URI: string(event.SkillURI), Version: string(event.VersionID), Label: entry.Label, Detail: event.Detail}
	}
	if len(rows) == int(limit) {
		list.Next = list.Events[len(rows)-1].ID
	}
	return list
}
