package services

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/policy"
	"github.com/opendesign-os/skillroute/packages/go/postgres"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/router/internal/domain"
	"github.com/opendesign-os/skillroute/services/router/internal/models"
	"github.com/opendesign-os/skillroute/services/router/internal/repositories"
	"github.com/opendesign-os/skillroute/services/router/internal/schemas"
)

const (
	summaryLock = 7268201
	period      = 30
	periodLimit = 366
	rivalLeast  = 3
	rivalLimit  = 500
	groupLeast  = 5
	day         = 24 * time.Hour
)

type Records struct {
	store     *repositories.Store
	module    *iam.Module
	scopes    *scopes
	calls     *Calls
	retention time.Duration
}

func (s *Records) Summarize(ctx context.Context, now time.Time) error {
	keep, err := s.keep(ctx)
	if err != nil {
		return err
	}
	return s.store.Tx(ctx, func(_ pgx.Tx, queries *schemas.Queries) error {
		claimed, err := queries.Claim(ctx, summaryLock)
		if err != nil || !claimed {
			return err
		}
		last, err := queries.Summary(ctx)
		if postgres.Missing(err) {
			last, err = queries.Earliest(ctx)
		}
		if err != nil {
			return err
		}
		today := now.UTC().Truncate(day)
		for date := last.UTC().Truncate(day).Add(-day); !date.After(today); date = date.Add(day) {
			if err := queries.ClearUsage(ctx, date); err != nil {
				return err
			}
			if err := queries.ClearRivals(ctx, date); err != nil {
				return err
			}
			if err := queries.SummarizeUsage(ctx, schemas.SummarizeUsageParams{Day: date, Since: date, Until: date.Add(day)}); err != nil {
				return err
			}
			if err := queries.SummarizeRivals(ctx, schemas.SummarizeRivalsParams{Day: date, Since: date, Until: date.Add(day)}); err != nil {
				return err
			}
		}
		if err := queries.Summarized(ctx, now); err != nil {
			return err
		}
		before := now.Add(-s.retention)
		if err := queries.ExpireTraces(ctx, before); err != nil {
			return err
		}
		if err := queries.ExpireOutcomes(ctx, before); err != nil {
			return err
		}
		for tenant, days := range keep {
			if err := queries.ExpireCalls(ctx, schemas.ExpireCallsParams{Tenant: tenant, Before: now.AddDate(0, 0, -days)}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Records) keep(ctx context.Context) (map[string]int, error) {
	tree := s.module.Tree()
	keep := map[string]int{}
	for _, node := range append(tree.Tenants(), iam.Node{ID: 1, Path: iam.Root}) {
		value, err := s.module.Setting(ctx, node.ID, policy.Keep)
		if err != nil {
			return nil, err
		}
		var days int
		if err := json.Unmarshal(value, &days); err != nil {
			return nil, err
		}
		keep[node.Path] = days
	}
	return keep, nil
}

func (s *Records) Stats(ctx context.Context, caller iam.Caller, in models.StatsQuery) (models.Stats, error) {
	found, err := s.scopes.view(ctx, caller)
	if err != nil {
		return models.Stats{}, err
	}
	namespace := ""
	if in.Namespace != "" {
		namespace = skill.Join(in.Namespace, "")
	}
	start := since()
	out := models.Stats{Days: period, Skills: []models.Tally{}, Pairs: []models.Pair{}}
	stats, err := s.module.Decide(ctx, caller, policy.Stats)
	if err != nil {
		return out, err
	}
	if !stats.Empty() {
		usage, err := s.store.SkillUsage(ctx, schemas.SkillUsageParams{Since: start, Namespace: namespace, Everything: stats.Platform, Nodes: array(stats.Allow.Nodes), Denied: array(stats.Deny.Nodes)})
		if err != nil {
			return out, err
		}
		for _, row := range usage {
			if found.visible(row.ID, row.NodeID, row.Visibility) {
				out.Skills = append(out.Skills, models.Tally{URI: row.URI, Candidates: row.Candidates, Recommended: row.Recommended, Adopted: row.Adopted, Helpful: row.Helpful, Unhelpful: row.Unhelpful})
			}
		}
		rivals, err := s.store.Rivals(ctx, schemas.RivalsParams{Since: start, Namespace: namespace, Least: rivalLeast})
		if err != nil {
			return out, err
		}
		for _, rival := range rivals {
			if len(out.Pairs) < rivalLimit && found.visible(rival.SourceID, rival.SourceNode, rival.SourceVisibility) && found.visible(rival.TargetID, rival.TargetNode, rival.TargetVisibility) {
				out.Pairs = append(out.Pairs, models.Pair{Source: rival.Source, Target: rival.Target, Kind: "rival", Weight: float64(rival.Together)})
			}
		}
	}
	relations, err := s.store.Relations(ctx, namespace)
	if err != nil {
		return out, err
	}
	for _, relation := range relations {
		if found.visible(relation.SourceID, relation.SourceNode, relation.SourceVisibility) && found.visible(relation.TargetID, relation.TargetNode, relation.TargetVisibility) {
			out.Pairs = append(out.Pairs, models.Pair{Source: relation.Source, Target: relation.Target, Kind: relation.Kind, Weight: relation.Weight})
		}
	}
	return out, nil
}

func (s *Records) Usage(ctx context.Context, caller iam.Caller, query models.UsageQuery) (models.Usage, error) {
	stats, err := s.calls.coverage(ctx, caller, policy.Stats, s.module.Node(caller.Tenant))
	if err != nil {
		return models.Usage{}, err
	}
	until := query.Until.UTC().Add(day - time.Nanosecond).Truncate(day)
	if query.Until.IsZero() {
		until = time.Now().UTC().Truncate(day).Add(day)
	}
	start := query.Since.UTC().Truncate(day)
	if query.Since.IsZero() {
		start = until.AddDate(0, 0, -period)
	}
	if until.Sub(start) > periodLimit*day {
		return models.Usage{}, problem.Invalid("The period can span at most %d days; narrow since and until", periodLimit)
	}
	previous := start.Add(-until.Sub(start))
	tenant := s.scopes.identify(caller).tenant.Path
	out := models.Usage{Series: []models.Period{}, Rows: []models.Row{}}
	if out.AsOf, err = s.store.Summary(ctx); err != nil && !postgres.Missing(err) {
		return out, err
	}
	skills := pattern(query.SkillURI)
	counts, err := s.store.UsageCounts(ctx, schemas.UsageCountsParams{Since: start, Bucket: query.Bucket, By: query.By, Previous: previous, Until: until, Everything: stats.everything, Nodes: stats.nodes, Denied: stats.denied, Skill: skills, Source: query.Source, Tenant: tenant, Entrypoint: query.Entrypoint})
	if err != nil {
		return out, err
	}
	members, err := s.store.UsageMembers(ctx, schemas.UsageMembersParams{Since: start, Bucket: query.Bucket, By: query.By, Previous: previous, Until: until, Everything: stats.everything, Nodes: stats.nodes, Denied: stats.denied, Skill: skills, Source: query.Source, Tenant: tenant, Entrypoint: query.Entrypoint})
	if err != nil {
		return out, err
	}
	active := map[slot]int64{}
	for _, row := range members {
		active[slot{row.Current, row.Level, row.Start.Unix(), row.Key}] = row.Members
	}
	points := map[int64]models.Counts{}
	for _, row := range counts {
		total := models.Counts{Candidates: row.Candidates, Recommended: row.Recommended, Adopted: row.Adopted, Loaded: row.Loaded, Read: row.Read, Helpful: row.Helpful, Unhelpful: row.Unhelpful, Members: active[slot{row.Current, row.Level, row.Start.Unix(), row.Key}]}
		switch {
		case row.Level == 3 && row.Current:
			out.Total = total
		case row.Level == 3:
			out.Previous = total
		case row.Level == 1 && row.Current:
			points[row.Start.Unix()] = total
		case row.Level == 2 && row.Current && query.By != "group" && query.By != "member":
			out.Rows = append(out.Rows, models.Row{Key: row.Key, Counts: total})
		}
	}
	first, step := start, 1
	if query.Bucket == "week" {
		first, step = start.AddDate(0, 0, -((int(start.Weekday())+6)%7)), 7
	}
	for at := first; at.Before(until); at = at.AddDate(0, 0, step) {
		out.Series = append(out.Series, models.Period{Start: at, Counts: points[at.Unix()]})
	}
	switch query.By {
	case "group":
		rows, err := s.store.UsageGroups(ctx, schemas.UsageGroupsParams{Since: start, Until: until, Everything: stats.everything, Nodes: stats.nodes, Denied: stats.denied, Skill: skills, Source: query.Source, Tenant: tenant, Entrypoint: query.Entrypoint, Least: groupLeast})
		if err != nil {
			return out, err
		}
		for _, row := range rows {
			out.Rows = append(out.Rows, models.Row{Key: row.Key, Counts: models.Counts{Candidates: row.Candidates, Recommended: row.Recommended, Adopted: row.Adopted, Loaded: row.Loaded, Read: row.Read, Helpful: row.Helpful, Unhelpful: row.Unhelpful, Members: row.Members}})
		}
	case "member":
		people, err := s.calls.coverage(ctx, caller, policy.Calls, iam.Target{Personal: true, Owner: caller.MemberID()})
		if err != nil {
			return out, err
		}
		rows, err := s.store.UsagePeople(ctx, schemas.UsagePeopleParams{Since: start, Until: until, Everything: people.everything, Nodes: people.nodes, Chains: people.chains, Members: people.members, Denied: people.denied, Barred: people.barred, Excluded: people.excluded, Skill: skills, Source: query.Source, Tenant: tenant, Entrypoint: query.Entrypoint})
		if err != nil {
			return out, err
		}
		for _, row := range rows {
			out.Rows = append(out.Rows, models.Row{Key: row.Key, Counts: models.Counts{Candidates: row.Candidates, Recommended: row.Recommended, Adopted: row.Adopted, Loaded: row.Loaded, Read: row.Read, Helpful: row.Helpful, Unhelpful: row.Unhelpful, Members: row.Members}})
		}
	}
	return out, nil
}

type slot struct {
	current bool
	level   int32
	start   int64
	key     string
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

func since() time.Time {
	return time.Now().UTC().Truncate(day).AddDate(0, 0, 1-period)
}
