package services

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/models"
	"github.com/opendesign-os/skillroute/apps/ingest/internal/repositories"
	"github.com/opendesign-os/skillroute/libs/go/access"
)

func begin(t *testing.T, statements ...string) (context.Context, *Services) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("没有设置 TEST_DATABASE_URL")
	}
	ctx := context.Background()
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
	seed(t, ctx, tx, statements)
	return ctx, New(Options{Store: repositories.New(tx, nil)})
}

func seed(t *testing.T, ctx context.Context, tx pgx.Tx, extra []string) {
	t.Helper()
	statements := []string{
		`INSERT INTO skills (uri, visibility) VALUES ('skill://acme/billing/refunds', 'internal'), ('skill://alice/notes', 'private'), ('skill://bob/secret', 'private')`,
		`INSERT INTO grants (prefix, principal, role) VALUES ('acme/billing', 'user:carol', 'write')`,
		`INSERT INTO policies (prefix, review) VALUES ('acme', 'auto')`,
		`INSERT INTO events (actor, action, skill_uri) VALUES ('alice', 'channel', 'skill://acme/billing/refunds'), ('alice', 'override', 'skill://alice/notes'), ('bob', 'channel', 'skill://bob/secret')`,
		`INSERT INTO events (actor, action, detail) VALUES ('root', 'grant', '{"prefix": "acme/billing", "principal": "user:carol", "role": "write"}'), ('bob', 'bind', '{"namespace": "bob", "kind": "git"}')`,
	}
	for _, statement := range append(statements, extra...) {
		if _, err := tx.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
}

func actions(events models.Events) []string {
	var out []string
	for _, e := range events.Events {
		out = append(out, e.Action+" "+e.URI)
	}
	return out
}

func TestFeed(t *testing.T) {
	ctx, s := begin(t)
	cases := []struct {
		caller access.Caller
		want   []string
	}{
		{access.Caller{User: "alice", Orgs: []string{"acme"}}, []string{"override skill://alice/notes", "channel skill://acme/billing/refunds"}},
		{access.Caller{User: "carol"}, []string{"grant ", "channel skill://acme/billing/refunds"}},
		{access.Caller{User: "bob"}, []string{"bind ", "channel skill://bob/secret"}},
		{access.Caller{User: "root", Admins: []string{"*"}}, []string{"bind ", "grant ", "channel skill://bob/secret", "override skill://alice/notes", "channel skill://acme/billing/refunds"}},
	}
	for _, c := range cases {
		events, err := s.Catalog.Feed(ctx, c.caller, models.EventQuery{Limit: 100})
		if err != nil {
			t.Fatal(err)
		}
		if got := actions(events); !slices.Equal(got, c.want) {
			t.Errorf("%s: feed = %q, want %q", c.caller.User, got, c.want)
		}
	}
	page, err := s.Catalog.Feed(ctx, access.Caller{User: "root", Admins: []string{"*"}}, models.EventQuery{Limit: 2})
	if err != nil || len(page.Events) != 2 || page.Next == 0 {
		t.Fatalf("first page = %+v, %v", page, err)
	}
	rest, err := s.Catalog.Feed(ctx, access.Caller{User: "root", Admins: []string{"*"}}, models.EventQuery{After: page.Next, Limit: 100})
	if err != nil || len(rest.Events) != 3 || rest.Events[0].ID >= page.Next {
		t.Fatalf("second page = %+v, %v", rest, err)
	}
}

func TestNamespaces(t *testing.T) {
	ctx, s := begin(t)
	carol, err := s.Namespaces.List(ctx, access.Caller{User: "carol"})
	if err != nil {
		t.Fatal(err)
	}
	want := []models.Namespace{
		{Prefix: "acme/billing", Role: "write", Skills: 1, Grants: 1, Review: "auto", Inherited: true},
		{Prefix: "carol", Role: "admin", Skills: 0, Grants: 0, Review: "manual", Inherited: true},
	}
	if !slices.Equal(carol.Namespaces, want) {
		t.Fatalf("carol = %+v", carol.Namespaces)
	}
	root, err := s.Namespaces.List(ctx, access.Caller{User: "root", Admins: []string{"*"}})
	if err != nil {
		t.Fatal(err)
	}
	var prefixes []string
	for _, n := range root.Namespaces {
		prefixes = append(prefixes, n.Prefix)
	}
	if !slices.Equal(prefixes, []string{"acme", "acme/billing", "alice", "bob", "root"}) || root.Namespaces[0].Inherited || root.Namespaces[0].Role != "admin" {
		t.Fatalf("root = %+v", root.Namespaces)
	}
}

func TestQueue(t *testing.T) {
	ctx, s := begin(t,
		`INSERT INTO versions (skill_uri, id, label, state, source, created_by) VALUES ('skill://acme/billing/refunds', 'sha256:a', '1.0.0', 'review', '{}', 'carol')`,
		`INSERT INTO reviews (skill_uri, version_id, kind, verdict, detail, actor) VALUES ('skill://acme/billing/refunds', 'sha256:a', 'scan', 'warn', '{}', 'system')`,
		`UPDATE skills SET requested = 'public' WHERE uri = 'skill://alice/notes'`,
		`INSERT INTO events (actor, action, skill_uri, detail) VALUES ('alice', 'request', 'skill://alice/notes', '{"visibility": "public", "verdict": "requested"}')`,
	)
	queue, err := s.Review.Queue(ctx, access.Caller{User: "root", Admins: []string{"*"}, Reviewer: true})
	if err != nil {
		t.Fatal(err)
	}
	want := []models.Approval{
		{URI: "skill://acme/billing/refunds", Version: "sha256:a", Label: "1.0.0", Visibility: "internal", Scan: "warn", CreatedBy: "carol"},
		{URI: "skill://alice/notes", Visibility: "public", CreatedBy: "alice"},
	}
	for i := range queue.Approvals {
		if queue.Approvals[i].CreatedAt.IsZero() {
			t.Errorf("approval %d has no created_at", i)
		}
		queue.Approvals[i].CreatedAt = want[0].CreatedAt
	}
	if !slices.Equal(queue.Approvals, want) {
		t.Fatalf("queue = %+v", queue.Approvals)
	}
	bob, err := s.Review.Queue(ctx, access.Caller{User: "bob"})
	if err != nil || len(bob.Approvals) != 0 {
		t.Fatalf("bob = %+v, %v", bob, err)
	}
}

func TestEventLabels(t *testing.T) {
	ctx, s := begin(t,
		`INSERT INTO versions (skill_uri, id, label, source, created_by) VALUES ('skill://alice/notes', 'sha256:b', '2.0.0', '{}', 'alice')`,
		`INSERT INTO events (actor, action, skill_uri, version_id) VALUES ('alice', 'ingest', 'skill://alice/notes', 'sha256:b'), ('alice', 'delete', 'skill://alice/notes', 'sha256:gone')`,
	)
	alice := access.Caller{User: "alice"}
	history, err := s.Catalog.Events(ctx, alice, models.EventsInput{SkillPath: models.SkillPath{Skill: "alice/notes"}, EventQuery: models.EventQuery{Limit: 2}})
	if err != nil {
		t.Fatal(err)
	}
	feed, err := s.Catalog.Feed(ctx, alice, models.EventQuery{Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	for _, list := range []models.Events{history, feed} {
		if len(list.Events) != 2 || list.Events[0].Label != "" || list.Events[1].Label != "2.0.0" || list.Next != list.Events[1].ID {
			t.Fatalf("events = %+v", list)
		}
	}
}

func TestCertified(t *testing.T) {
	ctx, s := begin(t,
		`INSERT INTO versions (skill_uri, id, state, source, created_by) VALUES ('skill://acme/billing/refunds', 'sha256:c', 'published', '{}', 'carol'), ('skill://acme/billing/refunds', 'sha256:d', 'published', '{}', 'carol')`,
		`INSERT INTO reviews (skill_uri, version_id, kind, verdict, detail, actor) VALUES ('skill://acme/billing/refunds', 'sha256:c', 'platform', 'approved', '{}', 'root'), ('skill://acme/billing/refunds', 'sha256:d', 'decision', 'approved', '{}', 'carol')`,
	)
	detail, err := s.Catalog.Get(ctx, access.Caller{User: "carol"}, models.SkillPath{Skill: "acme/billing/refunds"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(detail.Certified, []string{"sha256:c"}) || detail.Role != "write" {
		t.Fatalf("detail = %+v", detail)
	}
	empty, err := s.Catalog.Get(ctx, access.Caller{User: "alice"}, models.SkillPath{Skill: "alice/notes"})
	if err != nil || empty.Certified == nil || len(empty.Certified) != 0 {
		t.Fatalf("empty = %+v, %v", empty, err)
	}
}

func TestListing(t *testing.T) {
	ctx, s := begin(t,
		`INSERT INTO versions (skill_uri, id, label, state, source, created_by) VALUES ('skill://alice/notes', 'sha256:e', '3.1.0', 'published', '{}', 'alice')`,
		`INSERT INTO channels (skill_uri, name, version_id) VALUES ('skill://alice/notes', 'stable', 'sha256:e')`,
		`INSERT INTO entries (skill_uri, version_id, description, headings, triggers, summary, body, domain, tags, requires, questions, os, commands)
		 VALUES ('skill://alice/notes', 'sha256:e', '记笔记', '', '整理会议记录时', '', '', 'office', '{}', '{}', '{}', '{}', '{}')`,
	)
	page, err := s.Catalog.List(ctx, access.Caller{User: "alice"}, models.SkillQuery{Namespace: "alice", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Skills) != 1 || page.Skills[0].Stable != "sha256:e" || page.Skills[0].Label != "3.1.0" || !page.Skills[0].Trigger || page.Skills[0].Description != "记笔记" {
		t.Fatalf("alice = %+v", page.Skills)
	}
	other, err := s.Catalog.List(ctx, access.Caller{User: "carol"}, models.SkillQuery{Namespace: "acme", Limit: 10})
	if err != nil || len(other.Skills) != 1 || other.Skills[0].Trigger || other.Skills[0].Label != "" {
		t.Fatalf("carol = %+v, %v", other, err)
	}
}
