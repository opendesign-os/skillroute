package adapter

import (
	"context"
	"log/slog"
	"testing"

	"github.com/opendesign-os/skillroute/packages/go/problem"
)

type publisher struct {
	updates []UpdateParams
}

func (p *publisher) Upload(_ context.Context, in UploadParams) (Submission, error) {
	if len(in.Files) == 0 {
		return Submission{}, problem.Invalid("files need SKILL.md at the root of the skill directory")
	}
	return Submission{URI: "skill://acme/~alice/notes/SKILL.md", Version: "sha256:1", State: "draft", Created: true, Findings: []Finding{}}, nil
}

func (p *publisher) Update(_ context.Context, in UpdateParams) (Submission, error) {
	p.updates = append(p.updates, in)
	return Submission{URI: in.URI, Version: "sha256:2", State: "draft", Findings: []Finding{}}, nil
}

func TestIngest(t *testing.T) {
	backend := &publisher{}
	session := connect(t, NewIngestServer(backend, "test", slog.New(slog.DiscardHandler)))
	listed, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range listed.Tools {
		hints := tool.Annotations
		if tool.Title == "" || hints == nil || hints.ReadOnlyHint || !hints.IdempotentHint || hints.DestructiveHint == nil || *hints.DestructiveHint || hints.OpenWorldHint == nil || *hints.OpenWorldHint {
			t.Errorf("%s: needs a title, readOnlyHint false, destructiveHint false, idempotentHint true and openWorldHint false, got %+v", tool.Name, hints)
		}
	}
	var uploaded Submission
	call(t, session, "upload", UploadParams{Files: []File{{Path: "SKILL.md", Text: "---\nname: notes\n---\n"}}}, &uploaded)
	if !uploaded.Created || uploaded.URI != "skill://acme/~alice/notes/SKILL.md" {
		t.Errorf("upload returned %+v", uploaded)
	}
	if result := call(t, session, "upload", UploadParams{Files: []File{}}, nil); !result.IsError {
		t.Error("a rejected upload did not come back as a tool error")
	}
	call(t, session, "update", UpdateParams{URI: "skill://acme/~alice/notes/SKILL.md", Remove: []string{"notes.md"}}, nil)
	if len(backend.updates) != 1 || backend.updates[0].Remove[0] != "notes.md" {
		t.Errorf("update reached the backend as %+v", backend.updates)
	}
}
