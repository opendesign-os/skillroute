package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/opendesign-os/skillroute/apps/router/internal/domain"
	"github.com/opendesign-os/skillroute/apps/router/internal/models"
	"github.com/opendesign-os/skillroute/libs/go/rest"
	"github.com/opendesign-os/skillroute/libs/go/skill"
)

const (
	refunds  = "skill://acme/billing/refunds"
	invoices = "skill://acme/billing/invoices"
	document = "---\nname: refunds\ndescription: 处理退款\n---\n# 退款\n"
)

type fake struct {
	routed   []models.Task
	outcomes []models.Outcome
	files    map[string][]byte
	listed   []models.Skill
}

func newFake() *fake {
	return &fake{
		files: map[string][]byte{
			refunds + "/SKILL.md":             []byte(document),
			refunds + "/scripts/run.sh":       []byte("echo refund\n"),
			refunds + "/templates/mail.md":    []byte("模板"),
			refunds + "/templates/eu/mail.md": []byte("EU"),
			invoices + "/SKILL.md":            []byte("---\nname: invoices\ndescription: 开发票\n---\n"),
		},
		listed: []models.Skill{
			{URI: invoices, Name: "invoices", Description: "开发票", Version: "sha256:v1"},
			{URI: refunds, Name: "refunds", Description: "处理退款", Version: "sha256:v1"},
			{URI: "skill://platform/refunds", Name: "refunds", Description: "平台退款", Version: "sha256:v1"},
		},
	}
}

func (f *fake) Route(_ context.Context, task models.Task) (models.Trace, error) {
	f.routed = append(f.routed, task)
	id := "t-1"
	p := 0.9
	if strings.Contains(task.Request, refunds) || strings.Contains(task.Request, "只退款") {
		return models.Trace{ID: &id, Decision: domain.Route, Skills: []models.Candidate{{URI: refunds, Version: "sha256:v1", P: &p, Reason: domain.Explicit}}}, nil
	}
	return models.Trace{ID: &id, Decision: domain.Ambiguous, Skills: []models.Candidate{{URI: refunds, Version: "sha256:v1", Reason: domain.Recall, Evidence: "处理退款"}, {URI: invoices, Version: "sha256:v1", Reason: domain.Recall}}}, nil
}

func (f *fake) List(_ context.Context, q models.SkillQuery) (models.Skills, error) {
	start := slices.IndexFunc(f.listed, func(s models.Skill) bool { return s.URI > q.After })
	if start < 0 {
		return models.Skills{Skills: []models.Skill{}}, nil
	}
	end := min(start+int(q.Limit), len(f.listed))
	page := models.Skills{Skills: f.listed[start:end]}
	if end < len(f.listed) {
		page.Next = f.listed[end-1].URI
	}
	return page, nil
}

func (f *fake) Get(_ context.Context, in models.SkillPath) (models.Manifest, error) {
	uri := in.URI()
	var files []models.File
	for file, data := range f.files {
		if strings.HasPrefix(file, uri+"/") {
			files = append(files, models.File{URI: file, Digest: skill.Digest(data), Size: int64(len(data))})
		}
	}
	if len(files) == 0 {
		return models.Manifest{}, rest.Fail(http.StatusNotFound, uri+" 不存在")
	}
	slices.SortFunc(files, func(a, b models.File) int { return strings.Compare(a.URI, b.URI) })
	return models.Manifest{URI: uri, Version: "sha256:v1", Frontmatter: map[string]any{"name": skill.Name(uri)}, Files: files}, nil
}

func (f *fake) Read(_ context.Context, in models.FilePath) (domain.Content, error) {
	uri := in.URI()
	data, ok := f.files[uri]
	if !ok {
		return domain.Content{}, rest.Fail(http.StatusNotFound, uri+" 不存在")
	}
	return domain.Content{URI: uri, Version: "sha256:v1", Digest: skill.Digest(data), Type: domain.Media(uri), Data: data}, nil
}

func (f *fake) Feedback(_ context.Context, o models.Outcome) error {
	f.outcomes = append(f.outcomes, o)
	return nil
}

func connect(t *testing.T, backend Backend, options *mcp.ClientOptions) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	if _, err := NewMCP(backend).Connect(ctx, serverTransport, nil); err != nil {
		t.Fatal(err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "claude-code", Version: "1.0.0"}, options)
	if err := mcp.AddSendingCustomMethod[*models.GetSkillParams, *models.GetSkillResult](client, "skills/get"); err != nil {
		t.Fatal(err)
	}
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func call(t *testing.T, session *mcp.ClientSession, name string, args any, out any) *mcp.CallToolResult {
	t.Helper()
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if out != nil && !result.IsError {
		data, _ := json.Marshal(result.StructuredContent)
		if err := json.Unmarshal(data, out); err != nil {
			t.Fatal(err)
		}
	}
	return result
}

func text(result *mcp.CallToolResult) string {
	var b strings.Builder
	for _, c := range result.Content {
		if t, ok := c.(*mcp.TextContent); ok {
			b.WriteString(t.Text)
		}
	}
	return b.String()
}

func TestCapabilities(t *testing.T) {
	session := connect(t, newFake(), nil)
	init := session.InitializeResult()
	if init.Capabilities.Extensions[extension] == nil || init.Capabilities.Prompts == nil || init.Capabilities.Resources == nil || !strings.Contains(init.Instructions, "route") {
		t.Fatalf("initialize = %+v", init)
	}
	tools, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
	}
	if !slices.Equal(names, []string{"feedback", "load", "read", "route"}) {
		t.Fatalf("tools = %v", names)
	}
}

func TestRouteAsksWithQuestionsWithoutElicitation(t *testing.T) {
	backend := newFake()
	session := connect(t, backend, nil)
	var out models.RouteResult
	call(t, session, "route", map[string]any{"request": "客户要退款"}, &out)
	if out.Decision != domain.Ambiguous || len(out.Questions) != 1 || !strings.Contains(out.Questions[0], refunds) || out.Trace != "t-1" {
		t.Fatalf("route = %+v", out)
	}
	if backend.routed[0].Harness != "claude-code" {
		t.Fatalf("harness = %q", backend.routed[0].Harness)
	}
}

func TestRouteElicitsChoice(t *testing.T) {
	backend := newFake()
	session := connect(t, backend, &mcp.ClientOptions{ElicitationHandler: func(_ context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		return &mcp.ElicitResult{Action: "accept", Content: map[string]any{"skill": refunds}}, nil
	}})
	var out models.RouteResult
	call(t, session, "route", map[string]any{"request": "客户要退款"}, &out)
	if out.Decision != domain.Route || len(out.Skills) != 1 || out.Skills[0].URI != refunds {
		t.Fatalf("route after choice = %+v", out)
	}
	if last := backend.routed[len(backend.routed)-1]; !strings.HasSuffix(last.Request, "\n"+refunds) {
		t.Fatalf("retried request = %q", last.Request)
	}
	if len(backend.outcomes) != 1 || backend.outcomes[0] != (models.Outcome{Trace: "t-1", URI: refunds, Used: true, Source: "choice"}) {
		t.Fatalf("choice outcome = %+v", backend.outcomes)
	}
}

func TestRouteDeclinedChoice(t *testing.T) {
	session := connect(t, newFake(), &mcp.ClientOptions{ElicitationHandler: func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		return &mcp.ElicitResult{Action: "decline"}, nil
	}})
	var out models.RouteResult
	call(t, session, "route", map[string]any{"request": "客户要退款"}, &out)
	if out.Decision != domain.NoRoute {
		t.Fatalf("route after decline = %+v", out)
	}
}

func TestLoadAndRead(t *testing.T) {
	backend := newFake()
	session := connect(t, backend, nil)
	var loaded models.LoadResult
	result := call(t, session, "load", map[string]any{"uri": refunds, "trace": "t-1"}, &loaded)
	body := text(result)
	if !strings.HasPrefix(body, "[MCP skill | server=skillroute | "+refunds+"/SKILL.md | sha256:") || !strings.Contains(body, "# 退款") {
		t.Fatalf("load text = %q", body)
	}
	if loaded.URI != refunds || loaded.Version != "sha256:v1" || len(loaded.Files) != 4 || loaded.Path != "" {
		t.Fatalf("load = %+v", loaded)
	}
	if len(backend.outcomes) != 1 || backend.outcomes[0].Source != "load" || !backend.outcomes[0].Used {
		t.Fatalf("implicit feedback = %+v", backend.outcomes)
	}
	var read models.ReadResult
	result = call(t, session, "read", map[string]any{"uri": refunds + "/scripts/run.sh", "skill": refunds, "version": "sha256:v1"}, &read)
	if read.Size != int64(len("echo refund\n")) || !strings.Contains(text(result), "echo refund") {
		t.Fatalf("read = %+v %q", read, text(result))
	}
	result = call(t, session, "read", map[string]any{"uri": invoices + "/SKILL.md", "skill": refunds}, nil)
	if !result.IsError {
		t.Fatal("reading outside the skill should fail")
	}
}

func TestFeedback(t *testing.T) {
	backend := newFake()
	session := connect(t, backend, nil)
	call(t, session, "feedback", map[string]any{"trace": "t-1", "uri": refunds, "used": true, "helpful": false}, nil)
	if len(backend.outcomes) != 1 || backend.outcomes[0].Source != "feedback" || backend.outcomes[0].Helpful == nil || *backend.outcomes[0].Helpful {
		t.Fatalf("outcomes = %+v", backend.outcomes)
	}
}

func TestSkillsExtension(t *testing.T) {
	session := connect(t, newFake(), nil)
	ctx := context.Background()
	got, err := mcp.CallCustomMethod[*models.GetSkillParams, *models.GetSkillResult](ctx, session, "skills/get", &models.GetSkillParams{URI: refunds + "/SKILL.md"})
	if err != nil || got.Skill.URI != refunds+"/SKILL.md" || got.Skill.Frontmatter["name"] != "refunds" || len(got.Skill.Resources) != 4 || got.ResultType != "complete" {
		t.Fatalf("skills/get = %+v, %v", got, err)
	}
	_, err = mcp.CallCustomMethod[*models.GetSkillParams, *models.GetSkillResult](ctx, session, "skills/get", &models.GetSkillParams{URI: "skill://acme/missing/SKILL.md"})
	var wire *jsonrpc.Error
	if !errors.As(err, &wire) || wire.Code != jsonrpc.CodeInvalidParams {
		t.Fatalf("missing skill error = %v", err)
	}
	read, err := session.ReadResource(ctx, &mcp.ReadResourceParams{URI: refunds + "/SKILL.md"})
	if err != nil || read.Contents[0].Text != document || read.Contents[0].MIMEType != "text/markdown" || read.TTLMs != domain.Period*1000 || read.CacheScope != "private" {
		t.Fatalf("resources/read = %+v, %v", read, err)
	}
}

func TestSkillsList(t *testing.T) {
	ctx := context.Background()
	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	if _, err := NewMCP(newFake()).Connect(ctx, serverTransport, nil); err != nil {
		t.Fatal(err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	if err := mcp.AddSendingCustomMethod[*models.ListSkillsParams, *models.ListSkillsResult](client, "skills/list"); err != nil {
		t.Fatal(err)
	}
	if err := mcp.AddSendingCustomMethod[*models.ReadDirectoryParams, *models.ReadDirectoryResult](client, "resources/directory/read"); err != nil {
		t.Fatal(err)
	}
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()
	listed, err := mcp.CallCustomMethod[*models.ListSkillsParams, *models.ListSkillsResult](ctx, session, "skills/list", &models.ListSkillsParams{})
	if err != nil || len(listed.Skills) != 2 || listed.Skills[0].URI != invoices+"/SKILL.md" || listed.CacheScope != "private" {
		t.Fatalf("skills/list = %+v, %v", listed, err)
	}
	dir, err := mcp.CallCustomMethod[*models.ReadDirectoryParams, *models.ReadDirectoryResult](ctx, session, "resources/directory/read", &models.ReadDirectoryParams{URI: refunds + "/templates"})
	if err != nil || len(dir.Resources) != 2 || dir.Resources[0].Name != "eu" || dir.Resources[0].MIMEType != "inode/directory" || dir.Resources[1].MIMEType != "text/markdown" {
		t.Fatalf("directory = %+v, %v", dir, err)
	}
	_, err = mcp.CallCustomMethod[*models.ReadDirectoryParams, *models.ReadDirectoryResult](ctx, session, "resources/directory/read", &models.ReadDirectoryParams{URI: refunds + "/SKILL.md"})
	var wire *jsonrpc.Error
	if !errors.As(err, &wire) || wire.Code != jsonrpc.CodeInvalidParams {
		t.Fatalf("file as directory error = %v", err)
	}
}

func TestPrompts(t *testing.T) {
	session := connect(t, newFake(), nil)
	ctx := context.Background()
	prompts, err := session.ListPrompts(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range prompts.Prompts {
		names = append(names, p.Name)
	}
	if !slices.Equal(names, []string{"invoices", "acme/billing/refunds", "platform/refunds"}) {
		t.Fatalf("prompts = %v", names)
	}
	got, err := session.GetPrompt(ctx, &mcp.GetPromptParams{Name: "acme/billing/refunds"})
	if err != nil || len(got.Messages) != 1 || !strings.Contains(got.Messages[0].Content.(*mcp.TextContent).Text, "# 退款") {
		t.Fatalf("prompts/get = %+v, %v", got, err)
	}
	if _, err := session.GetPrompt(ctx, &mcp.GetPromptParams{Name: "refunds"}); err == nil {
		t.Fatal("an ambiguous bare name should not resolve")
	}
}

func TestHook(t *testing.T) {
	var out bytes.Buffer
	if err := Hook(context.Background(), newFake(), Prompt{Prompt: "只退款"}, &out); err != nil {
		t.Fatal(err)
	}
	var event struct {
		Output struct {
			Name    string `json:"hookEventName"`
			Context string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(out.Bytes(), &event); err != nil || event.Output.Name != "UserPromptSubmit" || !strings.Contains(event.Output.Context, refunds) || !strings.Contains(event.Output.Context, "trace=t-1") {
		t.Fatalf("hook output = %s, %v", out.String(), err)
	}
	out.Reset()
	if err := Hook(context.Background(), newFake(), Prompt{Prompt: "   "}, &out); err != nil || out.Len() != 0 {
		t.Fatalf("blank prompt should produce nothing, got %q %v", out.String(), err)
	}
}
