package ingest

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"golang.org/x/oauth2"

	"github.com/opendesign-os/skillroute/packages/go/adapter"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

//go:generate go tool oapi-codegen -config oapi-codegen.yaml ../../../services/ingest/docs/openapi.json

type doer struct {
	client *http.Client
}

func (d doer) Do(request *http.Request) (*http.Response, error) {
	response, err := d.client.Do(request)
	if err != nil || response.StatusCode < http.StatusMultipleChoices {
		return response, err
	}
	defer func() { _ = response.Body.Close() }()
	err = problem.Decode(response)
	var failure *problem.ErrorModel
	if errors.As(err, &failure) {
		for _, detail := range failure.Errors {
			failure.Detail += fmt.Sprintf("\n- %s: %s", detail.Location, detail.Message)
		}
	}
	return nil, err
}

type Publisher struct {
	client *ClientWithResponses
}

func New(server string, source oauth2.TokenSource) (*Publisher, error) {
	transport := otelhttp.NewTransport(nil)
	if source != nil {
		transport = &oauth2.Transport{Source: source, Base: transport}
	}
	client, err := NewClientWithResponses(server, WithHTTPClient(doer{client: &http.Client{Timeout: 2 * time.Minute, Transport: transport}}))
	if err != nil {
		return nil, err
	}
	return &Publisher{client: client}, nil
}

func (p *Publisher) Upload(ctx context.Context, in adapter.UploadParams, editors ...RequestEditorFn) (adapter.Submission, error) {
	archive, err := pack(in.Files)
	if err != nil {
		return adapter.Submission{}, err
	}
	response, err := p.client.UploadWithBodyWithResponse(ctx, &UploadParams{Namespace: optional(in.Namespace), Channel: optional(in.Channel)}, "application/zip", bytes.NewReader(archive), editors...)
	if err != nil {
		return adapter.Submission{}, err
	}
	return submission(response.JSON200)
}

func (p *Publisher) Revise(ctx context.Context, in adapter.ReviseParams, editors ...RequestEditorFn) (adapter.Submission, error) {
	root, err := skill.Root(in.URI)
	if err != nil {
		return adapter.Submission{}, problem.Invalid("%v", err)
	}
	files := make([]Edit, len(in.Files))
	for i, file := range in.Files {
		files[i] = Edit(file)
	}
	response, err := p.client.CreateVersionWithResponse(ctx, skill.Path(root), Revision{Version: optional(in.Version), Channel: optional(in.Channel), Files: files, Remove: in.Remove}, editors...)
	if err != nil {
		return adapter.Submission{}, err
	}
	return submission(response.JSON200)
}

func (p *Publisher) Update(ctx context.Context, in adapter.UpdateParams, editors ...RequestEditorFn) (adapter.Skill, error) {
	root, err := skill.Root(in.URI)
	if err != nil {
		return adapter.Skill{}, problem.Invalid("%v", err)
	}
	change, changed, err := amend(in)
	if err != nil {
		return adapter.Skill{}, err
	}
	values, err := overrides(in)
	if err != nil {
		return adapter.Skill{}, err
	}
	path := skill.Path(root)
	found, err := p.client.GetSkillWithResponse(ctx, path, editors...)
	if err != nil {
		return adapter.Skill{}, err
	}
	current := found.JSON200
	out := adapter.Skill{URI: skill.Entry(current.URI), Status: string(current.Status), Listed: current.Listed, Successor: successor(current.Successor), Overrides: map[string]any{}}
	for field, value := range current.Overrides {
		out.Overrides[field] = stored(field, value)
	}
	var applied []string
	fail := func(err error) (adapter.Skill, error) {
		var failure *problem.ErrorModel
		if errors.As(err, &failure) && len(applied) > 0 {
			failure.Detail += fmt.Sprintf("\nAlready applied: %s", strings.Join(applied, ", "))
		}
		return adapter.Skill{}, err
	}
	if len(changed) > 0 {
		response, err := p.client.UpdateSkillWithResponse(ctx, path, change, editors...)
		if err != nil {
			return fail(err)
		}
		out.Status, out.Listed, out.Successor = string(response.JSON200.Status), response.JSON200.Listed, successor(response.JSON200.Successor)
		applied = append(applied, changed...)
	}
	for _, field := range slices.Sorted(maps.Keys(values)) {
		response, err := p.client.SetOverrideWithResponse(ctx, path, field, Override{Value: values[field]}, editors...)
		if err != nil {
			return fail(err)
		}
		out.Overrides[string(field)] = stored(string(field), response.JSON200.Value)
		applied = append(applied, string(field))
	}
	for _, field := range in.Reset {
		if _, ok := out.Overrides[field]; !ok {
			continue
		}
		if _, err := p.client.RemoveOverrideWithResponse(ctx, path, RemoveOverrideParamsField(field), editors...); err != nil {
			return fail(err)
		}
		delete(out.Overrides, field)
		applied = append(applied, "reset of "+field)
	}
	return out, nil
}

func amend(in adapter.UpdateParams) (SkillChange, []string, error) {
	change := SkillChange{Listed: in.Listed}
	var changed []string
	if in.Status != "" {
		change.Status = new(SkillChangeStatus(in.Status))
		changed = append(changed, "status")
	}
	if in.Listed != nil {
		changed = append(changed, "listed")
	}
	if in.Successor != nil {
		target := *in.Successor
		if target != "" {
			root, err := skill.Root(target)
			if err != nil {
				return change, nil, problem.Invalid("successor: %v", err)
			}
			target = root
		}
		change.Successor = &target
		changed = append(changed, "successor")
	}
	return change, changed, nil
}

func overrides(in adapter.UpdateParams) (map[SetOverrideParamsField]any, error) {
	values := map[SetOverrideParamsField]any{}
	if in.Domain != "" {
		values[SetOverrideParamsFieldDomain] = in.Domain
	}
	if in.Tags != nil {
		values[SetOverrideParamsFieldTags] = in.Tags
	}
	if in.Requires != nil {
		roots := make([]string, len(in.Requires))
		for i, uri := range in.Requires {
			root, err := skill.Root(uri)
			if err != nil {
				return nil, problem.Invalid("requires: %v", err)
			}
			roots[i] = root
		}
		values[SetOverrideParamsFieldRequires] = roots
	}
	if in.Questions != nil {
		values[SetOverrideParamsFieldQuestions] = in.Questions
	}
	for _, field := range in.Reset {
		if !RemoveOverrideParamsField(field).Valid() {
			return nil, problem.Invalid("Cannot reset %q: it is not an override field", field)
		}
		if _, ok := values[SetOverrideParamsField(field)]; ok {
			return nil, problem.Invalid("%s is both set and reset", field)
		}
	}
	return values, nil
}

func stored(field string, value any) any {
	items, ok := value.([]any)
	if field != string(SetOverrideParamsFieldRequires) || !ok {
		return value
	}
	entries := make([]any, len(items))
	for i, item := range items {
		entries[i] = item
		if uri, ok := item.(string); ok {
			entries[i] = skill.Entry(uri)
		}
	}
	return entries
}

func successor(uri *string) string {
	if uri == nil || *uri == "" {
		return ""
	}
	return skill.Entry(*uri)
}

func pack(files []adapter.File) ([]byte, error) {
	if !slices.ContainsFunc(files, func(file adapter.File) bool { return file.Path == skill.Filename }) {
		return nil, problem.Invalid("files need SKILL.md at the root of the skill directory")
	}
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, file := range files {
		data := []byte(file.Text)
		if file.Data != "" {
			decoded, err := base64.StdEncoding.DecodeString(file.Data)
			if err != nil || file.Text != "" {
				return nil, problem.Invalid("File %s needs either text or base64 data", file.Path)
			}
			data = decoded
		}
		entry, err := writer.Create(file.Path)
		if err == nil {
			_, err = entry.Write(data)
		}
		if err != nil {
			return nil, problem.Invalid("File %s: %v", file.Path, err)
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func submission(results *Results) (adapter.Submission, error) {
	if results == nil || len(results.Results) == 0 {
		return adapter.Submission{}, errors.New("ingest returned no result")
	}
	result := results.Results[0]
	findings := make([]adapter.Finding, len(result.Findings))
	var builder strings.Builder
	if result.Error != nil {
		builder.WriteString(*result.Error)
	}
	for i, finding := range result.Findings {
		findings[i] = adapter.Finding{Severity: string(finding.Severity), Field: finding.Field, Message: finding.Message}
		fmt.Fprintf(&builder, "\n- %s [%s] %s", finding.Severity, finding.Field, finding.Message)
	}
	if result.Error != nil {
		return adapter.Submission{}, problem.Invalid("%s", builder.String())
	}
	return adapter.Submission{URI: skill.Entry(result.URI), Version: text(result.Version), Label: text(result.Label), State: text(result.State), Created: result.Created, Findings: findings}, nil
}

func text(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
