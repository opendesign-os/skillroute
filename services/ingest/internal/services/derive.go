package services

import (
	"context"
	"reflect"

	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/services/ingest/internal/schemas"
	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type Derive struct {
	*base
	encoder *encoder.Client
}

func (s *Derive) Rebuild(ctx context.Context, caller access.Caller) (models.Rebuild, error) {
	if err := s.require(ctx, caller, skill.Everything, access.Admin); err != nil {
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
		return nil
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
		if err != nil {
			return err
		}
		stable, err := tx.Channel(ctx, uri, skill.Stable)
		if err != nil {
			return err
		}
		if stable == "" {
			return s.forget(ctx, tx, uri)
		}
		v, err := tx.Version(ctx, uri, stable)
		if err != nil {
			return err
		}
		c, err := s.spec(ctx, uri, v.ID)
		if err != nil {
			return err
		}
		entry := build(found, v, c)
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
		if err := s.encode(ctx, found, v, c.Document, entry, changed); err != nil || !changed {
			return err
		}
		return tx.Emit(ctx, domain.Event{Actor: domain.System, Action: "derive", URI: uri, Version: v.ID})
	})
}

func (s *Derive) encode(ctx context.Context, found schemas.Skill, v schemas.Version, doc domain.Document, entry schemas.Entry, changed bool) error {
	switch {
	case s.encoder == nil:
		return nil
	case found.Status != skill.Active:
		return s.encoder.Delete(ctx, found.URI)
	case !changed:
		if patched, err := s.encoder.Patch(ctx, found.URI, found.Visibility); err != nil || patched {
			return err
		}
	}
	return s.encoder.Put(ctx, found.URI, encoder.Skill{
		Version: v.ID, Name: doc.Name, Description: doc.Description, Body: doc.Body, Questions: entry.Questions,
		Visibility: found.Visibility, OS: entry.OS, Commands: entry.Commands,
	})
}

func (s *Derive) forget(ctx context.Context, tx *repositories.Tx, uri string) error {
	removed, err := tx.DeleteEntry(ctx, uri)
	if err != nil {
		return err
	}
	if s.encoder != nil {
		if err := s.encoder.Delete(ctx, uri); err != nil {
			return err
		}
	}
	if removed == 0 {
		return nil
	}
	return tx.Emit(ctx, domain.Event{Actor: domain.System, Action: "derive", URI: uri})
}

func build(found schemas.Skill, v schemas.Version, c domain.Content) schemas.Entry {
	generated := domain.Annotation{}
	if a := annotation(v); a != nil {
		generated = *a
	}
	effective := domain.Effect(generated, overrides(found))
	platforms, commands := c.Scripts.Environment()
	excerpt := domain.Extract(c.Document.Description, c.Document.Body)
	return schemas.Entry{
		SkillURI: found.URI, VersionID: v.ID, Description: excerpt.Description, Headings: excerpt.Headings,
		Triggers: excerpt.Triggers, Summary: excerpt.Summary, Body: c.Document.Body, Domain: effective.Domain,
		Tags: effective.Tags, Requires: effective.Requires, Questions: effective.Questions, OS: platforms, Commands: commands,
	}
}
