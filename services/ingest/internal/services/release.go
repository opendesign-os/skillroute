package services

import (
	"context"
	"slices"
	"strings"

	"github.com/opendesign-os/skillroute/packages/go/content"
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

var errUnreviewed = problem.Conflict("Channels of a public skill can point only to versions reviewed by the platform")

type Release struct {
	*base
}

func (s *Release) move(ctx context.Context, tx *repositories.Tx, caller iam.Caller, row schemas.Skill, target schemas.Channel) error {
	version, err := tx.ShareVersion(ctx, schemas.ShareVersionParams{SkillURI: row.URI, ID: target.VersionID})
	if postgres.Missing(err) {
		return problem.NotFound("Skill %s has no version %s", row.URI, target.VersionID)
	}
	if err != nil {
		return err
	}
	if version.State != skill.Published {
		return problem.Conflict("Only published versions can enter a channel; version %s is %s", version.ID, version.State)
	}
	if row.Visibility == skill.Public {
		reviewed, err := tx.PlatformApproved(ctx, schemas.PlatformApprovedParams{SkillURI: row.URI, VersionID: version.ID})
		if err != nil {
			return err
		}
		if !reviewed {
			return errUnreviewed
		}
	}
	previous, err := tx.Channel(ctx, schemas.ChannelParams{SkillURI: row.URI, Name: target.Name})
	if err != nil || previous == version.ID {
		return err
	}
	if err := tx.SetChannel(ctx, schemas.SetChannelParams{SkillURI: row.URI, Name: target.Name, VersionID: version.ID}); err != nil {
		return err
	}
	detail := map[string]string{"channel": target.Name, "previous": previous}
	if err := tx.Record(ctx, caller, "skills.channels.move", row.NodeID, reference(row, version.ID), detail); err != nil {
		return err
	}
	return tx.Emit(ctx, domain.Event{Action: "channel", URI: row.URI, Version: version.ID, Node: row.NodeID, Detail: detail})
}

func (s *Release) MoveChannel(ctx context.Context, caller iam.Caller, in models.ChannelInput) error {
	uri := s.canonical(in.URI())
	if err := skill.CheckChannel(in.Channel); err != nil {
		return problem.Invalid("%v", err)
	}
	if _, err := s.permit(ctx, caller, uri, policy.Write, "skills.channels.move"); err != nil {
		return err
	}
	return s.change(ctx, uri, func(tx *repositories.Tx, row schemas.Skill) error {
		return s.move(ctx, tx, caller, row, schemas.Channel{Name: in.Channel, VersionID: in.Body.Version})
	})
}

func (s *Release) RemoveChannel(ctx context.Context, caller iam.Caller, in models.ChannelPath) error {
	uri := s.canonical(in.URI())
	const action = "skills.channels.delete"
	if _, err := s.permit(ctx, caller, uri, policy.Write, action); err != nil {
		return err
	}
	return s.change(ctx, uri, func(tx *repositories.Tx, row schemas.Skill) error {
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
		detail := map[string]string{"channel": in.Channel, "previous": previous}
		if err := tx.Record(ctx, caller, action, row.NodeID, reference(row, previous), detail); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Action: "channel", URI: uri, Node: row.NodeID, Detail: detail})
	})
}

func (s *Release) Withdraw(ctx context.Context, caller iam.Caller, in models.WithdrawInput) (models.Version, error) {
	uri, state := s.canonical(in.URI()), in.Body.State
	permission, from, action := policy.Write, []string{skill.Published}, "yank"
	if state == skill.Revoked {
		permission, from, action = policy.Manage, []string{skill.Published, skill.Yanked}, "revoke"
	}
	if _, err := s.permit(ctx, caller, uri, permission, "skills.versions."+action); err != nil {
		return models.Version{}, err
	}
	version, err := s.lookup(ctx, s.store.Queries, schemas.VersionParams{SkillURI: uri, ID: in.Version})
	if err != nil {
		return models.Version{}, err
	}
	err = s.change(ctx, uri, func(tx *repositories.Tx, row schemas.Skill) error {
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
		if state == skill.Revoked {
			if err := tx.RevokeBlob(ctx, schemas.RevokeBlobParams{Owner: row.Owner, Digest: version.ID}); err != nil {
				return err
			}
		}
		detail := map[string]any{"channels": removed, "previous": version.State}
		if err := tx.Record(ctx, caller, "skills.versions."+action, row.NodeID, reference(row, version.ID), detail); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Action: action, URI: uri, Version: version.ID, Node: row.NodeID, Detail: detail})
	})
	if err != nil {
		return models.Version{}, err
	}
	version.State = state
	return s.version(version), nil
}

func (s *Release) Delete(ctx context.Context, caller iam.Caller, in models.VersionPath) error {
	uri := s.canonical(in.URI())
	const action = "skills.versions.delete"
	if _, err := s.permit(ctx, caller, uri, policy.Write, action); err != nil {
		return err
	}
	var owner string
	var digests []string
	err := s.change(ctx, uri, func(tx *repositories.Tx, row schemas.Skill) error {
		version, err := s.lookup(ctx, tx.Queries, schemas.VersionParams{SkillURI: uri, ID: in.Version})
		if err != nil {
			return err
		}
		if !slices.Contains([]string{skill.Draft, skill.Rejected}, version.State) {
			return problem.Conflict("Only draft and rejected versions can be deleted; version %s is %s, so yank or revoke it instead", version.ID, version.State)
		}
		used, err := tx.Digests(ctx, schemas.DigestsParams{SkillURI: uri, VersionID: version.ID})
		if err != nil {
			return err
		}
		owner, digests = row.Owner, used
		if err := tx.DeleteVersion(ctx, schemas.DeleteVersionParams{SkillURI: uri, ID: version.ID}); err != nil {
			return err
		}
		if err := tx.Record(ctx, caller, action, row.NodeID, reference(row, version.ID), map[string]string{"state": version.State}); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Action: "delete", URI: uri, Version: version.ID, Node: row.NodeID})
	})
	if err != nil {
		return err
	}
	s.purge(ctx, owner, digests)
	return nil
}

func (s *Release) Erase(ctx context.Context, caller iam.Caller, in models.BlobPath) (models.Erasure, error) {
	const action = "skills.blobs.erase"
	slug, space, _ := strings.Cut(in.Owner, "/")
	tenant, ok := s.iam.Tree().Resolve(slug)
	if !ok || tenant.Root() || space != "" && (!strings.HasPrefix(space, skill.Personal) || strings.Contains(space, "/")) {
		return models.Erasure{}, problem.NotFound("Owner %s not found", in.Owner)
	}
	object := iam.Reference{Type: "blob", ID: in.Owner + "@" + in.Digest}
	root := s.root()
	if err := s.authorize(ctx, caller, policy.Manage, s.iam.Node(root), action, tenant.ID, object); err != nil {
		return models.Erasure{}, err
	}
	if err := s.store.EraseBlob(ctx, schemas.EraseBlobParams{Owner: in.Owner, Digest: in.Digest}); err != nil {
		return models.Erasure{}, err
	}
	rows, err := s.store.Referencing(ctx, schemas.ReferencingParams{Owner: in.Owner, Digest: in.Digest})
	if err != nil {
		return models.Erasure{}, err
	}
	erasure := models.Erasure{Revoked: []models.Revocation{}}
	for _, referenced := range rows {
		err := s.change(ctx, referenced.SkillURI, func(tx *repositories.Tx, row schemas.Skill) error {
			version, err := s.lookup(ctx, tx.Queries, schemas.VersionParams{SkillURI: row.URI, ID: referenced.VersionID})
			if err != nil || version.State == skill.Revoked {
				return err
			}
			if _, err := tx.SetState(ctx, schemas.SetStateParams{State: skill.Revoked, SkillURI: row.URI, ID: version.ID, States: []string{version.State}}); err != nil {
				return err
			}
			channels, err := tx.Channels(ctx, row.URI)
			if err != nil {
				return err
			}
			removed := []string{}
			for _, channel := range channels {
				if channel.VersionID != version.ID {
					continue
				}
				if _, err := tx.DeleteChannel(ctx, schemas.DeleteChannelParams{SkillURI: row.URI, Name: channel.Name}); err != nil {
					return err
				}
				removed = append(removed, channel.Name)
			}
			if err := tx.RevokeBlob(ctx, schemas.RevokeBlobParams{Owner: row.Owner, Digest: version.ID}); err != nil {
				return err
			}
			detail := map[string]any{"channels": removed, "previous": version.State, "erased": in.Digest}
			if err := tx.Record(ctx, caller, "skills.versions.revoke", row.NodeID, reference(row, version.ID), detail); err != nil {
				return err
			}
			erasure.Revoked = append(erasure.Revoked, models.Revocation{URI: row.URI, Version: version.ID})
			return tx.Emit(ctx, domain.Event{Action: "revoke", URI: row.URI, Version: version.ID, Node: row.NodeID, Detail: detail})
		})
		if err != nil {
			return models.Erasure{}, err
		}
	}
	if err := s.storage.Delete(ctx, content.Blob(in.Owner, in.Digest)); err != nil {
		return models.Erasure{}, problem.BadGateway("Failed to delete from content storage: %v", err)
	}
	return erasure, s.store.Tx(ctx, func(tx *repositories.Tx) error {
		return tx.Record(ctx, caller, action, tenant.ID, object, erasure)
	})
}
