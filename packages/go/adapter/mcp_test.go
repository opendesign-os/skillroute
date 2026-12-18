package adapter

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

const refunds = "skill://acme/billing/refunds"

type fake struct {
	tasks    []protocol.Task
	outcomes []protocol.Outcome
}

func (f *fake) Route(_ context.Context, task protocol.Task) (protocol.Trace, error) {
	f.tasks = append(f.tasks, task)
	id := "trace"
	return protocol.Trace{ID: &id, Decision: protocol.Route, Skills: []protocol.Candidate{{URI: refunds, Version: "sha256:1", Reason: protocol.Recall}}}, nil
}

func (f *fake) List(context.Context, protocol.SkillQuery) (protocol.Skills, error) {
	return protocol.Skills{}, nil
}

func (f *fake) Get(_ context.Context, in protocol.SkillPath) (protocol.Manifest, error) {
	return protocol.Manifest{URI: in.URI(), Version: "sha256:1", Frontmatter: map[string]any{"name": "refunds"}, Files: []protocol.File{{URI: skill.Entry(in.URI()), Digest: "sha256:2", Size: 9}}}, nil
}

func (f *fake) Read(_ context.Context, in protocol.FilePath) (skill.Content, error) {
	return skill.Content{URI: in.URI(), Version: in.Version, Digest: "sha256:2", Type: "text/markdown", Data: []byte("# Refunds")}, nil
}

func (f *fake) Feedback(_ context.Context, outcome protocol.Outcome) error {
	f.outcomes = append(f.outcomes, outcome)
	return nil
}

func connect(t *testing.T, server *mcp.Server) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	near, far := mcp.NewInMemoryTransports()
	if _, err := server.Connect(ctx, far, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, near, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func call(t *testing.T, session *mcp.ClientSession, name string, arguments any, out any) *mcp.CallToolResult {
	t.Helper()
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		t.Fatal(err)
	}
	if out != nil && !result.IsError {
		data, _ := json.Marshal(result.StructuredContent)
		if err := json.Unmarshal(data, out); err != nil {
			t.Fatal(err)
		}
	}
	return result
}

func TestTools(t *testing.T) {
	listed, err := connect(t, NewServer(&fake{}, "test", slog.New(slog.DiscardHandler))).ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range listed.Tools {
		hints := tool.Annotations
		switch {
		case tool.Title == "" || hints == nil || hints.OpenWorldHint == nil || *hints.OpenWorldHint:
			t.Errorf("%s: needs a title and openWorldHint false, got %+v", tool.Name, hints)
		case tool.Name == "feedback" && (hints.ReadOnlyHint || hints.DestructiveHint == nil || *hints.DestructiveHint):
			t.Errorf("feedback: needs readOnlyHint false and destructiveHint false, got %+v", hints)
		case tool.Name != "feedback" && !hints.ReadOnlyHint:
			t.Errorf("%s: needs readOnlyHint true", tool.Name)
		}
	}
}

func TestRoute(t *testing.T) {
	backend := &fake{}
	session := connect(t, NewServer(backend, "test", slog.New(slog.DiscardHandler)))
	var routed RouteResult
	call(t, session, "route", RouteParams{Request: "refund an order", Active: []string{skill.Entry(refunds)}}, &routed)
	if got := backend.tasks[0].Active; len(got) != 1 || got[0] != refunds {
		t.Errorf("active reached the router as %v, want %s", got, refunds)
	}
	if routed.Skills[0].URI != skill.Entry(refunds) || routed.Trace != "trace" {
		t.Errorf("route returned %+v", routed)
	}
	var loaded LoadResult
	result := call(t, session, "load", LoadParams{URI: routed.Skills[0].URI, Trace: routed.Trace}, &loaded)
	if !strings.HasPrefix(loaded.Text, "[MCP skill | server=skillroute") || !strings.HasSuffix(loaded.Text, "# Refunds") || loaded.URI != skill.Entry(refunds) {
		t.Errorf("load returned %+v", loaded)
	}
	if text, ok := result.Content[0].(*mcp.TextContent); !ok || !strings.Contains(text.Text, `"text"`) {
		t.Errorf("load content is not the structured result as JSON: %+v", result.Content)
	}
	if got := backend.outcomes; len(got) != 1 || got[0].URI != refunds || got[0].Source != protocol.Load {
		t.Errorf("load recorded %+v", got)
	}
	if result := call(t, session, "load", LoadParams{URI: refunds}, nil); !result.IsError {
		t.Error("load accepted a skill URI without SKILL.md")
	}
}

func TestChoice(t *testing.T) {
	backend := &fake{}
	handler := &adapter{observer: &observer{log: slog.New(slog.DiscardHandler)}, backend: backend}
	answer := &mcp.ElicitResult{Action: "accept", Content: map[string]any{"skill": skill.Entry(refunds)}}
	request := &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{InputResponses: mcp.InputResponseMap{"skill": answer}, RequestState: "trace"}}
	if _, _, err := handler.route(context.Background(), request, RouteParams{Request: "refund an order"}); err != nil {
		t.Fatal(err)
	}
	if got := backend.outcomes; len(got) != 1 || got[0].Trace != "trace" || got[0].URI != refunds || got[0].Source != protocol.Choice {
		t.Errorf("choice recorded %+v", got)
	}
	if got := backend.tasks[0].Request; !strings.HasSuffix(got, "\n"+refunds) {
		t.Errorf("choice reached the router as %q", got)
	}
}
