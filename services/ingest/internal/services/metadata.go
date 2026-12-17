package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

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

type Metadata struct {
	*base
	annotator domain.Annotator
	domains   []string
}

func (s *Metadata) generate(ctx context.Context, owner schemas.Skill, parsed domain.Content) (domain.Annotation, []domain.Finding, error) {
	document := parsed.Document
	declared := domain.Declare(document)
	var generated domain.Annotation
	if s.annotator != nil {
		var err error
		if generated, err = s.annotator.Annotate(ctx, owner.URI, document, declared); err != nil {
			return domain.Annotation{}, nil, fmt.Errorf("generate metadata: %w", err)
		}
	}
	combined := domain.Combine(s.domains, document.Description, declared, domain.Infer(parsed), generated)
	requires, err := s.resolve(ctx, owner, combined.Requires)
	if err != nil {
		return domain.Annotation{}, nil, err
	}
	combined.Requires = requires
	var findings []domain.Finding
	if value := declared.Domain; value != "" && !slices.Contains(s.domains, value) {
		findings = append(findings, domain.Finding{Severity: domain.Warning, Field: "metadata.domain", Message: fmt.Sprintf("metadata.domain %q is not in the domain list and was ignored", value)})
	}
	return combined, findings, nil
}

func (s *Metadata) resolve(ctx context.Context, owner schemas.Skill, requires []domain.Requirement) ([]domain.Requirement, error) {
	out := make([]domain.Requirement, 0, len(requires))
	seen := map[string]bool{}
	for _, requirement := range requires {
		candidates, err := s.candidates(ctx, requirement.Ref)
		if err != nil {
			return nil, err
		}
		var matches []string
		itself := false
		for _, candidate := range candidates {
			switch {
			case candidate.URI == owner.URI:
				itself = true
			case reachable(owner, candidate):
				matches = append(matches, candidate.URI)
			}
		}
		if itself && len(matches) == 0 {
			continue
		}
		requirement.URI = ""
		if len(matches) == 1 {
			requirement.URI = matches[0]
		}
		if requirement.URI != "" && seen[requirement.URI] {
			continue
		}
		seen[requirement.URI] = requirement.URI != ""
		out = append(out, requirement)
	}
	return out, nil
}

func reachable(row, candidate schemas.Skill) bool {
	return candidate.Visibility == skill.Public || candidate.Owner == row.Owner || candidate.Owner == skill.Tenant(row.URI)
}

func (s *Metadata) candidates(ctx context.Context, reference string) ([]schemas.Skill, error) {
	path := skill.Path(strings.TrimSpace(reference))
	if !strings.Contains(path, "/") {
		return s.store.SkillsNamed(ctx, path)
	}
	parts := strings.Split(path, "/")
	for depth := len(parts); depth >= 2; depth-- {
		found, err := s.store.Skill(ctx, skill.Scheme+strings.Join(parts[:depth], "/"))
		if err == nil {
			return []schemas.Skill{found}, nil
		}
		if !postgres.Missing(err) {
			return nil, err
		}
	}
	return nil, nil
}

func (s *Metadata) SetOverride(ctx context.Context, caller iam.Caller, in models.OverrideInput) (models.Override, error) {
	uri, field := s.canonical(in.URI()), in.Field
	row, err := s.permit(ctx, caller, uri, policy.Write, "skills.overrides.update")
	if err != nil {
		return models.Override{}, err
	}
	value, err := domain.CheckOverride(field, in.Body.Value, s.domains)
	if err != nil {
		return models.Override{}, problem.Invalid("%v", err)
	}
	if field == "requires" {
		if err := s.targets(ctx, caller, row, value); err != nil {
			return models.Override{}, err
		}
	}
	err = s.change(ctx, uri, func(tx *repositories.Tx, current schemas.Skill) error {
		if err := tx.SetOverride(ctx, schemas.SetOverrideParams{URI: uri, Field: field, Value: value}); err != nil {
			return err
		}
		detail := map[string]any{"field": field, "value": value, "previous": overrides(current)[field]}
		if err := tx.Record(ctx, caller, "skills.overrides.update", current.NodeID, reference(current, ""), detail); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Action: "override", URI: uri, Node: current.NodeID, Detail: map[string]string{"field": field}})
	})
	return models.Override{Field: field, Value: value}, err
}

func (s *Metadata) targets(ctx context.Context, caller iam.Caller, row schemas.Skill, value json.RawMessage) error {
	var targets []string
	_ = json.Unmarshal(value, &targets)
	for _, target := range targets {
		if target == row.URI {
			return problem.Invalid("requires cannot point to the skill itself")
		}
		found, err := s.find(ctx, caller, target)
		if problem.Status(err) == http.StatusNotFound {
			return problem.Invalid("requires points to a skill that does not exist: %s", target)
		}
		if err != nil {
			return err
		}
		if !reachable(row, found) {
			return problem.Invalid("requires can point only to skills of the same tenant or to public skills, and a personal skill only to skills of the same personal space: %s", target)
		}
	}
	return nil
}

func (s *Metadata) ClearOverride(ctx context.Context, caller iam.Caller, in models.FieldPath) error {
	uri, field := s.canonical(in.URI()), in.Field
	const action = "skills.overrides.delete"
	if _, err := s.permit(ctx, caller, uri, policy.Write, action); err != nil {
		return err
	}
	return s.change(ctx, uri, func(tx *repositories.Tx, current schemas.Skill) error {
		removed, err := tx.ClearOverride(ctx, schemas.ClearOverrideParams{URI: uri, Field: field})
		if err != nil {
			return err
		}
		if removed == 0 {
			return problem.NotFound("Skill %s has no override for %s", uri, field)
		}
		detail := map[string]any{"field": field, "previous": overrides(current)[field]}
		if err := tx.Record(ctx, caller, action, current.NodeID, reference(current, ""), detail); err != nil {
			return err
		}
		return tx.Emit(ctx, domain.Event{Action: "override", URI: uri, Node: current.NodeID, Detail: map[string]any{"field": field, "removed": true}})
	})
}
