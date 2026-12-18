package api

import (
	"cmp"
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/opendesign-os/skillroute/packages/go/adapter"
	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/services/ingest/internal/models"
	"github.com/opendesign-os/skillroute/services/ingest/internal/services"
)

type ingester struct {
	services *services.Services
}

func (i ingester) Upload(ctx context.Context, in adapter.UploadParams) (adapter.Submission, error) {
	entries, err := decode(in.Files)
	if err != nil {
		return adapter.Submission{}, err
	}
	if !domain.Rooted(entries) {
		return adapter.Submission{}, problem.Invalid("files need SKILL.md at the root of the skill directory")
	}
	archive, err := domain.Zip(entries)
	if err != nil {
		return adapter.Submission{}, problem.Invalid("%v", err)
	}
	return submission(i.services.Ingest.Upload(ctx, iam.FromContext(ctx), models.UploadInput{Upload: models.Upload{Namespace: in.Namespace, Channel: cmp.Or(in.Channel, skill.Stable)}, RawBody: archive}))
}

func (i ingester) Update(ctx context.Context, in adapter.UpdateParams) (adapter.Submission, error) {
	root, err := skill.Root(in.URI)
	if err != nil {
		return adapter.Submission{}, problem.Invalid("%v", err)
	}
	entries, err := decode(in.Files)
	if err != nil {
		return adapter.Submission{}, err
	}
	return submission(i.services.Ingest.Update(ctx, iam.FromContext(ctx), models.Update{URI: root, Version: in.Version, Channel: cmp.Or(in.Channel, skill.Stable), Files: entries, Remove: in.Remove}))
}

func decode(files []adapter.File) ([]domain.Entry, error) {
	entries := make([]domain.Entry, len(files))
	for i, file := range files {
		entries[i] = domain.Entry{Path: file.Path, Data: []byte(file.Text)}
		if file.Data == "" {
			continue
		}
		data, err := base64.StdEncoding.DecodeString(file.Data)
		if err != nil || file.Text != "" {
			return nil, problem.Invalid("File %s needs either text or base64 data", file.Path)
		}
		entries[i].Data = data
	}
	return entries, nil
}

func submission(results models.Results, err error) (adapter.Submission, error) {
	if err != nil {
		return adapter.Submission{}, err
	}
	result := results.Results[0]
	findings := make([]adapter.Finding, len(result.Findings))
	var builder strings.Builder
	builder.WriteString(result.Error)
	for i, finding := range result.Findings {
		findings[i] = adapter.Finding(finding)
		fmt.Fprintf(&builder, "\n- %s [%s] %s", finding.Severity, finding.Field, finding.Message)
	}
	if result.Error != "" {
		return adapter.Submission{}, problem.Invalid("%s", builder.String())
	}
	return adapter.Submission{URI: skill.Entry(result.URI), Version: result.Version, Label: result.Label, State: result.State, Created: result.Created, Findings: findings}, nil
}
