package services

import (
	"context"
	"slices"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
)

var errUnreviewed = problem.Conflict("Channels of a public skill can point only to versions reviewed by the platform")

type Release struct {
	*base
}

func (s *Release) move(ctx context.Context, tx *repositories.Tx, actor string, owner schemas.Skill, target schemas.Channel) error {
	version, err := tx.ShareVersion(ctx, schemas.ShareVersionParams{SkillURI: owner.URI, ID: target.VersionID})
	if postgres.Missing(err) {
		return problem.NotFound("Skill %s has no version %s", owner.URI, target.VersionID)
	}
	if err != nil {
		return err
	}
	if version.State != skill.Published {
		return problem.Conflict("Only published versions can enter a channel; version %s is %s", version.ID, version.State)
	}
	if owner.Visibility == skill.Public {
		reviewed, err := tx.PlatformApproved(ctx, schemas.PlatformApprovedParams{SkillURI: owner.URI, VersionID: version.ID})
		if err != nil {
			return err
		}
		if !reviewed {
			return errUnreviewed
		}
	}
	previous, err := tx.Channel(ctx, schemas.ChannelParams{SkillURI: owner.URI, Name: target.Name})
	if err != nil || previous == version.ID {
		return err
	}
	if err := tx.SetChannel(ctx, schemas.SetChannelParams{SkillURI: owner.URI, Name: target.Name, VersionID: version.ID}); err != nil {
		return err
	}
	return tx.Emit(ctx, domain.Event{Actor: actor, Action: "channel", URI: owner.URI, Version: version.ID, Detail: map[string]string{"channel": target.Name, "previous": previous}})
}

func (s *Release) MoveChannel(ctx context.Context, caller access.Caller, in models.ChannelInput) error {
	uri := in.URI()
	if err := skill.CheckChannel(in.Channel); err != nil {
		return problem.Invalid("%v", err)
	}
	if _, err := s.permit(ctx, caller, uri, access.Write); err != nil {
		return err
	}
	return s.change(ctx, uri, func(tx *repositories.Tx, owner schemas.Skill) error {
		return s.move(ctx, tx, caller.User, owner, schemas.Channel{Name: in.Channel, VersionID: in.Body.Version})
	})
}

func (s *Release) RemoveChannel(ctx context.Context, caller access.Caller, in models.ChannelPath) error {
	uri := in.URI()
	if _, err := s.permit(ctx, caller, uri, access.Write); err != nil {
		return err
	}
	return s.change(ctx, uri, func(tx *repositories.Tx, _ schemas.Skill) error {
		previous, err := tx.Channel(ctx, schemas.ChannelParams{SkillURI: uri, Name: in.Channel})
		if err != nil {
			return err
		}
		if previous == "" {
			return problem.NotFound("Skill %s has no channel %s", uri, in.Channel)
		}
		if _, err := tx.DeleteChannel(ctx, schemas.DeleteChannelParams{SkillURI: uri, Name: in.Channel}); err != nil {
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
	version, err := s.version(ctx, s.store.Queries, schemas.VersionParams{SkillURI: uri, ID: in.Version})
	if err != nil {
		return models.Version{}, err
	}
	err = s.change(ctx, uri, func(tx *repositories.Tx, _ schemas.Skill) error {
		moved, err := tx.SetState(ctx, schemas.SetStateParams{State: state, SkillURI: uri, ID: version.ID, States: from})
		if err != nil {
			return err
		}
		if moved == 0 {
			return problem.Conflict("Version %s is %s and cannot become %s", version.ID, version.State, state)
		}
		channels, err := tx.Channels(ctx, uri)
		if err != nil {
			return err
		}
		removed := []string{}
		for _, channel := range channels {
			if channel.VersionID != version.ID {
				continue
			}
			if _, err := tx.DeleteChannel(ctx, schemas.DeleteChannelParams{SkillURI: uri, Name: channel.Name}); err != nil {
				return err
			}
			removed = append(removed, channel.Name)
		}
		return tx.Emit(ctx, domain.Event{Actor: caller.User, Action: action, URI: uri, Version: version.ID, Detail: map[string][]string{"channels": removed}})
	})
	if err != nil {
		return models.Version{}, err
	}
	version.State = state
	return versionOf(version), nil
}

func (s *Release) Delete(ctx context.Context, caller access.Caller, in models.VersionPath) error {
	uri := in.URI()
	if _, err := s.permit(ctx, caller, uri, access.Write); err != nil {
		return err
	}
	return s.change(ctx, uri, func(tx *repositories.Tx, _ schemas.Skill) error {
		version, err := s.version(ctx, tx.Queries, schemas.VersionParams{SkillURI: uri, ID: in.Version})
		if err != nil {
			return err
		}
		if !slices.Contains([]string{skill.Draft, skill.Rejected}, version.State) {
			return problem.Conflict("Only draft and rejected versions can be deleted; version %s is %s, so yank or revoke it instead", version.ID, version.State)
		}
		if err := tx.DeleteVersion(ctx, schemas.DeleteVersionParams{SkillURI: uri, ID: version.ID}); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Actor: caller.User, Action: "delete", URI: uri, Version: version.ID})
	})
}
