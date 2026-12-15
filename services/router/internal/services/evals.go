package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/router/internal/domain"
	"github.com/opendesign-os/skillroute/services/router/internal/models"
	"github.com/opendesign-os/skillroute/services/router/internal/repositories"
	"github.com/opendesign-os/skillroute/services/router/internal/schemas"
)

var decisions = []string{protocol.Route, protocol.Ambiguous, protocol.NoRoute}

type Evals struct {
	store  *repositories.Store
	router *Router
}

type report struct {
	Baseline    *int64              `json:"baseline"`
	Scores      domain.Scores       `json:"scores"`
	Confusion   []models.Cell       `json:"confusion"`
	Reliability []domain.Bin        `json:"reliability"`
	Checks      []domain.Check      `json:"checks"`
	Calibration *domain.Calibration `json:"calibration"`
}

func (s *Evals) Run(ctx context.Context, dataset string, cases []domain.Case) (models.Eval, error) {
	evaluator := access.Caller{User: "eval", Admins: []string{skill.Everything}}
	runs := make([]domain.Run, 0, len(cases))
	var last protocol.Trace
	for _, c := range cases {
		started := time.Now()
		trace, recalled, err := s.router.Replay(ctx, evaluator, protocol.Task{Request: c.Request, Active: c.Active})
		if err != nil {
			return models.Eval{}, fmt.Errorf("任务 %s：%w", c.ID, err)
		}
		run := domain.Run{Case: c, Decision: trace.Decision, Recalled: recalled, Latency: float64(time.Since(started).Microseconds()) / 1000}
		for _, candidate := range trace.Candidates {
			run.Ranking = append(run.Ranking, candidate.URI)
			run.Points = append(run.Points, domain.Point{P: candidate.P, Score: candidate.Score, Relevant: slices.Contains(c.Expected, candidate.URI)})
		}
		runs, last = append(runs, run), trace
	}
	scores, confusion, bins := domain.Measure(runs, s.router.policy.Cost)
	var err error
	if scores.Adoption, err = s.store.Adoption(ctx, time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, 1-statsDays)); err != nil {
		return models.Eval{}, err
	}
	out := report{Scores: scores, Reliability: bins}
	for _, expected := range decisions {
		for _, actual := range decisions {
			out.Confusion = append(out.Confusion, models.Cell{Expected: expected, Actual: actual, Count: confusion[expected][actual]})
		}
	}
	var points []domain.Point
	for _, run := range runs {
		points = append(points, run.Points...)
	}
	if fitted, ok := domain.Fit(points); ok {
		out.Calibration = &fitted
	}
	var baseline *domain.Scores
	previous, err := s.store.Baseline(ctx, dataset)
	switch {
	case err == nil:
		var earlier report
		if err := json.Unmarshal(previous.Report, &earlier); err != nil {
			return models.Eval{}, err
		}
		baseline, out.Baseline = &earlier.Scores, &previous.ID
	case !postgres.Missing(err):
		return models.Eval{}, err
	}
	passed, checks := domain.Gate(scores, baseline)
	out.Checks = checks
	data, err := json.Marshal(out)
	if err != nil {
		return models.Eval{}, err
	}
	row, err := s.store.InsertEval(ctx, schemas.InsertEvalParams{Dataset: dataset, Cases: int32(len(cases)), Config: last.Config, Catalog: last.Catalog, Model: s.router.policy.Rerank.Model, Passed: passed, Report: data})
	if err != nil {
		return models.Eval{}, err
	}
	return evaluation(row)
}

func (s *Evals) List(ctx context.Context, caller access.Caller, q models.EvalQuery) (models.Evals, error) {
	if err := platform(caller); err != nil {
		return models.Evals{}, err
	}
	rows, err := s.store.Evals(ctx, q.After, int64(q.Limit))
	if err != nil {
		return models.Evals{}, err
	}
	page := models.Evals{Evals: make([]models.Eval, len(rows))}
	for i, row := range rows {
		if page.Evals[i], err = evaluation(row); err != nil {
			return models.Evals{}, err
		}
	}
	if len(rows) == int(q.Limit) {
		page.Next = rows[len(rows)-1].ID
	}
	return page, nil
}

func (s *Evals) Get(ctx context.Context, caller access.Caller, in models.EvalPath) (models.Eval, error) {
	if err := platform(caller); err != nil {
		return models.Eval{}, err
	}
	row, err := s.store.Eval(ctx, in.ID)
	if postgres.Missing(err) {
		return models.Eval{}, missing("评测 %d 不存在", in.ID)
	}
	if err != nil {
		return models.Eval{}, err
	}
	return evaluation(row)
}

func evaluation(row schemas.Eval) (models.Eval, error) {
	var r report
	if err := json.Unmarshal(row.Report, &r); err != nil {
		return models.Eval{}, err
	}
	return models.Eval{ID: row.ID, At: row.At, Dataset: row.Dataset, Cases: int(row.Cases), Config: row.Config, Catalog: row.Catalog, Model: row.Model, Passed: row.Passed,
		Baseline: r.Baseline, Scores: r.Scores, Confusion: r.Confusion, Reliability: r.Reliability, Checks: r.Checks, Calibration: r.Calibration}, nil
}

func platform(caller access.Caller) error {
	if slices.Contains(caller.Admins, skill.Everything) {
		return nil
	}
	return rest.Fail(http.StatusForbidden, "评测只对平台管理员（admin:*）开放")
}
