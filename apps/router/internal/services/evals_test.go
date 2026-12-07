package services

import (
	"log/slog"
	"net/http"
	"testing"

	"github.com/opendesign-os/skillroute/apps/router/internal/domain"
	"github.com/opendesign-os/skillroute/apps/router/internal/models"
	"github.com/opendesign-os/skillroute/apps/router/internal/repositories"
	"github.com/opendesign-os/skillroute/libs/go/access"
)

func TestEvals(t *testing.T) {
	ctx, tx := begin(t)
	fixtures(t, ctx, tx)
	index, err := repositories.OpenIndex()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = index.Close() })
	store := repositories.New(tx)
	router, err := newRouter(Options{Store: store, Index: index, Policy: Defaults(), Log: slog.New(slog.DiscardHandler)})
	if err == nil {
		err = router.Build(ctx)
	}
	if err != nil {
		t.Fatal(err)
	}
	evals := &Evals{store: store, router: router}
	cases := []domain.Case{
		{ID: "refund", Request: "客户要求订单退款", Expected: []string{"skill://acme/billing/refunds"}, Decision: domain.Route},
		{ID: "weather", Request: "今天天气怎么样", Decision: domain.NoRoute},
	}
	first, err := evals.Run(ctx, "core", cases)
	if err != nil {
		t.Fatal(err)
	}
	if first.Cases != 2 || first.Scores.Recall != 1 || first.Scores.Hit != 1 || first.Scores.Negative != 0 || first.Baseline != nil || !first.Passed || len(first.Confusion) != 9 || len(first.Reliability) != domain.Bins {
		t.Fatalf("first eval = %+v", first)
	}
	second, err := evals.Run(ctx, "core", cases)
	if err != nil || second.Baseline == nil || *second.Baseline != first.ID || !second.Passed {
		t.Fatalf("second eval = %+v, %v", second, err)
	}
	admin := access.Caller{User: "root", Admins: []string{"*"}}
	page, err := evals.List(ctx, admin, models.EvalQuery{Limit: 1})
	if err != nil || len(page.Evals) != 1 || page.Evals[0].ID != second.ID || page.Next != second.ID {
		t.Fatalf("List = %+v, %v", page, err)
	}
	if got, err := evals.Get(ctx, admin, models.EvalPath{ID: first.ID}); err != nil || got.Scores != first.Scores {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	if _, err := evals.List(ctx, access.Caller{User: "alice", Orgs: []string{"acme"}}, models.EvalQuery{Limit: 1}); status(err) != http.StatusForbidden {
		t.Fatalf("non-admin List should be 403, got %v", err)
	}
	if _, err := evals.Get(ctx, admin, models.EvalPath{ID: second.ID + 100}); status(err) != http.StatusNotFound {
		t.Fatalf("missing eval should be 404, got %v", err)
	}
}
