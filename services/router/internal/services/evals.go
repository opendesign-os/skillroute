package services

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/router/internal/domain"
	"github.com/opendesign-os/skillroute/services/router/internal/models"
	"github.com/opendesign-os/skillroute/services/router/internal/repositories"
	"github.com/opendesign-os/skillroute/services/router/internal/schemas"
)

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
	for _, example := range cases {
		started := time.Now()
		trace, recalled, err := s.router.Replay(ctx, evaluator, protocol.Task{Request: example.Request, Active: example.Active})
		if err != nil {
			return models.Eval{}, fmt.Errorf("task %s: %w", example.ID, err)
		}
		run := domain.Run{Case: example, Decision: trace.Decision, Recalled: recalled, Latency: float64(time.Since(started).Microseconds()) / 1000}
		for _, candidate := range trace.Candidates {
			run.Ranking = append(run.Ranking, candidate.URI)
			run.Points = append(run.Points, domain.Point{Probability: candidate.Probability, Score: candidate.Score, Relevant: slices.Contains(example.Expected, candidate.URI)})
		}
		runs, last = append(runs, run), trace
	}
	scores, confusion, bins := domain.Measure(runs, s.router.policy.Cost)
	var err error
	if scores.Adoption, err = s.store.Adoption(ctx, since()); err != nil {
		return models.Eval{}, err
	}
	out := report{Scores: scores, Reliability: bins}
	for _, expected := range protocol.Decisions {
		for _, actual := range protocol.Decisions {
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
	row, err := s.store.InsertEval(ctx, schemas.InsertEvalParams{Dataset: dataset, Cases: int64(len(cases)), Config: last.Config, Catalog: last.Catalog, Model: s.router.policy.Rerank.Model, Passed: passed, Report: data})
	if err != nil {
		return models.Eval{}, err
	}
	return evaluation(row)
}

func (s *Evals) List(ctx context.Context, caller access.Caller, query models.EvalQuery) (models.Evals, error) {
	if err := platform(caller); err != nil {
		return models.Evals{}, err
	}
	rows, err := s.store.Evals(ctx, schemas.EvalsParams{After: query.After, Count: int64(query.Limit)})
	if err != nil {
		return models.Evals{}, err
	}
	page := models.Evals{Evals: make([]models.Eval, len(rows)), Next: next(rows, query.Limit, func(row schemas.Eval) int64 { return row.ID })}
	for i, row := range rows {
		if page.Evals[i], err = evaluation(row); err != nil {
			return models.Evals{}, err
		}
	}
	return page, nil
}

func (s *Evals) Get(ctx context.Context, caller access.Caller, in models.EvalPath) (models.Eval, error) {
	if err := platform(caller); err != nil {
		return models.Eval{}, err
	}
	row, err := s.store.Eval(ctx, in.ID)
	if postgres.Missing(err) {
		return models.Eval{}, problem.NotFound("Evaluation %d not found", in.ID)
	}
	if err != nil {
		return models.Eval{}, err
	}
	return evaluation(row)
}

func evaluation(row schemas.Eval) (models.Eval, error) {
	var decoded report
	if err := json.Unmarshal(row.Report, &decoded); err != nil {
		return models.Eval{}, err
	}
	return models.Eval{ID: row.ID, At: row.At, Dataset: row.Dataset, Cases: int(row.Cases), Config: row.Config, Catalog: row.Catalog, Model: row.Model, Passed: row.Passed,
		Baseline: decoded.Baseline, Scores: decoded.Scores, Confusion: decoded.Confusion, Reliability: decoded.Reliability, Checks: decoded.Checks, Calibration: decoded.Calibration}, nil
}

func platform(caller access.Caller) error {
	if slices.Contains(caller.Admins, skill.Everything) {
		return nil
	}
	return problem.Forbidden("Evaluations are only available to platform admins (admin:*)")
}
