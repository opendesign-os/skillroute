package tests

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/openai/openai-go/v3/option"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendesign-os/skillroute/apps/ingest/src/core"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/external"
	"github.com/opendesign-os/skillroute/apps/ingest/src/repositories"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"

	domain "github.com/opendesign-os/skillroute/apps/ingest/src/domain/services"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/storage"
	"github.com/opendesign-os/skillroute/apps/ingest/src/integrations"
)

const refundsURI = "skill://acme/billing/refunds"

var callers = map[string]entities.Caller{
	"alice": {User: "alice"},
	"carol": {User: "carol", Orgs: []string{"acme"}, Admins: []string{"acme"}},
	"bob":   {User: "bob", Orgs: []string{"acme"}, Teams: []string{"acme/billing"}},
	"dave":  {User: "dave", Orgs: []string{"acme"}},
	"rita":  {User: "rita", Reviewer: true},
	"eve":   {User: "eve"},
	"pat":   {User: "pat", Orgs: []string{"acme"}, Admins: []string{"acme"}, Reviewer: true},
	"root":  {User: "root", Admins: []string{value_objects.Everything}},
}

type tokens struct{}

func (tokens) Verify(_ context.Context, token string) (entities.Caller, error) {
	if caller, ok := callers[token]; ok {
		return caller, nil
	}
	return entities.Caller{}, errors.New("令牌无效")
}

type fakeEncoder struct {
	mu         sync.Mutex
	skills     map[string]external.Skill
	patches    int
	duplicates []external.Duplicate
	status     int
	server     *httptest.Server
}

func newEncoder(t *testing.T) *fakeEncoder {
	f := &fakeEncoder{skills: map[string]external.Skill{}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /duplicates", func(w http.ResponseWriter, r *http.Request) {
		f.respond(w, func() any {
			return external.Duplicates{Model: "fake", Duplicates: append([]external.Duplicate{}, f.duplicates...)}
		})
	})
	mux.HandleFunc("PUT /skills/{skill}", func(w http.ResponseWriter, r *http.Request) {
		var s external.Skill
		_ = json.NewDecoder(r.Body).Decode(&s)
		f.respond(w, func() any { f.skills[value_objects.URI(r.PathValue("skill"))] = s; return map[string]string{} })
	})
	mux.HandleFunc("PATCH /skills/{skill}", func(w http.ResponseWriter, r *http.Request) {
		var body external.Visibility
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.respond(w, func() any {
			uri := value_objects.URI(r.PathValue("skill"))
			s, ok := f.skills[uri]
			if !ok {
				return nil
			}
			f.patches++
			s.Visibility = body.Visibility
			f.skills[uri] = s
			return map[string]string{}
		})
	})
	mux.HandleFunc("DELETE /skills/{skill}", func(w http.ResponseWriter, r *http.Request) {
		f.respond(w, func() any { delete(f.skills, value_objects.URI(r.PathValue("skill"))); return map[string]string{} })
	})
	f.server = httptest.NewServer(mux)
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeEncoder) respond(w http.ResponseWriter, handle func() any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.status != 0 {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(f.status)
		_ = json.NewEncoder(w).Encode(map[string]any{"title": http.StatusText(f.status), "status": f.status, "detail": "down"})
		return
	}
	body := handle()
	if body == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	_ = json.NewEncoder(w).Encode(body)
}

func (f *fakeEncoder) get(uri string) (external.Skill, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s, ok := f.skills[uri]
	return s, ok
}

func (f *fakeEncoder) uris() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Sorted(maps.Keys(f.skills))
}

func (f *fakeEncoder) fail(status int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.status = status
}

type fakeModel struct {
	mu      sync.Mutex
	reply   map[string]any
	prompts []string
	during  func()
	server  *httptest.Server
}

func newModel(t *testing.T) *fakeModel {
	f := &fakeModel{reply: map[string]any{
		"domain": "finance", "tags": []string{"Refund", "billing"}, "requires": []string{"invoices"},
		"questions": []string{"怎么给客户退款", "how do I refund an invoice"},
	}}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Messages []struct{ Content string } `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&request)
		f.mu.Lock()
		f.prompts = append(f.prompts, request.Messages[0].Content)
		during := f.during
		f.during = nil
		content, _ := json.Marshal(f.reply)
		f.mu.Unlock()
		if during != nil {
			during()
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "chat", "object": "chat.completion", "created": 0, "model": "fake-chat",
			"choices": []any{map[string]any{"index": 0, "finish_reason": "stop", "message": map[string]any{"role": "assistant", "content": string(content)}}},
		})
	}))
	t.Cleanup(f.server.Close)
	return f
}

type env struct {
	t       *testing.T
	ctx     context.Context
	pool    *pgxpool.Pool
	store   *repositories.Store
	app     *core.App
	server  *httptest.Server
	encoder *fakeEncoder
	model   *fakeModel
	content *storage.Storage
	repos   string
}

type setting func(*core.Dependencies)

func withoutModel(d *core.Dependencies) {
	d.Chat = nil
}

func setup(t *testing.T, personal bool, settings ...setting) *env {
	t.Parallel()
	e := &env{t: t, ctx: context.Background(), pool: fresh(t), encoder: newEncoder(t), model: newModel(t), repos: t.TempDir()}
	e.store = repositories.New(e.pool, nil)
	content, err := storage.Open(e.ctx, "mem://")
	require.NoError(t, err)
	t.Cleanup(func() { _ = content.Close() })
	e.content = content
	domains := []string{"documents", "finance", "development"}
	d := core.Dependencies{
		Pool: e.pool, Storage: content, Encoder: external.NewEncoder(e.encoder.server.URL),
		Chat:    external.NewChat("fake-chat", domains, option.WithBaseURL(e.model.server.URL+"/"), option.WithAPIKey("test"), option.WithMaxRetries(0)),
		Fetcher: integrations.NewFetcher(integrations.Git{Protocols: []string{"file"}, Repos: map[string][]string{"acme": {e.repo("")}}}),
		Domains: domains, Webhook: "s3cret", Grace: 7 * 24 * time.Hour,
		Poll: 20 * time.Millisecond, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	if personal {
		d.Local = &entities.Caller{User: "alice", Admins: []string{value_objects.Everything}, Reviewer: true}
	} else {
		d.Verifier = tokens{}
	}
	for _, apply := range settings {
		apply(&d)
	}
	e.app, err = core.New(d)
	require.NoError(t, err)
	require.NoError(t, e.app.Queue.Start(e.ctx))
	t.Cleanup(func() { _ = e.app.Queue.Stop(context.Background()) })
	e.server = httptest.NewServer(e.app.Handler)
	t.Cleanup(e.server.Close)
	return e
}

func (e *env) call(token, method, path string, body, out any) int {
	e.t.Helper()
	var reader io.Reader
	contentType := ""
	switch b := body.(type) {
	case nil:
	case []byte:
		reader, contentType = bytes.NewReader(b), "application/zip"
	default:
		data, err := json.Marshal(b)
		require.NoError(e.t, err)
		reader, contentType = bytes.NewReader(data), "application/json"
	}
	request, err := http.NewRequestWithContext(e.ctx, method, e.server.URL+path, reader)
	require.NoError(e.t, err)
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := http.DefaultClient.Do(request)
	require.NoError(e.t, err)
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	require.NoError(e.t, err)
	if out != nil {
		reflect.ValueOf(out).Elem().SetZero()
	}
	if out != nil && len(data) > 0 && response.StatusCode < http.StatusMultipleChoices {
		require.NoError(e.t, json.Unmarshal(data, out), string(data))
	}
	return response.StatusCode
}

func at(uri string, parts ...string) string {
	path := "/skills/" + url.PathEscape(value_objects.Path(uri))
	for _, part := range parts {
		path += "/" + url.PathEscape(part)
	}
	return path
}

func archive(t *testing.T, files map[string]string) []byte {
	var entries []value_objects.Entry
	for _, name := range slices.Sorted(maps.Keys(files)) {
		entries = append(entries, value_objects.Entry{Path: name, Data: []byte(files[name])})
	}
	data, err := domain.Zip(entries)
	require.NoError(t, err)
	return data
}

func (e *env) uploadTo(token, namespace, channel string, files map[string]string) []schemas.Outcome {
	e.t.Helper()
	var out schemas.Outcomes
	status := e.call(token, http.MethodPost, "/uploads?namespace="+url.QueryEscape(namespace)+"&channel="+channel, archive(e.t, files), &out)
	require.Equal(e.t, http.StatusOK, status)
	return out.Outcomes
}

func (e *env) upload(token, namespace string, files map[string]string) schemas.Outcome {
	e.t.Helper()
	results := e.uploadTo(token, namespace, "stable", files)
	require.Len(e.t, results, 1)
	return results[0]
}

func (e *env) wait() {
	e.t.Helper()
	require.Eventually(e.t, func() bool {
		var busy int
		err := e.pool.QueryRow(e.ctx, `SELECT count(*) FROM river_job WHERE state IN ('available', 'running', 'pending')`).Scan(&busy)
		return err == nil && busy == 0
	}, 30*time.Second, 10*time.Millisecond)
}

func (e *env) drain() {
	e.t.Helper()
	e.wait()
	jobs, err := e.app.Queue.JobList(e.ctx, river.NewJobListParams().States(rivertype.JobStateRetryable, rivertype.JobStateDiscarded, rivertype.JobStateCancelled).First(100))
	require.NoError(e.t, err)
	for _, job := range jobs.Jobs {
		e.t.Errorf("后台任务 %s 失败：%+v", job.Kind, job.Errors)
	}
	if len(jobs.Jobs) > 0 {
		e.t.FailNow()
	}
}

func (e *env) retry() {
	e.t.Helper()
	jobs, err := e.app.Queue.JobList(e.ctx, river.NewJobListParams().States(rivertype.JobStateRetryable).First(1000))
	require.NoError(e.t, err)
	for _, job := range jobs.Jobs {
		_, err := e.app.Queue.JobRetry(e.ctx, job.ID)
		require.NoError(e.t, err)
	}
	e.drain()
}

func (e *env) state(uri, id string) string {
	e.t.Helper()
	v, err := e.store.Version(e.ctx, uri, id)
	require.NoError(e.t, err)
	return v.State
}

func (e *env) channel(uri, name string) string {
	e.t.Helper()
	id, err := e.store.Channel(e.ctx, uri, name)
	require.NoError(e.t, err)
	return id
}

func (e *env) decide(token, uri, version, decision string) int {
	e.t.Helper()
	return e.call(token, http.MethodPost, at(uri, "versions", version, "reviews"), map[string]string{"decision": decision}, nil)
}

func (e *env) visibility(token, uri, visibility string, out any) int {
	e.t.Helper()
	return e.call(token, http.MethodPut, at(uri, "visibility"), map[string]string{"visibility": visibility}, out)
}

func (e *env) policy(token, prefix, review string) {
	e.t.Helper()
	require.Equal(e.t, http.StatusOK, e.call(token, http.MethodPut, "/namespaces/"+url.PathEscape(prefix)+"/policy", map[string]string{"review": review}, nil))
}

func (e *env) skill(uri string) {
	e.t.Helper()
	require.NoError(e.t, e.store.InsertSkill(e.ctx, uri))
}

func skillMD(name, body string) string {
	return "---\nname: " + name + "\ndescription: Issue refunds for customer invoices when a customer asks for their money back.\n---\n" + body
}

func refunds(body string) map[string]string {
	return map[string]string{
		"refunds/SKILL.md":          skillMD("refunds", body),
		"refunds/scripts/refund.py": "print('refund')\n",
		"refunds/scripts.yaml":      "scripts:\n  refund:\n    path: scripts/refund.py\n    placement: [local, remote]\n    os: [linux, macos]\n    commands: [python3]\n",
	}
}

func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	command := exec.Command("git", args...)
	command.Dir = dir
	command.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	out, err := command.CombinedOutput()
	require.NoError(t, err, "git %v: %s", args, out)
	return strings.TrimSpace(string(out))
}

func repository(t *testing.T, dir string, files map[string]string) string {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("没有 git")
	}
	require.NoError(t, os.MkdirAll(dir, 0o755))
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		run(t, dir, "init", "-q", "-b", "main")
		run(t, dir, "config", "uploadpack.allowFilter", "true")
		run(t, dir, "config", "uploadpack.allowAnySHA1InWant", "true")
	}
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if entry.Name() != ".git" {
			require.NoError(t, os.RemoveAll(filepath.Join(dir, entry.Name())))
		}
	}
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	}
	run(t, dir, "add", "-A")
	run(t, dir, "commit", "-q", "--allow-empty", "-m", "update")
	return run(t, dir, "rev-parse", "HEAD")
}

func address(dir string) string {
	return "file:///" + strings.TrimPrefix(filepath.ToSlash(dir), "/")
}

func (e *env) repo(name string) string {
	return address(filepath.Join(e.repos, name))
}

func (e *env) send(method, path, contentType string, body []byte, adjust func(*http.Request)) int {
	e.t.Helper()
	request, err := http.NewRequestWithContext(e.ctx, method, e.server.URL+path, bytes.NewReader(body))
	require.NoError(e.t, err)
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	if adjust != nil {
		adjust(request)
	}
	response, err := http.DefaultClient.Do(request)
	require.NoError(e.t, err)
	_ = response.Body.Close()
	return response.StatusCode
}

func (e *env) grant(token, prefix, principal, role string) int {
	e.t.Helper()
	return e.call(token, http.MethodPut, "/namespaces/"+url.PathEscape(prefix)+"/grants/"+url.PathEscape(principal), map[string]string{"role": role}, nil)
}

func (e *env) detail(token, uri, version string) schemas.VersionDetail {
	e.t.Helper()
	var detail schemas.VersionDetail
	require.Equal(e.t, http.StatusOK, e.call(token, http.MethodGet, at(uri, "versions", version), nil, &detail))
	return detail
}

func (e *env) actions(uri string) []string {
	e.t.Helper()
	events, err := e.store.Events(e.ctx, uri, 0, 1000)
	require.NoError(e.t, err)
	var out []string
	for _, event := range events {
		out = append(out, event.Action)
	}
	return out
}

func (e *env) bind(token string, binding map[string]string) schemas.Source {
	e.t.Helper()
	var source schemas.Source
	require.Equal(e.t, http.StatusCreated, e.call(token, http.MethodPost, "/sources", binding, &source))
	return source
}

func (e *env) sync(token string, id int64) []schemas.Outcome {
	e.t.Helper()
	var out schemas.Outcomes
	require.Equal(e.t, http.StatusOK, e.call(token, http.MethodPost, "/sources/"+strconv.FormatInt(id, 10)+"/sync", nil, &out))
	return out.Outcomes
}

func sign(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func (e *env) push(body string) (int, []int64) {
	e.t.Helper()
	request, err := http.NewRequestWithContext(e.ctx, http.MethodPost, e.server.URL+"/webhooks/git", strings.NewReader(body))
	require.NoError(e.t, err)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Hub-Signature-256", sign("s3cret", []byte(body)))
	response, err := http.DefaultClient.Do(request)
	require.NoError(e.t, err)
	defer response.Body.Close()
	var pushed schemas.Push
	_ = json.NewDecoder(response.Body).Decode(&pushed)
	return response.StatusCode, pushed.Sources
}

func (e *env) problem(token, method, path string, body any) (int, huma.ErrorModel) {
	e.t.Helper()
	data, err := json.Marshal(body)
	require.NoError(e.t, err)
	request, err := http.NewRequestWithContext(e.ctx, method, e.server.URL+path, bytes.NewReader(data))
	require.NoError(e.t, err)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := http.DefaultClient.Do(request)
	require.NoError(e.t, err)
	defer response.Body.Close()
	assert.Equal(e.t, "application/problem+json", response.Header.Get("Content-Type"))
	var problem huma.ErrorModel
	require.NoError(e.t, json.NewDecoder(response.Body).Decode(&problem))
	return response.StatusCode, problem
}

func (f *fakeEncoder) patched() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.patches
}
