package services

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/router/internal/domain"
	"github.com/opendesign-os/skillroute/services/router/internal/models"
	"github.com/opendesign-os/skillroute/services/router/internal/repositories"
	"github.com/opendesign-os/skillroute/services/router/internal/schemas"
)

const (
	summaryLock = 7268201
	statsDays   = 30
	rivalLeast  = 3
)

type Records struct {
	store     *repositories.Store
	retention time.Duration
	log       *slog.Logger
}

func (s *Records) Summarize(ctx context.Context, now time.Time) error {
	return s.store.Tx(ctx, func(q *schemas.Queries) error {
		claimed, err := q.Claim(ctx, summaryLock)
		if err != nil || !claimed {
			return err
		}
		last, err := q.Summarized(ctx)
		if err != nil {
			return err
		}
		today := now.UTC().Truncate(24 * time.Hour)
		for day := last.AddDate(0, 0, -1); !day.After(today); day = day.AddDate(0, 0, 1) {
			for _, step := range []func(context.Context, time.Time) error{q.ClearUsage, q.ClearRivals, q.SummarizeUsage, q.SummarizeRivals} {
				if err := step(ctx, day); err != nil {
					return err
				}
			}
		}
		before := now.Add(-s.retention)
		if err := q.ExpireTraces(ctx, before); err != nil {
			return err
		}
		return q.ExpireOutcomes(ctx, before)
	})
}

func (s *Records) Stats(ctx context.Context, caller access.Caller, in models.StatsQuery) (models.Stats, error) {
	granted, err := grants(ctx, s.store, caller)
	if err != nil {
		return models.Stats{}, err
	}
	everything, paths := access.Coverage(caller.Prefixes(granted, access.Read))
	namespace := ""
	if in.Namespace != "" {
		namespace = skill.Join(in.Namespace, "")
	}
	since := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, 1-statsDays)
	out := models.Stats{Days: statsDays, Skills: []models.Usage{}, Pairs: []models.Pair{}}
	usage, err := s.store.Usage(ctx, schemas.UsageParams{Since: since, Namespace: namespace, Caller: caller.User, Orgs: caller.Orgs, Everything: everything, Paths: paths})
	if err != nil {
		return out, err
	}
	for _, u := range usage {
		out.Skills = append(out.Skills, models.Usage(u))
	}
	rivals, err := s.store.Rivals(ctx, schemas.RivalsParams{Since: since, Namespace: namespace, Caller: caller.User, Orgs: caller.Orgs, Everything: everything, Paths: paths, Least: rivalLeast})
	if err != nil {
		return out, err
	}
	for _, r := range rivals {
		out.Pairs = append(out.Pairs, models.Pair{Source: r.Source, Target: r.Target, Kind: "rival", Weight: float64(r.Together)})
	}
	relations, err := s.store.Relations(ctx, schemas.RelationsParams{Namespace: namespace, Caller: caller.User, Orgs: caller.Orgs, Everything: everything, Paths: paths})
	if err != nil {
		return out, err
	}
	for _, r := range relations {
		out.Pairs = append(out.Pairs, models.Pair(r))
	}
	return out, nil
}

func (s *Records) Labels(ctx context.Context, since time.Time) ([]domain.Case, error) {
	rows, err := s.store.Labels(ctx, since)
	if err != nil {
		return nil, err
	}
	labeled := make([]domain.Labeled, 0, len(rows))
	for _, row := range rows {
		var task protocol.Task
		if json.Unmarshal(row.Context, &task) != nil || strings.HasPrefix(task.Request, "sha256:") {
			continue
		}
		labeled = append(labeled, domain.Labeled{ID: row.ID, Request: row.Request, Active: task.Active, Recommended: row.Recommended, Used: row.Used})
	}
	return domain.Labels(labeled), nil
}
