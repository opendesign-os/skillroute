package services

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/opendesign-os/skillroute/apps/router/internal/models"
	"github.com/opendesign-os/skillroute/apps/router/internal/repositories"
	"github.com/opendesign-os/skillroute/libs/go/access"
	"github.com/opendesign-os/skillroute/libs/go/content"
	"github.com/opendesign-os/skillroute/libs/go/postgres"
	"github.com/opendesign-os/skillroute/libs/go/rest"
	"github.com/opendesign-os/skillroute/libs/go/skill"
)

const document = "---\nname: refunds\ndescription: 给客户的订单退款\n---\n\n# 订单退款\n\n核对订单后提交退款。\n"

func begin(t *testing.T) (context.Context, pgx.Tx) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("没有设置 TEST_DATABASE_URL")
	}
	ctx := context.Background()
	ingest, err := postgres.Open(ctx, url, os.DirFS(filepath.Join("..", "..", "..", "ingest", "migrations")), "goose_db_version")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ingest.Close)
	pool, err := repositories.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx) })
	return ctx, tx
}

func fixtures(t *testing.T, ctx context.Context, tx pgx.Tx) (*content.Storage, string) {
	t.Helper()
	storage, err := content.Open(ctx, "file:///"+filepath.ToSlash(t.TempDir())+"?metadata=skip")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = storage.Close() })
	data := []byte(document)
	file := skill.File{Path: skill.Filename, Digest: skill.Digest(data), Size: int64(len(data))}
	version := skill.Digest(skill.Canonical([]skill.File{file}))
	if err := storage.Put(ctx, content.Blob("acme", file.Digest), data); err != nil {
		t.Fatal(err)
	}
	statements := []string{
		`INSERT INTO skills (uri, visibility, listed) VALUES ('skill://acme/billing/refunds', 'internal', true)`,
		`INSERT INTO versions (skill_uri, id, state, source, created_by) VALUES ('skill://acme/billing/refunds', $1, 'published', '{}', 'test')`,
		`INSERT INTO files (skill_uri, version_id, path, digest, size) VALUES ('skill://acme/billing/refunds', $1, 'SKILL.md', $2, $3)`,
		`INSERT INTO channels (skill_uri, name, version_id) VALUES ('skill://acme/billing/refunds', 'stable', $1)`,
		`INSERT INTO entries (skill_uri, version_id, description, headings, triggers, summary, body, domain, tags, requires, questions, os, commands)
		 VALUES ('skill://acme/billing/refunds', $1, '给客户的订单退款', '订单退款', '', '核对订单后提交退款。', '核对订单后提交退款。', 'business', '{}', '{}', '{}', '{}', '{}')`,
	}
	args := [][]any{nil, {version}, {version, file.Digest, file.Size}, {version}, {version}}
	for i, statement := range statements {
		if _, err := tx.Exec(ctx, statement, args[i]...); err != nil {
			t.Fatal(err)
		}
	}
	return storage, version
}

func status(err error) int {
	var failure *rest.ErrorModel
	if errors.As(err, &failure) {
		return failure.Status
	}
	return 0
}

func TestCatalog(t *testing.T) {
	ctx, tx := begin(t)
	storage, version := fixtures(t, ctx, tx)
	catalog := &Catalog{store: repositories.New(tx), storage: storage}
	member := access.Caller{User: "alice", Orgs: []string{"acme"}}
	outsider := access.Caller{User: "eve"}

	page, err := catalog.List(ctx, member, models.SkillQuery{Limit: 50})
	if err != nil || len(page.Skills) != 1 || page.Skills[0].Version != version {
		t.Fatalf("member List = %+v, %v", page, err)
	}
	if page, _ := catalog.List(ctx, outsider, models.SkillQuery{Limit: 50}); len(page.Skills) != 0 {
		t.Fatalf("outsider List = %+v", page)
	}

	manifest, err := catalog.Get(ctx, member, models.SkillPath{Skill: "acme/billing/refunds"})
	if err != nil || manifest.Frontmatter["name"] != "refunds" || len(manifest.Files) != 1 {
		t.Fatalf("Get = %+v, %v", manifest, err)
	}
	if _, err := catalog.Get(ctx, outsider, models.SkillPath{Skill: "acme/billing/refunds"}); status(err) != http.StatusNotFound {
		t.Fatalf("outsider Get should be 404, got %v", err)
	}

	content, err := catalog.Read(ctx, member, models.FilePath{File: "acme/billing/refunds/SKILL.md", Version: version})
	if err != nil || !bytes.Equal(content.Data, []byte(document)) || content.Public || content.Version != version || content.Type != "text/markdown" {
		t.Fatalf("Read = %+v, %v", content, err)
	}
	if _, err := catalog.Read(ctx, member, models.FilePath{File: "acme/billing/refunds/missing.md"}); status(err) != http.StatusNotFound {
		t.Fatalf("missing file should be 404, got %v", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE versions SET state = 'review' WHERE id = $1`, version); err != nil {
		t.Fatal(err)
	}
	reviewer := access.Caller{User: "rita", Reviewer: true}
	file := models.FilePath{File: "acme/billing/refunds/SKILL.md", Version: version}
	if _, err := catalog.Read(ctx, member, file); status(err) != http.StatusNotFound {
		t.Fatalf("member should not read a version under review, got %v", err)
	}
	if _, err := catalog.Read(ctx, reviewer, file); status(err) != http.StatusNotFound {
		t.Fatalf("reviewer should not read an internal skill, got %v", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE skills SET requested = 'public' WHERE uri = 'skill://acme/billing/refunds'`); err != nil {
		t.Fatal(err)
	}
	if _, err := catalog.Read(ctx, reviewer, file); err != nil {
		t.Fatalf("reviewer should inspect a skill requesting public, got %v", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE versions SET state = 'revoked' WHERE id = $1`, version); err != nil {
		t.Fatal(err)
	}
	if _, err := catalog.Read(ctx, member, models.FilePath{File: "acme/billing/refunds/SKILL.md", Version: version}); status(err) != http.StatusNotFound {
		t.Fatalf("revoked version should be 404, got %v", err)
	}
}

func TestRouter(t *testing.T) {
	ctx, tx := begin(t)
	fixtures(t, ctx, tx)
	index, err := repositories.OpenIndex()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = index.Close() })
	router, err := newRouter(Options{Store: repositories.New(tx), Index: index, Policy: Defaults(), Log: slog.New(slog.DiscardHandler)})
	if err == nil {
		err = router.Build(ctx)
	}
	if err != nil {
		t.Fatal(err)
	}
	member := access.Caller{User: "alice", Orgs: []string{"acme"}}
	trace, err := router.Route(ctx, member, models.Task{Request: "客户要求订单退款"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if trace.ID != nil || len(trace.Candidates) == 0 || trace.Candidates[0].URI != "skill://acme/billing/refunds" || *trace.Fallback != "rank" {
		t.Fatalf("Route = %+v", trace)
	}
	if trace, _ := router.Route(ctx, access.Caller{User: "eve"}, models.Task{Request: "客户要求订单退款"}, true); len(trace.Candidates) != 0 {
		t.Fatalf("outsider sees %+v", trace.Candidates)
	}
	explicit, err := router.Route(ctx, member, models.Task{Request: "用 /refunds 处理"}, true)
	if err != nil || explicit.Decision != "route" || explicit.Skills[0].Reason != "explicit" {
		t.Fatalf("explicit Route = %+v, %v", explicit, err)
	}
	redacting, err := newRouter(Options{Store: repositories.New(tx), Index: index, Policy: Defaults(), Redact: []string{"acme"}, Log: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := redacting.Route(ctx, member, models.Task{Request: "客户要求订单退款"}, false); err != nil {
		t.Fatal(err)
	}
	if kept := <-redacting.traces; strings.Contains(kept.trace.Request, "客户要求订单退款") || !strings.Contains(kept.trace.Request, "退款") || !strings.Contains(string(kept.trace.Context), `"request":"sha256:`) {
		t.Fatalf("redacted trace = %q %s", kept.trace.Request, kept.trace.Context)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO events (actor, action, skill_uri) VALUES ('test', 'status', 'skill://acme/billing/refunds')`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE skills SET status = 'deprecated' WHERE uri = 'skill://acme/billing/refunds'`); err != nil {
		t.Fatal(err)
	}
	if err := router.Sync(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok := index.Document("skill://acme/billing/refunds"); ok {
		t.Fatal("Sync should drop deprecated skills")
	}
}
