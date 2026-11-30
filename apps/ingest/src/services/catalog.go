package services

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype/zeronull"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/events"
	domain "github.com/opendesign-os/skillroute/apps/ingest/src/domain/services"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/models"
	"github.com/opendesign-os/skillroute/apps/ingest/src/queries"
	"github.com/opendesign-os/skillroute/apps/ingest/src/repositories"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
)

type Catalog struct {
	*base
}

func (s *Catalog) List(ctx context.Context, caller entities.Caller, query schemas.SkillQuery) (schemas.Skills, error) {
	prefixes, err := s.prefixes(ctx, caller, value_objects.Read)
	if err != nil {
		return schemas.Skills{}, err
	}
	rows, err := s.store.ListSkills(ctx, queries.Filter{
		After: query.After, Caller: caller.User, Orgs: caller.Orgs, Prefixes: prefixes,
		Namespace: query.Namespace, Text: query.Q, Domain: query.Domain, Tag: query.Tag, Limit: uint64(query.Limit),
	})
	if err != nil {
		return schemas.Skills{}, err
	}
	page := schemas.Skills{Skills: make([]schemas.Listing, len(rows))}
	for i, r := range rows {
		page.Skills[i] = schemas.Listing{Skill: skillOf(r.Skill), Stable: r.Stable, Description: r.Description, Domain: r.Domain, Tags: r.Tags}
	}
	if len(rows) == int(query.Limit) {
		page.Next = rows[len(rows)-1].Skill.URI
	}
	return page, nil
}

func (s *Catalog) Get(ctx context.Context, caller entities.Caller, uri string) (schemas.SkillDetail, error) {
	found, role, err := s.visible(ctx, caller, uri)
	if err != nil {
		return schemas.SkillDetail{}, err
	}
	rows, err := s.store.Channels(ctx, uri)
	if err != nil {
		return schemas.SkillDetail{}, err
	}
	channels := make([]schemas.Channel, len(rows))
	for i, c := range rows {
		channels[i] = schemas.Channel{Name: c.Name, Version: c.VersionID}
	}
	return schemas.SkillDetail{Skill: skillOf(found), Role: role.String(), Channels: channels, Overrides: overrides(found)}, nil
}

func (s *Catalog) Update(ctx context.Context, caller entities.Caller, uri string, change schemas.SkillChange) (schemas.Skill, error) {
	if _, err := s.permit(ctx, caller, uri, value_objects.Admin, "修改技能"); err != nil {
		return schemas.Skill{}, err
	}
	if target := change.Successor; target != nil && *target != "" {
		if *target == uri {
			return schemas.Skill{}, unprocessable("successor 不能指向自己")
		}
		if _, _, err := s.visible(ctx, caller, *target); err != nil {
			return schemas.Skill{}, err
		}
	}
	err := s.change(ctx, uri, func(tx *repositories.Tx, current models.Skill) error {
		status := current.Status
		if target := change.Successor; target != nil {
			if err := tx.UpdateSkill(ctx, uri, map[string]any{"successor": zeronull.Text(*target)}); err != nil {
				return err
			}
			if *target != "" && change.Status == nil {
				status = entities.Deprecated
			}
			if err := tx.Emit(ctx, events.Event{Actor: caller.User, Action: "successor", URI: uri, Detail: map[string]string{"successor": *target}}); err != nil {
				return err
			}
		}
		if change.Status != nil {
			status = *change.Status
		}
		if status != current.Status {
			if err := tx.UpdateSkill(ctx, uri, map[string]any{"status": status}); err != nil {
				return err
			}
			if err := tx.Emit(ctx, events.Event{Actor: caller.User, Action: "status", URI: uri, Detail: map[string]string{"status": status}}); err != nil {
				return err
			}
		}
		if change.Listed == nil || *change.Listed == current.Listed {
			return nil
		}
		if err := tx.UpdateSkill(ctx, uri, map[string]any{"listed": *change.Listed}); err != nil {
			return err
		}
		return tx.Emit(ctx, events.Event{Actor: caller.User, Action: "listed", URI: uri, Detail: map[string]bool{"listed": *change.Listed}})
	})
	if err != nil {
		return schemas.Skill{}, err
	}
	updated, err := s.store.Skill(ctx, uri)
	return skillOf(updated), err
}

func (s *Catalog) Versions(ctx context.Context, caller entities.Caller, uri string) (schemas.Versions, error) {
	found, role, err := s.visible(ctx, caller, uri)
	if err != nil {
		return schemas.Versions{}, err
	}
	rows, err := s.store.Versions(ctx, uri)
	if err != nil {
		return schemas.Versions{}, err
	}
	inspector := caller.Inspects(found.Visibility, string(found.Requested))
	list := schemas.Versions{Versions: []schemas.Version{}}
	for _, v := range rows {
		if entities.Readable(v.State, role, inspector) {
			list.Versions = append(list.Versions, versionOf(v))
		}
	}
	return list, nil
}

func (s *Catalog) Version(ctx context.Context, caller entities.Caller, uri, id string) (schemas.VersionDetail, error) {
	found, role, err := s.visible(ctx, caller, uri)
	if err != nil {
		return schemas.VersionDetail{}, err
	}
	v, err := s.version(ctx, s.store.Queries, uri, id)
	if err == nil && !entities.Readable(v.State, role, caller.Inspects(found.Visibility, string(found.Requested))) {
		err = missing("技能 %s 没有版本 %s", uri, id)
	}
	if err != nil {
		return schemas.VersionDetail{}, err
	}
	files, err := s.files(ctx, uri, v.ID)
	if err != nil {
		return schemas.VersionDetail{}, err
	}
	spec, err := s.spec(ctx, uri, v.ID)
	if err != nil {
		return schemas.VersionDetail{}, err
	}
	channels, err := s.store.Channels(ctx, uri)
	if err != nil {
		return schemas.VersionDetail{}, err
	}
	reviews, err := s.store.Reviews(ctx, uri, v.ID)
	if err != nil {
		return schemas.VersionDetail{}, err
	}
	detail := schemas.VersionDetail{Version: versionOf(v), Frontmatter: spec.Document.Frontmatter, Manifest: files,
		Channels: []string{}, Annotation: annotation(v), Conflicts: []string{}, Reviews: make([]schemas.Review, len(reviews))}
	for _, c := range channels {
		if c.VersionID == v.ID {
			detail.Channels = append(detail.Channels, c.Name)
		}
	}
	corrections := overrides(found)
	generated := value_objects.Annotation{}
	if detail.Annotation != nil {
		generated = *detail.Annotation
		detail.Conflicts = domain.Conflicts(generated, corrections)
	}
	detail.Effective = domain.Effect(generated, corrections)
	for i, r := range reviews {
		detail.Reviews[i] = schemas.Review{Kind: r.Kind, Verdict: r.Verdict, Detail: r.Detail, Actor: r.Actor, At: r.At}
	}
	return detail, nil
}

func (s *Catalog) Events(ctx context.Context, caller entities.Caller, uri string, query schemas.EventQuery) (schemas.Events, error) {
	if _, err := s.permit(ctx, caller, uri, value_objects.Write, "查看历史"); err != nil {
		return schemas.Events{}, err
	}
	rows, err := s.store.Events(ctx, uri, query.After, uint64(query.Limit))
	if err != nil {
		return schemas.Events{}, err
	}
	list := schemas.Events{Events: make([]schemas.Event, len(rows))}
	for i, e := range rows {
		list.Events[i] = schemas.Event{ID: e.ID, At: e.At, Actor: e.Actor, Action: e.Action, Version: string(e.VersionID), Detail: e.Detail}
	}
	return list, nil
}
