package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/clients"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/models"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/schemas"
)

type Metadata struct {
	*base
	chat    *clients.Chat
	domains []string
}

func (s *Metadata) Generate(ctx context.Context, owner schemas.Skill, c domain.Content) (domain.Annotation, []domain.Finding, error) {
	doc := c.Document
	declared := domain.Declare(doc)
	var generated domain.Annotation
	if s.chat != nil {
		var err error
		draft := clients.Draft{URI: owner.URI, Name: doc.Name, Description: doc.Description, Body: doc.Body}
		if generated, err = s.chat.Annotate(ctx, draft, declared); err != nil {
			return domain.Annotation{}, nil, fmt.Errorf("生成元数据失败：%w", err)
		}
	}
	combined := domain.Combine(s.domains, doc.Description, declared, domain.Infer(c), generated)
	requires, err := s.resolve(ctx, owner, combined.Requires)
	if err != nil {
		return domain.Annotation{}, nil, err
	}
	combined.Requires = requires
	var findings []domain.Finding
	if d := declared.Domain; d != "" && !slices.Contains(s.domains, d) {
		findings = append(findings, domain.Finding{Severity: domain.Warning, Field: "metadata.domain", Message: fmt.Sprintf("metadata.domain %q 不在领域列表里，已忽略", d)})
	}
	return combined, findings, nil
}

func (s *Metadata) resolve(ctx context.Context, owner schemas.Skill, requires []domain.Requirement) ([]domain.Requirement, error) {
	out := make([]domain.Requirement, 0, len(requires))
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
			case c.Owner == owner.Owner || c.Visibility == domain.Public:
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

func (s *Metadata) candidates(ctx context.Context, ref string) ([]schemas.Skill, error) {
	path := domain.Path(strings.TrimSpace(ref))
	if !strings.Contains(path, "/") {
		return s.store.SkillsNamed(ctx, path)
	}
	parts := strings.Split(path, "/")
	for n := len(parts); n >= 2; n-- {
		found, err := s.store.Skill(ctx, domain.Scheme+strings.Join(parts[:n], "/"))
		if err == nil {
			return []schemas.Skill{found}, nil
		}
		if !repositories.Missing(err) {
			return nil, err
		}
	}
	return nil, nil
}

func (s *Metadata) SetOverride(ctx context.Context, caller domain.Caller, in models.OverrideInput) (models.Override, error) {
	uri, field := in.URI(), in.Field
	if _, err := s.permit(ctx, caller, uri, domain.Write); err != nil {
		return models.Override{}, err
	}
	value, err := domain.CheckOverride(field, in.Body.Value, s.domains)
	if err != nil {
		return models.Override{}, Invalid(err)
	}
	if field == "requires" {
		if err := s.targets(ctx, caller, uri, value); err != nil {
			return models.Override{}, err
		}
	}
	err = s.change(ctx, uri, func(tx *repositories.Tx, _ schemas.Skill) error {
		if err := tx.SetOverride(ctx, uri, field, value); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Actor: caller.User, Action: "override", URI: uri, Detail: map[string]string{"field": field}})
	})
	return models.Override{Field: field, Value: value}, err
}

func (s *Metadata) targets(ctx context.Context, caller domain.Caller, uri string, value json.RawMessage) error {
	var targets []string
	_ = json.Unmarshal(value, &targets)
	for _, target := range targets {
		if target == uri {
			return unprocessable("requires 不能指向自己")
		}
		found, _, err := s.visible(ctx, caller, target)
		var problem *models.ErrorModel
		if errors.As(err, &problem) && problem.Status == http.StatusNotFound {
			return unprocessable("requires 指向不存在的技能 %s", target)
		}
		if err != nil {
			return err
		}
		if found.Owner != domain.Owner(uri) && found.Visibility != domain.Public {
			return unprocessable("requires 只能指向同一所有者的技能或 public 技能：%s", target)
		}
	}
	return nil
}

func (s *Metadata) ClearOverride(ctx context.Context, caller domain.Caller, in models.FieldPath) error {
	uri, field := in.URI(), in.Field
	if _, err := s.permit(ctx, caller, uri, domain.Write); err != nil {
		return err
	}
	return s.change(ctx, uri, func(tx *repositories.Tx, _ schemas.Skill) error {
		removed, err := tx.ClearOverride(ctx, uri, field)
		if err != nil {
			return err
		}
		if removed == 0 {
			return missing("技能 %s 没有 %s 的修正", uri, field)
		}
		return tx.Emit(ctx, domain.Event{Actor: caller.User, Action: "override", URI: uri, Detail: map[string]any{"field": field, "removed": true}})
	})
}
