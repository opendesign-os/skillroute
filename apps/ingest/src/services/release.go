package services

import (
	"context"
	"slices"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/events"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/database"
	"github.com/opendesign-os/skillroute/apps/ingest/src/models"
	"github.com/opendesign-os/skillroute/apps/ingest/src/repositories"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
)

var ErrUnreviewed = conflict("public 技能的通道只能指向经平台审核的版本")

type Release struct {
	*base
}

func (s *Release) Move(ctx context.Context, tx *repositories.Tx, actor string, owner models.Skill, id, channel string) error {
	v, err := tx.ShareVersion(ctx, owner.URI, id)
	if database.Missing(err) {
		return missing("技能 %s 没有版本 %s", owner.URI, id)
	}
	if err != nil {
		return err
	}
	if v.State != entities.Published {
		return conflict("只有已发布的版本能进入通道，版本 %s 是 %s", id, v.State)
	}
	if owner.Visibility == entities.Public {
		reviewed, err := tx.PlatformApproved(ctx, owner.URI, id)
		if err != nil {
			return err
		}
		if !reviewed {
			return ErrUnreviewed
		}
	}
	previous, err := tx.Channel(ctx, owner.URI, channel)
	if err != nil || previous == id {
		return err
	}
	if err := tx.SetChannel(ctx, owner.URI, channel, id); err != nil {
		return err
	}
	return tx.Emit(ctx, events.Event{Actor: actor, Action: "channel", URI: owner.URI, Version: id, Detail: map[string]string{"channel": channel, "previous": previous}})
}

func (s *Release) MoveChannel(ctx context.Context, caller entities.Caller, uri, channel, version string) error {
	if err := value_objects.CheckChannel(channel); err != nil {
		return Invalid(err)
	}
	if _, err := s.permit(ctx, caller, uri, value_objects.Write, "移动通道"); err != nil {
		return err
	}
	return s.change(ctx, uri, func(tx *repositories.Tx, owner models.Skill) error {
		return s.Move(ctx, tx, caller.User, owner, version, channel)
	})
}

func (s *Release) RemoveChannel(ctx context.Context, caller entities.Caller, uri, channel string) error {
	if _, err := s.permit(ctx, caller, uri, value_objects.Write, "删除通道"); err != nil {
		return err
	}
	return s.change(ctx, uri, func(tx *repositories.Tx, _ models.Skill) error {
		previous, err := tx.Channel(ctx, uri, channel)
		if err != nil {
			return err
		}
		if previous == "" {
			return missing("技能 %s 没有 %s 通道", uri, channel)
		}
		if _, err := tx.DeleteChannel(ctx, uri, channel); err != nil {
			return err
		}
		return tx.Emit(ctx, events.Event{Actor: caller.User, Action: "channel", URI: uri, Detail: map[string]string{"channel": channel, "previous": previous}})
	})
}

func (s *Release) Withdraw(ctx context.Context, caller entities.Caller, uri, id, state string) (schemas.Version, error) {
	need, from, action := value_objects.Write, []string{entities.Published}, "yank"
	if state == entities.Revoked {
		need, from, action = value_objects.Admin, []string{entities.Published, entities.Yanked}, "revoke"
	}
	if _, err := s.permit(ctx, caller, uri, need, action+" 版本"); err != nil {
		return schemas.Version{}, err
	}
	v, err := s.version(ctx, s.store.Queries, uri, id)
	if err != nil {
		return schemas.Version{}, err
	}
	err = s.change(ctx, uri, func(tx *repositories.Tx, _ models.Skill) error {
		moved, err := tx.SetState(ctx, uri, v.ID, state, from...)
		if err != nil {
			return err
		}
		if !moved {
			return conflict("版本 %s 是 %s，不能改为 %s", v.ID, v.State, state)
		}
		channels, err := tx.Channels(ctx, uri)
		if err != nil {
			return err
		}
		removed := []string{}
		for _, c := range channels {
			if c.VersionID != v.ID {
				continue
			}
			if _, err := tx.DeleteChannel(ctx, uri, c.Name); err != nil {
				return err
			}
			removed = append(removed, c.Name)
		}
		return tx.Emit(ctx, events.Event{Actor: caller.User, Action: action, URI: uri, Version: v.ID, Detail: map[string][]string{"channels": removed}})
	})
	if err != nil {
		return schemas.Version{}, err
	}
	v.State = state
	return versionOf(v), nil
}

func (s *Release) Delete(ctx context.Context, caller entities.Caller, uri, id string) error {
	if _, err := s.permit(ctx, caller, uri, value_objects.Write, "删除版本"); err != nil {
		return err
	}
	return s.change(ctx, uri, func(tx *repositories.Tx, _ models.Skill) error {
		v, err := s.version(ctx, tx.Queries, uri, id)
		if err != nil {
			return err
		}
		if !slices.Contains([]string{entities.Draft, entities.Rejected}, v.State) {
			return conflict("只能删除 draft 和 rejected 的版本，版本 %s 是 %s；已发布的版本请下架或撤回", v.ID, v.State)
		}
		if err := tx.DeleteVersion(ctx, uri, v.ID); err != nil {
			return err
		}
		return tx.Emit(ctx, events.Event{Actor: caller.User, Action: "delete", URI: uri, Version: v.ID})
	})
}
