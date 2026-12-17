package services

import (
	"context"
	"net/http"
	"reflect"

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

type Derive struct {
	*base
	encoder *encoder.ClientWithResponses
}

func (s *Derive) Rebuild(ctx context.Context, caller iam.Caller) (models.Rebuild, error) {
	root := s.root()
	if err := s.authorize(ctx, caller, policy.Rebuild, s.iam.Node(root), "skills.derived.rebuild", root, iam.Reference{Type: iam.TypeNode, ID: iam.Root}); err != nil {
		return models.Rebuild{}, err
	}
	uris, err := s.store.SkillURIs(ctx)
	if err != nil {
		return models.Rebuild{}, err
	}
	err = s.store.Tx(ctx, func(tx *repositories.Tx) error {
		for _, uri := range uris {
			if err := tx.Enqueue(ctx, domain.Derive{URI: uri}); err != nil {
				return err
			}
		}
		return tx.Record(ctx, caller, "skills.derived.rebuild", root, iam.Reference{Type: iam.TypeNode, ID: iam.Root}, map[string]int{"skills": len(uris)})
	})
	return models.Rebuild{Skills: len(uris)}, err
}

func (s *Derive) Reconcile(ctx context.Context, in domain.Derive) error {
	uri := in.URI
	return s.store.Tx(ctx, func(tx *repositories.Tx) error {
		if err := tx.Lock(ctx, "derive:"+uri); err != nil {
			return err
		}
		found, err := tx.Skill(ctx, uri)
		if postgres.Missing(err) {
			return s.forget(ctx, tx, uri, 0)
		}
		if err != nil {
			return err
		}
		stable, err := tx.Channel(ctx, schemas.ChannelParams{SkillURI: uri, Name: skill.Stable})
		if err != nil {
			return err
		}
		if stable == "" {
			return s.forget(ctx, tx, uri, found.NodeID)
		}
		version, err := tx.Version(ctx, schemas.VersionParams{SkillURI: uri, ID: stable})
		if err != nil {
			return err
		}
		files, err := s.files(ctx, schemas.FilesParams{SkillURI: uri, VersionID: version.ID})
		if err != nil {
			return err
		}
		parsed, err := s.spec(ctx, uri, files)
		if err != nil {
			return err
		}
		entry := build(found, version, parsed)
		current, err := tx.Entry(ctx, uri)
		if err != nil && !postgres.Missing(err) {
			return err
		}
		changed := err != nil || !reflect.DeepEqual(current, entry)
		if changed {
			if err := tx.SaveEntry(ctx, schemas.SaveEntryParams(entry)); err != nil {
				return err
			}
		}
		document := encoder.Skill{
			Version: version.ID, Name: parsed.Document.Name, Description: parsed.Document.Description, Body: parsed.Document.Body, Questions: entry.Questions,
			Visibility: encoder.SkillVisibility(found.Visibility), OS: entry.OS, Commands: entry.Commands,
		}
		if !changed {
			return s.refresh(ctx, found, document)
		}
		if err := s.encode(ctx, found, document); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Action: "derive", URI: uri, Version: version.ID, Node: found.NodeID})
	})
}

func (s *Derive) encode(ctx context.Context, found schemas.Skill, document encoder.Skill) error {
	switch {
	case s.encoder == nil:
		return nil
	case found.Status != skill.Active:
		return s.remove(ctx, found.URI)
	}
	_, err := s.encoder.SetSkillWithResponse(ctx, skill.Path(found.URI), document)
	return err
}

func (s *Derive) refresh(ctx context.Context, found schemas.Skill, document encoder.Skill) error {
	if s.encoder == nil || found.Status != skill.Active {
		return s.encode(ctx, found, document)
	}
	_, err := s.encoder.UpdateSkillWithResponse(ctx, skill.Path(found.URI), encoder.Visibility{Visibility: encoder.VisibilityVisibility(found.Visibility)})
	if problem.Status(err) != http.StatusNotFound {
		return err
	}
	return s.encode(ctx, found, document)
}

func (s *Derive) remove(ctx context.Context, uri string) error {
	_, err := s.encoder.DeleteSkillWithResponse(ctx, skill.Path(uri))
	if problem.Status(err) == http.StatusNotFound {
		return nil
	}
	return err
}

func (s *Derive) forget(ctx context.Context, tx *repositories.Tx, uri string, node int64) error {
	removed, err := tx.DeleteEntry(ctx, uri)
	if err != nil {
		return err
	}
	if s.encoder != nil {
		if err := s.remove(ctx, uri); err != nil {
			return err
		}
	}
	if removed == 0 || node == 0 {
		return nil
	}
	return tx.Emit(ctx, domain.Event{Action: "derive", URI: uri, Node: node})
}

func build(found schemas.Skill, version schemas.Version, parsed domain.Content) schemas.Entry {
	generated := domain.Annotation{}
	if stored := annotation(version); stored != nil {
		generated = *stored
	}
	effective := domain.Effect(generated, overrides(found))
	platforms, commands := parsed.Scripts.Environment()
	excerpt := domain.Extract(parsed.Document)
	return schemas.Entry{
		SkillURI: found.URI, VersionID: version.ID, Description: excerpt.Description, Headings: excerpt.Headings,
		Triggers: excerpt.Triggers, Summary: excerpt.Summary, Body: parsed.Document.Body, Domain: effective.Domain,
		Tags: effective.Tags, Requires: effective.Requires, Questions: effective.Questions, OS: platforms, Commands: commands,
	}
}
