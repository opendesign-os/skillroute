package services

import (
	"slices"
	"testing"
	"time"

	"github.com/opendesign-os/skillroute/apps/router/internal/domain"
	"github.com/opendesign-os/skillroute/apps/router/internal/models"
	"github.com/opendesign-os/skillroute/apps/router/internal/repositories"
	"github.com/opendesign-os/skillroute/libs/go/access"
)

func TestRecords(t *testing.T) {
	ctx, tx := begin(t)
	_, version := fixtures(t, ctx, tx)
	statements := []string{
		`INSERT INTO skills (uri, visibility) VALUES ('skill://acme/billing/orders', 'internal')`,
		`INSERT INTO versions (skill_uri, id, state, source, created_by) VALUES ('skill://acme/billing/orders', $1, 'published', '{}', 'test')`,
		`UPDATE entries SET requires = '{skill://acme/billing/orders}' WHERE skill_uri = 'skill://acme/billing/refunds'`,
		`INSERT INTO entries (skill_uri, version_id, description, headings, triggers, summary, body, domain, tags, requires, questions, os, commands)
		 VALUES ('skill://acme/billing/orders', $1, '查订单', '', '', '', '', 'business', '{}', '{}', '{}', '{}', '{}')`,
	}
	for _, statement := range statements {
		var args []any
		if slices.Contains([]byte(statement), '$') {
			args = []any{version}
		}
		if _, err := tx.Exec(ctx, statement, args...); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	for i, at := range []time.Time{now, now, now, now.AddDate(0, 0, -40)} {
		id := []string{"t-1", "t-2", "t-3", "t-old"}[i]
		if _, err := tx.Exec(ctx, `INSERT INTO traces (id, at, caller, request, context, decision, timings, config, catalog) VALUES ($1, $2, 'alice', '退款', '{}', 'route', '{}', 'c', 1)`, id, at); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO trace_candidates (trace_id, position, skill_uri, version_id, reason, ranks, fused, selected) VALUES
			($1, 0, 'skill://acme/billing/refunds', $2, 'recall', '{}', 0.03, true), ($1, 1, 'skill://acme/billing/orders', $2, 'recall', '{}', 0.02, false)`, id, version); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tx.Exec(ctx, `INSERT INTO outcomes (trace_id, skill_uri, used, helpful, source) VALUES
		('t-1', 'skill://acme/billing/refunds', true, true, 'feedback'), ('t-2', 'skill://acme/billing/refunds', true, NULL, 'load')`); err != nil {
		t.Fatal(err)
	}

	records := &Records{store: repositories.New(tx), retention: 30 * 24 * time.Hour}
	if err := records.Summarize(ctx, now); err != nil {
		t.Fatal(err)
	}
	if err := records.Summarize(ctx, now); err != nil {
		t.Fatal("summarizing twice should be idempotent:", err)
	}
	var left int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM traces`).Scan(&left); err != nil || left != 3 {
		t.Fatalf("traces left = %d, %v; the 40-day-old trace should be expired", left, err)
	}

	member := access.Caller{User: "alice", Orgs: []string{"acme"}}
	stats, err := records.Stats(ctx, member, models.StatsQuery{})
	if err != nil {
		t.Fatal(err)
	}
	refunds := models.Usage{URI: "skill://acme/billing/refunds", Candidates: 3, Recommended: 3, Loaded: 2, Helpful: 1}
	if stats.Days != 30 || len(stats.Skills) != 2 || stats.Skills[1] != refunds {
		t.Fatalf("usage = %+v", stats.Skills)
	}
	want := []models.Pair{
		{Source: "skill://acme/billing/orders", Target: "skill://acme/billing/refunds", Kind: "rival", Weight: 3},
		{Source: "skill://acme/billing/refunds", Target: "skill://acme/billing/orders", Kind: "requires", Weight: 1},
	}
	if !slices.Equal(stats.Pairs, want) {
		t.Fatalf("pairs = %+v", stats.Pairs)
	}
	if outsider, _ := records.Stats(ctx, access.Caller{User: "eve"}, models.StatsQuery{}); len(outsider.Skills) != 0 || len(outsider.Pairs) != 0 {
		t.Fatalf("outsider stats = %+v", outsider)
	}
	if scoped, _ := records.Stats(ctx, member, models.StatsQuery{Namespace: "acme/support"}); len(scoped.Skills) != 0 {
		t.Fatalf("namespace filter = %+v", scoped)
	}

	cases, err := records.Labels(ctx, now.Add(-time.Hour))
	if err != nil || len(cases) != 2 || cases[0].ID != "t-1" || cases[0].Grades["skill://acme/billing/refunds"] != 1 || cases[0].Decision != domain.Route {
		t.Fatalf("labels = %+v, %v", cases, err)
	}
	tasks, relevance, err := domain.EncodeCases(cases)
	if err != nil {
		t.Fatal(err)
	}
	if parsed, err := domain.ParseCases(tasks, relevance); err != nil || len(parsed) != 2 || parsed[1].Expected[0] != "skill://acme/billing/refunds" {
		t.Fatalf("exported labels do not parse back: %+v, %v", parsed, err)
	}
}
