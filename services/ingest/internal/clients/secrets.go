package clients

import (
	"context"
	"fmt"

	"github.com/rs/zerolog"
	"github.com/zricethezav/gitleaks/v8/config"
	"github.com/zricethezav/gitleaks/v8/detect"
	"github.com/zricethezav/gitleaks/v8/logging"
	"github.com/zricethezav/gitleaks/v8/sources"

	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
)

const decodeDepth = 5

type Gitleaks struct {
	rules config.Config
}

func NewGitleaks() (*Gitleaks, error) {
	logging.Logger = zerolog.Nop()
	detector, err := detect.NewDetectorDefaultConfig()
	if err != nil {
		return nil, fmt.Errorf("load gitleaks rules: %w", err)
	}
	rules := detector.Config
	for i, list := range rules.Allowlists {
		rules.Allowlists[i] = &config.Allowlist{
			Description:    list.Description,
			MatchCondition: list.MatchCondition,
			Commits:        list.Commits,
			RegexTarget:    list.RegexTarget,
			Regexes:        list.Regexes,
			StopWords:      list.StopWords,
		}
	}
	return &Gitleaks{rules: rules}, nil
}

func (g *Gitleaks) Detect(ctx context.Context, content domain.Content) ([]domain.Finding, error) {
	detector := detect.NewDetector(g.rules)
	detector.MaxDecodeDepth, detector.IgnoreGitleaksAllow = decodeDepth, true
	leaks, err := detector.DetectSource(ctx, corpus(content))
	if err != nil {
		return nil, fmt.Errorf("detect secrets: %w", err)
	}
	var findings []domain.Finding
	for _, leak := range leaks {
		message := fmt.Sprintf("Possible secret file matching gitleaks rule %s", leak.RuleID)
		if leak.StartLine > 0 {
			message = fmt.Sprintf("Possible secret matching gitleaks rule %s (line %d, column %d)", leak.RuleID, leak.StartLine, leak.StartColumn)
		}
		findings = append(findings, domain.Finding{Severity: domain.Error, Field: leak.File, Message: message})
	}
	return findings, nil
}

type corpus domain.Content

func (c corpus) Fragments(ctx context.Context, yield sources.FragmentsFunc) error {
	for _, file := range c.Files {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := yield(sources.Fragment{Raw: string(c.Data[file.Path]), FilePath: file.Path, StartLine: 1}, nil); err != nil {
			return err
		}
	}
	return nil
}
