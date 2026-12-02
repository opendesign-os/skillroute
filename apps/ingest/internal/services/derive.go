package services

import (
	"context"
	"reflect"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/clients"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/models"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/schemas"
)

type Derive struct {
	*base
	encoder *clients.Encoder
}

func (s *Derive) Rebuild(ctx context.Context, caller domain.Caller) (models.Rebuild, error) {
	if err := s.require(ctx, caller, domain.Everything, domain.Admin); err != nil {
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
		stable, err := tx.Channel(ctx, uri, domain.Stable)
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
		if err != nil && !repositories.Missing(err) {
			return err
		}
		unchanged := err == nil && reflect.DeepEqual(current, entry)
		if err := tx.SaveEntry(ctx, schemas.SaveEntryParams(entry)); err != nil {
			return err
		}
		switch {
		case s.encoder == nil:
			return nil
		case found.Status != domain.Active:
			return s.encoder.Delete(ctx, uri)
		case unchanged:
			if patched, err := s.encoder.Patch(ctx, uri, found.Visibility); err != nil || patched {
				return err
			}
		}
		doc := c.Document
		return s.encoder.Put(ctx, uri, clients.Skill{
			Version: v.ID, Name: doc.Name, Description: doc.Description, Body: doc.Body, Questions: entry.Questions,
			Visibility: found.Visibility, OS: entry.OS, Commands: entry.Commands,
		})
	})
}

func (s *Derive) forget(ctx context.Context, tx *repositories.Tx, uri string) error {
	if err := tx.DeleteEntry(ctx, uri); err != nil || s.encoder == nil {
		return err
	}
	return s.encoder.Delete(ctx, uri)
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
