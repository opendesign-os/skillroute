package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/events"
	domain "github.com/opendesign-os/skillroute/apps/ingest/src/domain/services"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/database"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/external"
	"github.com/opendesign-os/skillroute/apps/ingest/src/models"
	"github.com/opendesign-os/skillroute/apps/ingest/src/repositories"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
)

type Metadata struct {
	*base
	chat    *external.Chat
	domains []string
}

func (s *Metadata) Generate(ctx context.Context, owner models.Skill, c value_objects.Content) (value_objects.Annotation, []value_objects.Finding, error) {
	doc := c.Document
	declared := domain.Declare(doc)
	var generated value_objects.Annotation
	if s.chat != nil {
		var err error
		draft := external.Draft{URI: owner.URI, Name: doc.Name, Description: doc.Description, Body: doc.Body}
		if generated, err = s.chat.Annotate(ctx, draft, declared); err != nil {
			return value_objects.Annotation{}, nil, fmt.Errorf("生成元数据失败：%w", err)
		}
	}
	combined := domain.Combine(s.domains, doc.Description, declared, domain.Infer(c), generated)
	requires, err := s.resolve(ctx, owner, combined.Requires)
	if err != nil {
		return value_objects.Annotation{}, nil, err
	}
	combined.Requires = requires
	var findings []value_objects.Finding
	if d := declared.Domain; d != "" && !slices.Contains(s.domains, d) {
		findings = append(findings, value_objects.Finding{Severity: value_objects.Warning, Field: "metadata.domain", Message: fmt.Sprintf("metadata.domain %q 不在领域列表里，已忽略", d)})
	}
	return combined, findings, nil
}

func (s *Metadata) resolve(ctx context.Context, owner models.Skill, requires []value_objects.Requirement) ([]value_objects.Requirement, error) {
	out := make([]value_objects.Requirement, 0, len(requires))
	seen := map[string]bool{}
	for _, r := range requires {
		candidates, err := s.candidates(ctx, r.Ref)
		if err != nil {
			return nil, err
		}
		var matches []string
		itself := false
		for _, c := range candidates {
			switch {
			case c.URI == owner.URI:
				itself = true
			case c.Owner == owner.Owner || c.Visibility == entities.Public:
				matches = append(matches, c.URI)
			}
		}
		if itself && len(matches) == 0 {
			continue
		}
		r.URI = ""
		if len(matches) == 1 {
			r.URI = matches[0]
		}
		if r.URI != "" && seen[r.URI] {
			continue
		}
		seen[r.URI] = r.URI != ""
		out = append(out, r)
	}
	return out, nil
}

func (s *Metadata) candidates(ctx context.Context, ref string) ([]models.Skill, error) {
	path := value_objects.Path(strings.TrimSpace(ref))
	if !strings.Contains(path, "/") {
		return s.store.SkillsNamed(ctx, path)
	}
	parts := strings.Split(path, "/")
	for n := len(parts); n >= 2; n-- {
		found, err := s.store.Skill(ctx, value_objects.Scheme+strings.Join(parts[:n], "/"))
		if err == nil {
			return []models.Skill{found}, nil
		}
		if !database.Missing(err) {
			return nil, err
		}
	}
	return nil, nil
}

func (s *Metadata) SetOverride(ctx context.Context, caller entities.Caller, uri, field string, raw json.RawMessage) (schemas.Override, error) {
	if _, err := s.permit(ctx, caller, uri, value_objects.Write, "修正"); err != nil {
		return schemas.Override{}, err
	}
	value, err := domain.CheckOverride(field, raw, s.domains)
	if err != nil {
		return schemas.Override{}, Invalid(err)
	}
	if field == "requires" {
		if err := s.targets(ctx, caller, uri, value); err != nil {
			return schemas.Override{}, err
		}
	}
	err = s.change(ctx, uri, func(tx *repositories.Tx, _ models.Skill) error {
		if err := tx.SetOverride(ctx, uri, field, value); err != nil {
			return err
		}
		return tx.Emit(ctx, events.Event{Actor: caller.User, Action: "override", URI: uri, Detail: map[string]string{"field": field}})
	})
	return schemas.Override{Field: field, Value: value}, err
}

func (s *Metadata) targets(ctx context.Context, caller entities.Caller, uri string, value json.RawMessage) error {
	var targets []string
	_ = json.Unmarshal(value, &targets)
	for _, target := range targets {
		if target == uri {
			return unprocessable("requires 不能指向自己")
		}
		if _, _, err := s.visible(ctx, caller, target); err != nil {
			var problem *schemas.ErrorModel
			if errors.As(err, &problem) && problem.Status == http.StatusNotFound {
				return unprocessable("requires 指向不存在的技能 %s", target)
			}
			return err
		}
	}
	return nil
}

func (s *Metadata) ClearOverride(ctx context.Context, caller entities.Caller, uri, field string) error {
	if _, err := s.permit(ctx, caller, uri, value_objects.Write, "修正"); err != nil {
		return err
	}
	return s.change(ctx, uri, func(tx *repositories.Tx, _ models.Skill) error {
		removed, err := tx.ClearOverride(ctx, uri, field)
		if err != nil {
			return err
		}
		if !removed {
			return missing("技能 %s 没有 %s 的修正", uri, field)
		}
		return tx.Emit(ctx, events.Event{Actor: caller.User, Action: "override", URI: uri, Detail: map[string]any{"field": field, "removed": true}})
	})
}
