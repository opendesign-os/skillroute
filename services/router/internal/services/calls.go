package services

import (
	"bytes"
	"cmp"
	"context"
	"encoding/csv"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"go.opentelemetry.io/otel/metric"

	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/policy"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/router/internal/domain"
	"github.com/opendesign-os/skillroute/services/router/internal/models"
	"github.com/opendesign-os/skillroute/services/router/internal/repositories"
	"github.com/opendesign-os/skillroute/services/router/internal/schemas"
)

const (
	queueSize   = 10000
	batchSize   = 500
	exportLimit = 100000
	exported    = "skills.calls.export"
)

type Calls struct {
	store   *repositories.Store
	module  *iam.Module
	scopes  *scopes
	queue   chan domain.Call
	mutex   sync.Mutex
	dropped map[int64]int32
	counter metric.Int64Counter
	log     *slog.Logger
}

func newCalls(options Options, scopes *scopes) (*Calls, error) {
	counter, err := meter.Int64Counter("skillroute.calls.dropped", metric.WithUnit("{call}"), metric.WithDescription("Call records dropped because the queue was full"))
	if err != nil {
		return nil, err
	}
	return &Calls{store: options.Store, module: options.Module, scopes: scopes, queue: make(chan domain.Call, queueSize), dropped: map[int64]int32{}, counter: counter, log: options.Log}, nil
}

func (c *Calls) record(ctx context.Context, found *scope, call domain.Call, node int64) {
	principal := found.caller.Principal()
	call.Node = found.attribute(node, call.Outcome)
	call.Member, call.PrincipalType, call.PrincipalID, call.Client = found.caller.MemberID(), principal.Type, principal.ID, found.caller.Client
	call.Source, call.Entrypoint = cmp.Or(call.Source, domain.Router), cmp.Or(call.Entrypoint, domain.Entrypoint(ctx))
	if call.Entrypoint != domain.Web {
		call.Harness = protocol.Name(protocol.Harness(ctx))
	}
	if call.CreatedAt.IsZero() {
		call.CreatedAt = time.Now()
	}
	call.Count = 1
	select {
	case c.queue <- call:
	default:
		c.mutex.Lock()
		c.dropped[found.attribute(0, "")]++
		c.mutex.Unlock()
		c.counter.Add(ctx, 1)
	}
}

func (c *Calls) fail(ctx context.Context, caller iam.Caller, call domain.Call, err error) {
	call.Outcome = domain.Failed
	if problem.Status(err) == http.StatusForbidden {
		call.Outcome, call.Reason = domain.Forbidden, domain.Denied
	}
	c.record(ctx, c.scopes.identify(caller), call, 0)
}

func (c *Calls) Run(ctx context.Context) {
	batch := domain.Batch{}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case call := <-c.queue:
			batch.Add(call)
			if len(batch) >= batchSize {
				c.write(ctx, batch.Take(time.Now(), true))
			}
		case now := <-ticker.C:
			c.write(ctx, batch.Take(now, false))
		case <-ctx.Done():
			for {
				select {
				case call := <-c.queue:
					batch.Add(call)
				default:
					c.write(ctx, batch.Take(time.Now(), true))
					return
				}
			}
		}
	}
}

func (c *Calls) write(ctx context.Context, calls []domain.Call) {
	c.mutex.Lock()
	dropped := c.dropped
	c.dropped = map[int64]int32{}
	c.mutex.Unlock()
	now := time.Now()
	for node, count := range dropped {
		calls = append(calls, domain.Call{CreatedAt: now, Node: node, PrincipalType: iam.TypeSystem, Source: domain.Router, Method: protocol.Gap, Count: count})
	}
	if len(calls) == 0 {
		return
	}
	rows := make([]schemas.InsertCallsParams, len(calls))
	for i, call := range calls {
		rows[i] = schemas.InsertCallsParams{
			CreatedAt: call.CreatedAt, NodeID: call.Node, MemberID: nullable(call.Member), PrincipalType: call.PrincipalType, PrincipalID: optional(call.PrincipalID),
			Client: optional(call.Client), Harness: optional(call.Harness), Source: call.Source, Entrypoint: optional(call.Entrypoint), Method: call.Method, SkillURI: optional(call.Skill),
			VersionID: optional(call.Version), Paths: call.Paths, Outcome: optional(call.Outcome), Reason: optional(call.Reason), TraceID: optional(call.Trace), Count: call.Count,
		}
		if rows[i].Paths == nil {
			rows[i].Paths = []string{}
		}
	}
	writing, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	err := c.store.Tx(writing, func(tx pgx.Tx, queries *schemas.Queries) error {
		if err := iam.Order(writing, tx); err != nil {
			return err
		}
		_, err := queries.InsertCalls(writing, rows)
		return err
	})
	if err != nil {
		c.log.Error("write call records", "calls", len(rows), "error", err)
	}
}

func nullable(value string) pgtype.UUID {
	var parsed pgtype.UUID
	if value != "" {
		_ = parsed.Scan(value)
	}
	return parsed
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func (c *Calls) Report(ctx context.Context, caller iam.Caller, reports protocol.Reports) error {
	found, err := c.scopes.view(ctx, caller)
	if err != nil {
		return err
	}
	var uris []string
	for _, report := range reports.Reports {
		if report.Method == protocol.Route {
			continue
		}
		if _, _, err := skill.Split(report.SkillURI); err != nil {
			return problem.Invalid("%v", err)
		}
		uris = append(uris, found.canonical(report.SkillURI))
	}
	rows, err := c.store.Skills(ctx, uris)
	if err != nil {
		return err
	}
	now := time.Now()
	for _, report := range reports.Reports {
		call := domain.Call{CreatedAt: report.CreatedAt, Source: domain.Edge, Entrypoint: domain.MCP, Method: report.Method, Version: report.VersionID, Paths: report.Paths, Outcome: domain.OK}
		if call.CreatedAt.After(now) {
			call.CreatedAt = now
		}
		var node int64
		if report.Method != protocol.Route {
			call.Skill, call.Reason = found.canonical(report.SkillURI), domain.Missing
			if index := slices.IndexFunc(rows, func(row schemas.SkillsRow) bool { return row.URI == call.Skill }); index >= 0 {
				call.Reason, node = found.judge(rows[index].ID, rows[index].URI, rows[index].NodeID, rows[index].Visibility), rows[index].NodeID
			}
			if call.Reason != "" {
				call.Outcome, node = domain.NotFound, 0
			}
		}
		c.record(ctx, found, call, node)
	}
	return nil
}

type coverage struct {
	everything bool
	tenants    []string
	nodes      []string
	chains     []string
	members    []string
	denied     []string
	barred     []string
	excluded   []string
}

func (c *Calls) coverage(ctx context.Context, caller iam.Caller, permission string, target iam.Target) (coverage, error) {
	decision, err := c.scopes.decide(ctx, caller, permission, target)
	if err != nil {
		return coverage{}, err
	}
	if decision.Empty() {
		return coverage{}, problem.Forbidden("Permission %s is required", permission)
	}
	found := coverage{everything: decision.Platform, nodes: array(decision.Allow.Nodes), chains: array(decision.Allow.Chains), denied: array(decision.Deny.Nodes), barred: array(decision.Deny.Chains)}
	found.members = append(slices.Clone(decision.Allow.Members), present(decision.Allow.Self)...)
	found.excluded = append(slices.Clone(decision.Deny.Members), present(decision.Deny.Self)...)
	for _, path := range decision.Allow.Nodes {
		if iam.Depth(path) == 2 && !decision.Deny.Covers(iam.Target{Path: path}) {
			found.tenants = append(found.tenants, path)
		}
	}
	found.members, found.excluded, found.tenants = array(found.members), array(found.excluded), array(found.tenants)
	return found, nil
}

func array(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func present(value string) []string {
	if value == "" {
		return nil
	}
	return []string{value}
}

func pattern(value string) string {
	if value == "" {
		return ""
	}
	if prefix, ok := strings.CutSuffix(value, "*"); ok {
		return skill.URI(prefix) + "%"
	}
	return skill.URI(value)
}

func window(since, until time.Time) (time.Time, time.Time) {
	if until.IsZero() {
		until = time.Now().Add(time.Minute)
	}
	return since, until
}

func (c *Calls) List(ctx context.Context, caller iam.Caller, query models.CallQuery) (models.Calls, error) {
	rows, err := c.list(ctx, caller, query, int64(query.Limit))
	if err != nil {
		return models.Calls{}, err
	}
	page := models.Calls{Calls: make([]models.Call, len(rows))}
	for i, row := range rows {
		page.Calls[i] = call(row)
	}
	if len(rows) == int(query.Limit) {
		page.Next = rows[len(rows)-1].ID
	}
	return page, nil
}

func (c *Calls) list(ctx context.Context, caller iam.Caller, query models.CallQuery, count int64) ([]schemas.ListCallsRow, error) {
	found, err := c.coverage(ctx, caller, policy.Calls, iam.Target{Personal: true, Owner: caller.MemberID()})
	if err != nil {
		return nil, err
	}
	since, until := window(query.Since, query.Until)
	return c.store.ListCalls(ctx, schemas.ListCallsParams{
		Everything: found.everything, Tenants: found.tenants, Nodes: found.nodes, Chains: found.chains, Members: found.members, Denied: found.denied, Barred: found.barred, Excluded: found.excluded,
		MemberID: query.MemberID, Skill: pattern(query.SkillURI), Harness: query.Harness, Client: query.Client, Method: query.Method, Outcome: query.Outcome, Source: query.Source,
		Entrypoint: query.Entrypoint, Since: since, Until: until, After: query.After, Ascending: query.Order == "asc", Count: count,
	})
}

func call(row schemas.ListCallsRow) models.Call {
	return models.Call{
		ID: row.ID, CreatedAt: row.CreatedAt, MemberID: row.MemberID, PrincipalType: row.PrincipalType, PrincipalID: deref(row.PrincipalID), Client: deref(row.Client),
		Harness: deref(row.Harness), Source: row.Source, Entrypoint: deref(row.Entrypoint), Method: row.Method, SkillURI: deref(row.SkillURI), VersionID: deref(row.VersionID),
		Paths: row.Paths, Outcome: deref(row.Outcome), Reason: row.Reason, TraceID: deref(row.TraceID), Count: int64(row.Count),
	}
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func (c *Calls) Facets(ctx context.Context, caller iam.Caller, query models.CallFilter) (models.Facets, error) {
	found, err := c.coverage(ctx, caller, policy.Calls, iam.Target{Personal: true, Owner: caller.MemberID()})
	if err != nil {
		return models.Facets{}, err
	}
	since, until := window(query.Since, query.Until)
	rows, err := c.store.FacetCalls(ctx, schemas.FacetCallsParams{
		Everything: found.everything, Nodes: found.nodes, Chains: found.chains, Members: found.members, Denied: found.denied, Barred: found.barred, Excluded: found.excluded,
		MemberID: query.MemberID, Skill: pattern(query.SkillURI), Harness: query.Harness, Client: query.Client, Method: query.Method, Outcome: query.Outcome, Source: query.Source,
		Entrypoint: query.Entrypoint, Since: since, Until: until, Bucket: bucket(since, until),
	})
	if err != nil {
		return models.Facets{}, err
	}
	out := models.Facets{Facets: []models.Facet{}, Histogram: []models.Bucket{}}
	for _, row := range rows {
		if row.Field != "time" {
			out.Facets = append(out.Facets, models.Facet{Field: row.Field, Value: row.Value, Count: row.Total})
			continue
		}
		start, err := time.Parse(time.RFC3339, row.Value)
		if err != nil {
			return models.Facets{}, err
		}
		out.Histogram = append(out.Histogram, models.Bucket{Start: start, Outcome: row.Outcome, Count: row.Total})
	}
	slices.SortFunc(out.Histogram, func(first, second models.Bucket) int { return first.Start.Compare(second.Start) })
	return out, nil
}

func bucket(since, until time.Time) string {
	switch span := until.Sub(since); {
	case since.IsZero() || span > 7*24*time.Hour:
		return "day"
	case span > 6*time.Hour:
		return "hour"
	}
	return "minute"
}

func (c *Calls) Export(ctx context.Context, caller iam.Caller, query models.CallExport) (models.Download, error) {
	listing := models.CallQuery{CallFilter: query.CallFilter, Order: "desc"}
	rows, err := c.list(ctx, caller, listing, exportLimit+1)
	if err != nil {
		return models.Download{}, err
	}
	if len(rows) > exportLimit {
		return models.Download{}, problem.Invalid("At most %d calls can be exported at once; narrow the filters", exportLimit)
	}
	calls := make([]models.Call, len(rows))
	for i, row := range rows {
		calls[i] = call(row)
	}
	var body bytes.Buffer
	media := "application/json"
	if query.Format == "csv" {
		media = "text/csv"
		err = table(&body, calls)
	} else {
		err = json.NewEncoder(&body).Encode(models.Calls{Calls: calls})
	}
	if err != nil {
		return models.Download{}, err
	}
	node := cmp.Or(c.scopes.identify(caller).tenant.ID, 1)
	details := map[string]any{"filters": query.CallFilter, "count": len(calls), "format": query.Format}
	err = c.store.Tx(ctx, func(tx pgx.Tx, _ *schemas.Queries) error {
		return iam.Write(ctx, tx, caller, iam.Record{Action: exported, Node: node, Details: details})
	})
	if err != nil {
		return models.Download{}, err
	}
	return models.Download{ContentType: media, Disposition: `attachment; filename="calls.` + query.Format + `"`, Body: body.Bytes()}, nil
}

func table(body *bytes.Buffer, calls []models.Call) error {
	writer := csv.NewWriter(body)
	if err := writer.Write([]string{"id", "created_at", "member_id", "principal_type", "principal_id", "client", "harness", "source", "entrypoint", "method", "skill_uri", "version_id", "paths", "outcome", "reason", "trace_id", "count"}); err != nil {
		return err
	}
	for _, item := range calls {
		paths, _ := json.Marshal(item.Paths)
		record := []string{strconv.FormatInt(item.ID, 10), item.CreatedAt.UTC().Format(time.RFC3339), item.MemberID, item.PrincipalType, item.PrincipalID, item.Client, item.Harness,
			item.Source, item.Entrypoint, item.Method, item.SkillURI, item.VersionID, string(paths), item.Outcome, item.Reason, item.TraceID, strconv.FormatInt(item.Count, 10)}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}
