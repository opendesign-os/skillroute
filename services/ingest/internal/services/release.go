package services

import (
	"context"
	"slices"

	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

var ErrUnreviewed = conflict("public 技能的通道只能指向经平台审核的版本")

type Release struct {
	*base
}

func (s *Release) Move(ctx context.Context, tx *repositories.Tx, actor string, owner schemas.Skill, target schemas.Channel) error {
	v, err := tx.ShareVersion(ctx, owner.URI, target.VersionID)
	if postgres.Missing(err) {
		return missing("技能 %s 没有版本 %s", owner.URI, target.VersionID)
	}
	if err != nil {
		return err
	}
	if v.State != skill.Published {
		return conflict("只有已发布的版本能进入通道，版本 %s 是 %s", v.ID, v.State)
	}
	if owner.Visibility == skill.Public {
		reviewed, err := tx.PlatformApproved(ctx, owner.URI, v.ID)
		if err != nil {
			return err
		}
		if !reviewed {
			return ErrUnreviewed
		}
	}
	previous, err := tx.Channel(ctx, owner.URI, target.Name)
	if err != nil || previous == v.ID {
		return err
	}
	if err := tx.SetChannel(ctx, owner.URI, target.Name, v.ID); err != nil {
		return err
	}
	return tx.Emit(ctx, domain.Event{Actor: actor, Action: "channel", URI: owner.URI, Version: v.ID, Detail: map[string]string{"channel": target.Name, "previous": previous}})
}

func (s *Release) MoveChannel(ctx context.Context, caller access.Caller, in models.ChannelInput) error {
	uri := in.URI()
	if err := skill.CheckChannel(in.Channel); err != nil {
		return Invalid(err)
	}
	if _, err := s.permit(ctx, caller, uri, access.Write); err != nil {
		return err
	}
	return s.change(ctx, uri, func(tx *repositories.Tx, owner schemas.Skill) error {
		return s.Move(ctx, tx, caller.User, owner, schemas.Channel{Name: in.Channel, VersionID: in.Body.Version})
	})
}

func (s *Release) RemoveChannel(ctx context.Context, caller access.Caller, in models.ChannelPath) error {
	uri := in.URI()
	if _, err := s.permit(ctx, caller, uri, access.Write); err != nil {
		return err
	}
	return s.change(ctx, uri, func(tx *repositories.Tx, _ schemas.Skill) error {
		previous, err := tx.Channel(ctx, uri, in.Channel)
		if err != nil {
			return err
		}
		if previous == "" {
			return missing("技能 %s 没有 %s 通道", uri, in.Channel)
		}
		if _, err := tx.DeleteChannel(ctx, uri, in.Channel); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Actor: caller.User, Action: "channel", URI: uri, Detail: map[string]string{"channel": in.Channel, "previous": previous}})
	})
}

func (s *Release) Withdraw(ctx context.Context, caller access.Caller, in models.WithdrawInput) (models.Version, error) {
	uri, state := in.URI(), in.Body.State
	need, from, action := access.Write, []string{skill.Published}, "yank"
	if state == skill.Revoked {
		need, from, action = access.Admin, []string{skill.Published, skill.Yanked}, "revoke"
	}
	if _, err := s.permit(ctx, caller, uri, need); err != nil {
		return models.Version{}, err
	}
	v, err := s.version(ctx, s.store.Queries, uri, in.Version)
	if err != nil {
		return models.Version{}, err
	}
	err = s.change(ctx, uri, func(tx *repositories.Tx, _ schemas.Skill) error {
		moved, err := tx.SetState(ctx, schemas.SetStateParams{State: state, SkillURI: uri, ID: v.ID, States: from})
		if err != nil {
			return err
		}
		if moved == 0 {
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
		return tx.Emit(ctx, domain.Event{Actor: caller.User, Action: action, URI: uri, Version: v.ID, Detail: map[string][]string{"channels": removed}})
	})
	if err != nil {
		return models.Version{}, err
	}
	v.State = state
	return versionOf(v), nil
}

func (s *Release) Delete(ctx context.Context, caller access.Caller, in models.VersionPath) error {
	uri := in.URI()
	if _, err := s.permit(ctx, caller, uri, access.Write); err != nil {
		return err
	}
	return s.change(ctx, uri, func(tx *repositories.Tx, _ schemas.Skill) error {
		v, err := s.version(ctx, tx.Queries, uri, in.Version)
		if err != nil {
			return err
		}
		if !slices.Contains([]string{skill.Draft, skill.Rejected}, v.State) {
			return conflict("只能删除 draft 和 rejected 的版本，版本 %s 是 %s；已发布的版本请下架或撤回", v.ID, v.State)
		}
		if err := tx.DeleteVersion(ctx, uri, v.ID); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Actor: caller.User, Action: "delete", URI: uri, Version: v.ID})
	})
}
