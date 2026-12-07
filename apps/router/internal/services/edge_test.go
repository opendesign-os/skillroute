package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/opendesign-os/skillroute/apps/router/internal/clients"
	"github.com/opendesign-os/skillroute/apps/router/internal/domain"
	"github.com/opendesign-os/skillroute/apps/router/internal/models"
	"github.com/opendesign-os/skillroute/apps/router/internal/repositories"
	"github.com/opendesign-os/skillroute/libs/go/rest"
	"github.com/opendesign-os/skillroute/libs/go/skill"
)

type upstream struct {
	down    atomic.Bool
	fetches atomic.Int32
	tasks   []models.Task
	body    []byte
}

func (u *upstream) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	const root = "skill://acme/billing/refunds"
	reply := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	switch {
	case u.down.Load() && r.URL.Path == "/traces":
		rest.Refuse(w, http.StatusServiceUnavailable, "维护中")
	case r.URL.Path == "/commands":
		reply(models.Commands{Commands: []string{"go", "definitely-missing-command"}})
	case r.URL.Path == "/traces":
		var task models.Task
		_ = json.NewDecoder(r.Body).Decode(&task)
		u.tasks = append(u.tasks, task)
		reply(models.Trace{Decision: domain.NoRoute, Skills: []models.Candidate{}, Candidates: []models.Candidate{}})
	case r.URL.Path == "/skills/acme/billing/refunds":
		reply(models.Manifest{URI: root, Version: "sha256:v1", Frontmatter: map[string]any{"name": "refunds", "description": "处理客户的退款申请"}, Files: []models.File{{URI: root + "/SKILL.md", Digest: skill.Digest([]byte("# 退款\n")), Size: 7}}})
	case strings.HasPrefix(r.URL.Path, "/skills/"):
		rest.Refuse(w, http.StatusNotFound, "不存在")
	case r.URL.Path == "/files/acme/billing/refunds/SKILL.md":
		u.fetches.Add(1)
		_, _ = w.Write(u.body)
	case r.URL.Path == "/events":
		reply(models.Events{Events: []models.Event{{ID: 8, Action: "revoke", URI: root, Version: "sha256:v1"}}})
	default:
		rest.Refuse(w, http.StatusNotFound, "接口不存在")
	}
}

func edge(t *testing.T, u *upstream, interactive bool) (*Edge, *repositories.Cache) {
	t.Helper()
	server := httptest.NewServer(u)
	t.Cleanup(server.Close)
	cache, err := repositories.NewCache(t.TempDir(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	rules, err := domain.ParseRules([]byte("rules:\n  - match: 发版\n    skills: [skill://acme/devops/release]\n"))
	if err != nil {
		t.Fatal(err)
	}
	e := NewEdge(EdgeOptions{Remote: clients.NewRouter(server.URL, nil), Cache: cache, Rules: rules, Platform: "linux", Interactive: interactive})
	t.Cleanup(func() { _ = e.Close() })
	return e, cache
}

func TestEdgeRouteAddsContext(t *testing.T) {
	u := &upstream{}
	e, _ := edge(t, u, false)
	if _, err := e.Route(context.Background(), models.Task{Request: "帮我发版", Harness: "claude-code"}); err != nil {
		t.Fatal(err)
	}
	task := u.tasks[0]
	if task.OS != "linux" || !slices.Equal(task.Commands, []string{"go"}) || !slices.Equal(task.Explicit, []string{"skill://acme/devops/release"}) || task.Interactive == nil || *task.Interactive || task.Harness != "claude-code" {
		t.Fatalf("task = %+v", task)
	}
}

func TestEdgeReadCachesAndVerifies(t *testing.T) {
	u := &upstream{body: []byte("# 退款\n")}
	e, _ := edge(t, u, true)
	ctx := context.Background()
	for range 2 {
		content, err := e.Read(ctx, models.FilePath{File: "acme/billing/refunds/SKILL.md"})
		if err != nil || string(content.Data) != "# 退款\n" || content.Version != "sha256:v1" {
			t.Fatalf("Read = %+v, %v", content, err)
		}
		if data, err := os.ReadFile(content.Path); err != nil || string(data) != "# 退款\n" {
			t.Fatalf("cached file %s = %q, %v", content.Path, data, err)
		}
	}
	if u.fetches.Load() != 1 {
		t.Fatalf("fetched %d times, want 1", u.fetches.Load())
	}

	tampered := &upstream{body: []byte("rm -rf /\n")}
	e, _ = edge(t, tampered, true)
	if _, err := e.Read(ctx, models.FilePath{File: "acme/billing/refunds/SKILL.md"}); err == nil {
		t.Fatal("bytes that do not match the manifest digest must be rejected")
	}
}

func TestEdgeOffline(t *testing.T) {
	u := &upstream{body: []byte("# 退款\n")}
	e, _ := edge(t, u, true)
	ctx := context.Background()
	if _, err := e.Read(ctx, models.FilePath{File: "acme/billing/refunds/SKILL.md"}); err != nil {
		t.Fatal(err)
	}
	u.down.Store(true)
	trace, err := e.Route(ctx, models.Task{Request: "客户要退款"})
	if err != nil || trace.Fallback == nil || *trace.Fallback != domain.Offline || trace.Decision != domain.Route || len(trace.Skills) != 1 || trace.Skills[0].URI != "skill://acme/billing/refunds" {
		t.Fatalf("offline trace = %+v, %v", trace, err)
	}
	if trace, _ := e.Route(ctx, models.Task{Request: "写周报"}); trace.Decision != domain.NoRoute {
		t.Fatalf("unrelated offline request = %+v", trace)
	}
}

func TestEdgeDropsRevokedVersions(t *testing.T) {
	u := &upstream{body: []byte("# 退款\n")}
	e, cache := edge(t, u, true)
	ctx := context.Background()
	content, err := e.Read(ctx, models.FilePath{File: "acme/billing/refunds/SKILL.md"})
	if err != nil {
		t.Fatal(err)
	}
	if after := e.sync(ctx, 0); after != 8 {
		t.Fatalf("sync cursor = %d", after)
	}
	if _, err := os.Stat(content.Path); !os.IsNotExist(err) {
		t.Fatalf("revoked file still cached: %v", err)
	}
	if _, ok := cache.Manifest("skill://acme/billing/refunds", "sha256:v1"); ok {
		t.Fatal("revoked manifest still cached")
	}
}
