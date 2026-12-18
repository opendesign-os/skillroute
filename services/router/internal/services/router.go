package services

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	lru "github.com/hashicorp/golang-lru/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/iam"
	"github.com/opendesign-os/skillroute/packages/go/lexicon"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/packages/go/telemetry"
	"github.com/opendesign-os/skillroute/services/router/internal/clients"
	"github.com/opendesign-os/skillroute/services/router/internal/domain"
	"github.com/opendesign-os/skillroute/services/router/internal/repositories"
	"github.com/opendesign-os/skillroute/services/router/internal/schemas"
)

const (
	cacheSize       = 10000
	traceQueue      = 1000
	changeBatch     = 1000
	choiceWindow    = time.Hour
	instrumentation = "github.com/opendesign-os/skillroute/services/router/internal/services"
)

var (
	tracer = otel.Tracer(instrumentation)
	meter  = otel.Meter(instrumentation)
)

type Recall struct {
	K       int                `yaml:"k" json:"k"`
	Limit   int                `yaml:"limit" json:"limit"`
	Weights map[string]float64 `yaml:"weights" json:"weights"`
	Timeout time.Duration      `yaml:"timeout" json:"timeout"`
}

type Rerank struct {
	clients.Options `yaml:",inline"`
	Limit           int           `yaml:"limit" json:"limit"`
	First           int           `yaml:"first" json:"first"`
	Timeout         time.Duration `yaml:"timeout" json:"timeout"`
}

type Policy struct {
	Recall      Recall             `yaml:"recall" json:"recall"`
	Rerank      Rerank             `yaml:"rerank" json:"rerank" envPrefix:"RERANK_"`
	Calibration domain.Calibration `yaml:"calibration" json:"calibration"`
	Cost        domain.Cost        `yaml:"cost" json:"cost"`
	Select      domain.Selection   `yaml:"select" json:"select"`
	Prior       domain.Prior       `yaml:"prior" json:"prior"`
}

func Defaults() Policy {
	return Policy{
		Recall:      Recall{K: 60, Limit: 50, Weights: map[string]float64{protocol.Lexicon: 1, protocol.Grams: 0.5, protocol.Dense: 1}, Timeout: 300 * time.Millisecond},
		Rerank:      Rerank{Limit: 20, First: 5, Timeout: 400 * time.Millisecond},
		Calibration: domain.Calibration{A: 1},
		Cost:        domain.Cost{Wrong: 1, Miss: 0.5, Ask: 0.2},
		Select:      domain.Selection{Cap: 3, Add: 0.5, Penalty: 0.5, Alike: 0.85, Gap: 0.1},
		Prior:       domain.Prior{Samples: 30, Cap: 0.05},
	}
}

func (p Policy) Check() error {
	for name := range p.Recall.Weights {
		if !slices.Contains([]string{protocol.Lexicon, protocol.Grams, protocol.Dense}, name) {
			return fmt.Errorf("recall.weights accepts only lexicon, grams and dense, not %q", name)
		}
	}
	switch {
	case p.Recall.K < 1 || p.Recall.Limit < 1:
		return errors.New("recall.k and recall.limit must be greater than 0")
	case p.Rerank.First < 1 || p.Rerank.Limit < p.Rerank.First:
		return errors.New("rerank.first must be greater than 0 and at most rerank.limit")
	case p.Cost.Wrong <= 0 || p.Cost.Miss <= 0 || p.Cost.Ask <= 0:
		return errors.New("cost.wrong, cost.miss and cost.ask must be greater than 0")
	case p.Select.Cap < 1:
		return errors.New("select.cap must be greater than 0")
	case p.Prior.Samples < 1 || p.Prior.Cap < 0 || p.Prior.Cap > 0.5:
		return errors.New("prior.samples must be greater than 0 and prior.cap between 0 and 0.5")
	}
	return nil
}

func (p Policy) Version() string {
	data, _ := json.Marshal(p)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])[:12]
}

type Router struct {
	store     *repositories.Store
	index     *lexicon.Index
	encoder   *encoder.ClientWithResponses
	reranker  *clients.Reranker
	policy    Policy
	redact    []string
	version   string
	scores    *lru.Cache[string, float64]
	traces    chan record
	seal      domain.Seal
	retention time.Duration
	catalog   *atomic.Int64
	scopes    *scopes
	calls     *Calls
	shifts    atomic.Pointer[domain.Shifts]
	routes    metric.Float64Histogram
	stages    metric.Float64Histogram
	log       *slog.Logger
}

type record struct {
	trace      schemas.InsertTraceParams
	candidates []schemas.InsertCandidatesParams
}

type result struct {
	decision   string
	skills     []domain.Candidate
	candidates []domain.Candidate
}

type routing struct {
	recalled    []string
	task        protocol.Task
	request     string
	digest      string
	terms       []string
	scope       *scope
	interactive bool
	fallback    string
	timings     map[string]float64
	lap         time.Time
}

func newRouter(options Options, catalog *atomic.Int64, scopes *scopes, calls *Calls) (*Router, error) {
	scores, err := lru.New[string, float64](cacheSize)
	if err != nil {
		return nil, err
	}
	router := &Router{
		store: options.Store, index: options.Index, encoder: options.Encoder, reranker: options.Reranker, policy: options.Policy, redact: options.Redact,
		version: options.Policy.Version(), scores: scores, traces: make(chan record, traceQueue), seal: domain.NewSeal(options.Secret), retention: options.Retention,
		catalog: catalog, scopes: scopes, calls: calls, log: options.Log,
	}
	if router.routes, err = meter.Float64Histogram("skillroute.route.duration", metric.WithUnit("s"), metric.WithDescription("Duration of a routing request by decision and fallback reason")); err != nil {
		return nil, err
	}
	if router.stages, err = meter.Float64Histogram("skillroute.route.stage.duration", metric.WithUnit("s"), metric.WithDescription("Duration of each routing stage")); err != nil {
		return nil, err
	}
	_, err = meter.Int64ObservableGauge("skillroute.index.lag", metric.WithUnit("{event}"), metric.WithDescription("Events the local index lags behind the event stream"),
		metric.WithInt64Callback(func(ctx context.Context, observer metric.Int64Observer) error {
			latest, err := router.store.Catalog(ctx)
			if err == nil {
				observer.Observe(latest - router.catalog.Load())
			}
			return err
		}))
	return router, err
}

func (r *Router) Catalog() int64 {
	return r.catalog.Load()
}

func (r *Router) Size() int {
	return r.index.Size()
}

func (r *Router) Route(ctx context.Context, caller iam.Caller, task protocol.Task) (protocol.Trace, error) {
	call := domain.Call{Method: protocol.Route}
	found, err := r.scopes.view(ctx, caller)
	if err != nil {
		r.calls.fail(ctx, caller, call, err)
		return protocol.Trace{}, err
	}
	state, out, err := r.run(ctx, found, task)
	if err != nil {
		r.calls.fail(ctx, caller, call, err)
		return protocol.Trace{}, err
	}
	trace := r.trace(state, out)
	r.enqueue(ctx, state, &trace, out.candidates)
	call.Trace, call.Outcome = *trace.ID, domain.OK
	handle := r.seal.Sign(*trace.ID, principal(caller))
	trace.ID = &handle
	r.calls.record(ctx, found, call, 0)
	return trace, nil
}

func principal(caller iam.Caller) string {
	reference := caller.Principal()
	return reference.Type + ":" + reference.ID
}

func (r *Router) Replay(ctx context.Context, caller iam.Caller, task protocol.Task) (protocol.Trace, error) {
	found, err := r.scopes.view(ctx, caller)
	if err != nil {
		return protocol.Trace{}, err
	}
	trace, _, err := r.replay(ctx, found, task)
	return trace, err
}

func (r *Router) replay(ctx context.Context, found *scope, task protocol.Task) (protocol.Trace, []string, error) {
	state, out, err := r.run(ctx, found, task)
	if err != nil {
		return protocol.Trace{}, nil, err
	}
	return r.trace(state, out), state.recalled, nil
}

func (r *Router) run(ctx context.Context, found *scope, task protocol.Task) (*routing, result, error) {
	request := domain.Normalize(task.Request)
	start := time.Now()
	state := &routing{
		task: task, request: request, digest: skill.Digest([]byte(request)), terms: r.index.Terms(request), scope: found,
		interactive: task.Interactive == nil || *task.Interactive, timings: map[string]float64{}, lap: start,
	}
	var out result
	err := r.stage(ctx, state, "filter", func(ctx context.Context) error {
		var err error
		out, err = r.match(ctx, state)
		return err
	})
	if err != nil {
		return state, result{}, err
	}
	if len(out.candidates) == 0 {
		out, err = r.retrieve(ctx, state)
	} else {
		state.recalled = domain.URIs(out.candidates)
		err = r.describe(ctx, state, out.candidates)
	}
	if err != nil {
		return state, result{}, err
	}
	r.routes.Record(ctx, time.Since(start).Seconds(), metric.WithAttributes(attribute.String("skillroute.route.decision", out.decision), attribute.String("skillroute.route.fallback", cmp.Or(state.fallback, "none"))))
	return state, out, nil
}

func (r *Router) stage(ctx context.Context, state *routing, name string, run func(context.Context) error) error {
	ctx, span := tracer.Start(ctx, "route "+name, trace.WithTimestamp(state.lap))
	err := run(ctx)
	now := time.Now()
	elapsed := now.Sub(state.lap)
	state.timings[name] = math.Round(float64(elapsed.Microseconds())/100) / 10
	state.lap = now
	r.stages.Record(ctx, elapsed.Seconds(), metric.WithAttributes(attribute.String("skillroute.route.stage", name)))
	telemetry.End(span, err, trace.WithTimestamp(now))
	return err
}

func (r *Router) match(ctx context.Context, state *routing) (result, error) {
	reasons := map[string]string{}
	var uris []string
	for _, uri := range state.task.Explicit {
		uri = state.scope.canonical(uri)
		reasons[uri] = protocol.Rule
		uris = append(uris, uri)
	}
	for _, uri := range domain.References(state.request) {
		uri = state.scope.canonical(uri)
		if _, ok := reasons[uri]; !ok {
			reasons[uri] = protocol.Explicit
			uris = append(uris, uri)
		}
	}
	names := domain.Names(state.request)
	if len(uris) == 0 && len(names) == 0 && len(state.terms) <= 2 && len(state.task.Active) > 0 {
		last := state.scope.canonical(state.task.Active[len(state.task.Active)-1])
		reasons[last] = protocol.Continue
		uris = append(uris, last)
	}
	var found []domain.Candidate
	add := func(rows []schemas.StableRow) {
		for _, row := range rows {
			usable := state.scope.judge(row.ID, row.URI, row.NodeID, row.Visibility) == ""
			if usable && !slices.ContainsFunc(found, func(candidate domain.Candidate) bool { return candidate.URI == row.URI }) {
				found = append(found, domain.Candidate{URI: row.URI, Version: row.VersionID, Reason: cmp.Or(reasons[row.URI], protocol.Explicit), Requires: row.Requires, Ranks: map[string]int{}})
			}
		}
	}
	if len(uris) > 0 {
		rows, err := r.store.Stable(ctx, schemas.StableParams{URIs: uris})
		if err != nil {
			return result{}, err
		}
		add(rows)
	}
	for _, name := range names {
		rows, err := r.store.Stable(ctx, schemas.StableParams{Name: name})
		if err != nil {
			return result{}, err
		}
		before := len(found)
		add(rows)
		if matched := found[before:]; len(matched) > 1 {
			if state.interactive {
				return result{decision: protocol.Ambiguous, skills: matched, candidates: matched}, nil
			}
			found = found[:before+1]
		}
	}
	for i := range found {
		found[i].Selected = true
	}
	return result{decision: protocol.Route, skills: domain.Order(found), candidates: found}, nil
}

func (r *Router) describe(ctx context.Context, state *routing, candidates []domain.Candidate) error {
	passages, err := r.passages(ctx, candidates)
	if err != nil {
		return err
	}
	r.annotate(state, candidates, passages)
	return nil
}

func (r *Router) retrieve(ctx context.Context, state *routing) (result, error) {
	var candidates []domain.Candidate
	err := r.stage(ctx, state, "recall", func(ctx context.Context) error {
		rankings, questions, err := r.recall(ctx, state)
		if err != nil {
			return err
		}
		fused := domain.Fuse(rankings, r.policy.Recall.Weights, r.policy.Recall.K)
		state.recalled = domain.URIs(fused[:min(len(fused), r.policy.Recall.Limit)])
		candidates = fused[:min(len(fused), r.policy.Rerank.Limit)]
		for i, candidate := range candidates {
			document, _ := r.index.Document(candidate.URI)
			candidates[i].Version, candidates[i].Requires, candidates[i].Question = document.Version, document.Requires, questions[candidate.URI]
		}
		return nil
	})
	if err != nil {
		return result{}, err
	}
	if len(candidates) == 0 {
		return result{decision: protocol.NoRoute}, nil
	}
	var passages map[string]domain.Passage
	var similarity func() map[[2]string]float64
	err = r.stage(ctx, state, "rerank", func(ctx context.Context) error {
		var err error
		if passages, err = r.passages(ctx, candidates); err != nil {
			return err
		}
		similarity = r.similarity(ctx, state, candidates)
		candidates = r.rerank(ctx, state, candidates, passages)
		return nil
	})
	if err != nil {
		return result{}, err
	}
	var out result
	err = r.stage(ctx, state, "decide", func(context.Context) error {
		out = r.decide(state, candidates, similarity())
		r.annotate(state, candidates, passages)
		return nil
	})
	return out, err
}

func (r *Router) accept(state *routing) func(lexicon.Document) bool {
	return func(document lexicon.Document) bool {
		if !state.scope.usable(document) {
			return false
		}
		if state.task.OS != "" && len(document.OS) > 0 && !slices.Contains(document.OS, state.task.OS) {
			return false
		}
		return state.task.Commands == nil || !slices.ContainsFunc(document.Commands, func(command string) bool { return !slices.Contains(state.task.Commands, command) })
	}
}

func (r *Router) recall(ctx context.Context, state *routing) (map[string][]string, map[string]*string, error) {
	accept, limit := r.accept(state), r.policy.Recall.Limit
	var lexicon, grams []string
	var hits encoder.Results
	var lexical, trigram, dense error
	var wait sync.WaitGroup
	wait.Go(func() { lexicon, lexical = r.index.Lexicon(ctx, state.request, accept, limit) })
	wait.Go(func() { grams, trigram = r.index.Grams(ctx, state.request, accept, limit) })
	if r.encoder != nil {
		wait.Go(func() {
			search, cancel := context.WithTimeout(ctx, r.policy.Recall.Timeout)
			defer cancel()
			response, err := r.encoder.SearchWithResponse(search, encoder.Query{Text: state.request, Limit: new(int64(limit)), Filter: new(state.scope.filter(state.task))})
			switch {
			case err != nil:
				dense = err
			case response.JSON200 == nil:
				dense = errors.New("the encoder returned no JSON body")
			default:
				hits = *response.JSON200
			}
		})
	}
	wait.Wait()
	if err := errors.Join(lexical, trigram); err != nil {
		return nil, nil, err
	}
	rankings := map[string][]string{protocol.Lexicon: lexicon, protocol.Grams: grams}
	questions := map[string]*string{}
	if r.encoder == nil || dense != nil {
		if dense != nil {
			r.log.WarnContext(ctx, "dense recall failed, using keyword recall only", "error", dense)
		}
		state.fallback = protocol.Keyword
		return rankings, questions, nil
	}
	for _, hit := range hits.Results {
		if document, ok := r.index.Document(hit.URI); ok && accept(document) {
			rankings[protocol.Dense] = append(rankings[protocol.Dense], hit.URI)
			questions[hit.URI] = hit.Question
		}
	}
	return rankings, questions, nil
}

func (r *Router) similarity(ctx context.Context, state *routing, candidates []domain.Candidate) func() map[[2]string]float64 {
	if r.encoder == nil || state.fallback == protocol.Keyword || len(candidates) < 2 {
		return func() map[[2]string]float64 { return nil }
	}
	uris := domain.URIs(candidates)
	done := make(chan map[[2]string]float64, 1)
	go func() {
		compare, cancel := context.WithTimeout(ctx, r.policy.Rerank.Timeout)
		defer cancel()
		response, err := r.encoder.CompareSkillsWithResponse(compare, encoder.Comparison{Text: state.request, URIs: uris})
		if err != nil || response.JSON200 == nil || len(response.JSON200.Overlap) != len(uris) {
			r.log.WarnContext(ctx, "residual similarity unavailable, recommending the top candidate only", "error", err)
			done <- nil
			return
		}
		pairs := map[[2]string]float64{}
		for i, row := range response.JSON200.Overlap {
			for j, value := range row {
				pairs[[2]string{uris[i], uris[j]}] = value
			}
		}
		done <- pairs
	}()
	return func() map[[2]string]float64 { return <-done }
}

func (r *Router) rerank(ctx context.Context, state *routing, candidates []domain.Candidate, passages map[string]domain.Passage) []domain.Candidate {
	if r.reranker == nil {
		state.fallback = protocol.Rank
		return candidates
	}
	deadline := time.Now().Add(r.policy.Rerank.Timeout)
	scoring, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	first := min(r.policy.Rerank.First, len(candidates))
	if err := r.score(scoring, state, candidates[:first], passages); err != nil {
		r.log.WarnContext(ctx, "rerank failed, deciding by recall rank", "error", err)
		state.fallback = protocol.Rank
		return candidates
	}
	if first < len(candidates) && !r.settled(state, candidates[:first]) && time.Now().Before(deadline) {
		if err := r.score(scoring, state, candidates[first:], passages); err != nil {
			r.log.WarnContext(ctx, "second rerank batch failed, using the first batch only", "error", err)
		}
	}
	slices.SortStableFunc(candidates, func(left, right domain.Candidate) int { return cmp.Compare(ranking(right), ranking(left)) })
	return candidates
}

func ranking(candidate domain.Candidate) float64 {
	if candidate.Score == nil {
		return math.Inf(-1)
	}
	return *candidate.Score
}

func (r *Router) settled(state *routing, batch []domain.Candidate) bool {
	if domain.Compound(state.request) {
		return false
	}
	probabilities := make([]float64, len(batch))
	for i, candidate := range batch {
		probabilities[i] = *candidate.Probability
	}
	slices.SortFunc(probabilities, func(left, right float64) int { return cmp.Compare(right, left) })
	second := 0.0
	if len(probabilities) > 1 {
		second = probabilities[1]
	}
	return probabilities[0] >= r.policy.Cost.Confident() && probabilities[0]-second >= r.policy.Select.Gap
}

func (r *Router) score(ctx context.Context, state *routing, batch []domain.Candidate, passages map[string]domain.Passage) error {
	key := func(candidate domain.Candidate) string {
		return state.digest + "\x00" + candidate.URI + "\x00" + candidate.Version
	}
	var pending []int
	var documents []string
	for i, candidate := range batch {
		if value, ok := r.scores.Get(key(candidate)); ok {
			r.set(&batch[i], value)
			continue
		}
		pending = append(pending, i)
		documents = append(documents, passages[candidate.URI].Document())
	}
	if len(pending) == 0 {
		return nil
	}
	values, err := r.reranker.Score(ctx, state.request, documents)
	if err != nil {
		return err
	}
	for j, i := range pending {
		r.scores.Add(key(batch[i]), values[j])
		r.set(&batch[i], values[j])
	}
	return nil
}

func (r *Router) set(candidate *domain.Candidate, score float64) {
	probability := r.policy.Calibration.Probability(score)
	if shifts := r.shifts.Load(); shifts != nil {
		probability = shifts.Apply(candidate.URI, probability)
	}
	candidate.Score, candidate.Probability = &score, &probability
}

func (r *Router) Learn(ctx context.Context) error {
	rows, err := r.store.Totals(ctx, since())
	if err != nil {
		return err
	}
	usage := make([]domain.Usage, len(rows))
	for i, row := range rows {
		usage[i] = domain.Usage(row)
	}
	shifts := r.policy.Prior.Shifts(usage)
	r.shifts.Store(&shifts)
	return nil
}

func (r *Router) passages(ctx context.Context, candidates []domain.Candidate) (map[string]domain.Passage, error) {
	rows, err := r.store.Passages(ctx, domain.URIs(candidates))
	out := make(map[string]domain.Passage, len(candidates))
	for _, candidate := range candidates {
		out[candidate.URI] = domain.Passage{URI: candidate.URI}
	}
	for _, row := range rows {
		out[row.SkillURI] = domain.Passage{URI: row.SkillURI, Description: row.Description, Headings: row.Headings, Triggers: row.Triggers, Summary: row.Summary, Body: row.Body}
	}
	return out, err
}

func (r *Router) decide(state *routing, candidates []domain.Candidate, pairs map[[2]string]float64) result {
	if state.fallback == protocol.Rank {
		switch {
		case domain.Agree(candidates[0]):
			candidates[0].Selected = true
			return result{decision: protocol.Route, skills: candidates[:1], candidates: candidates}
		case state.interactive:
			return result{decision: protocol.Ambiguous, skills: slices.Clone(candidates[:min(3, len(candidates))]), candidates: candidates}
		}
		return result{decision: protocol.NoRoute, candidates: candidates}
	}
	count := 0
	for count < len(candidates) && candidates[count].Probability != nil {
		count++
	}
	scored := candidates[:count]
	var overlap [][]float64
	if pairs != nil {
		overlap = make([][]float64, len(scored))
		for i, left := range scored {
			overlap[i] = make([]float64, len(scored))
			for j, right := range scored {
				overlap[i][j] = pairs[[2]string{left.URI, right.URI}]
			}
		}
	}
	decision, chosen, substitutes := domain.Decide(domain.Choice{Candidates: scored, Overlap: overlap, Interactive: state.interactive, Cost: r.policy.Cost, Selection: r.policy.Select})
	for _, i := range substitutes {
		candidates[i].Substitute = true
	}
	picked := make([]domain.Candidate, len(chosen))
	for j, i := range chosen {
		if decision == protocol.Route {
			candidates[i].Selected = true
		}
		picked[j] = candidates[i]
	}
	if decision == protocol.Route {
		picked = domain.Order(picked)
	}
	return result{decision: decision, skills: picked, candidates: candidates}
}

func (r *Router) annotate(state *routing, candidates []domain.Candidate, passages map[string]domain.Passage) {
	for i, candidate := range candidates {
		candidates[i].Evidence = passages[candidate.URI].Evidence(state.terms, r.index.Terms)
	}
}

func (r *Router) trace(state *routing, out result) protocol.Trace {
	skills, candidates := out.skills, out.candidates
	latest := map[string]domain.Candidate{}
	for _, candidate := range candidates {
		latest[candidate.URI] = candidate
	}
	trace := protocol.Trace{Decision: out.decision, Skills: make([]protocol.Candidate, len(skills)), Candidates: make([]protocol.Candidate, len(candidates)), Timings: state.timings, Config: r.version, Catalog: r.Catalog()}
	for i, chosen := range skills {
		trace.Skills[i] = candidate(latest[chosen.URI])
	}
	for i, item := range candidates {
		trace.Candidates[i] = candidate(item)
	}
	if state.fallback != "" {
		trace.Fallback = &state.fallback
	}
	return trace
}

func candidate(candidate domain.Candidate) protocol.Candidate {
	return protocol.Candidate{
		URI: candidate.URI, Version: candidate.Version, Reason: candidate.Reason, Ranks: candidate.Ranks, Fused: candidate.Fused, Score: candidate.Score, Probability: candidate.Probability,
		Requires: candidate.Requires, Question: candidate.Question, Evidence: candidate.Evidence, Selected: candidate.Selected, Substitute: candidate.Substitute,
	}
}

func (r *Router) enqueue(ctx context.Context, state *routing, trace *protocol.Trace, candidates []domain.Candidate) {
	id := uuid.Must(uuid.NewV7()).String()
	trace.ID = &id
	label(ctx, id)
	request, kept := state.request, state.task
	if state.scope.tenant.ID != 0 && slices.Contains(r.redact, state.scope.tenant.Slug) {
		request, kept.Request = strings.Join(state.terms, " "), state.digest
	}
	task, _ := json.Marshal(kept)
	timings, _ := json.Marshal(state.timings)
	entry := record{trace: schemas.InsertTraceParams{
		ID: id, Request: request, Context: task, Decision: trace.Decision, Fallback: trace.Fallback, Timings: timings, Config: trace.Config, Catalog: trace.Catalog,
	}}
	for i, candidate := range candidates {
		ranks, _ := json.Marshal(candidate.Ranks)
		entry.candidates = append(entry.candidates, schemas.InsertCandidatesParams{
			TraceID: id, Position: int32(i), SkillURI: candidate.URI, VersionID: candidate.Version, Reason: candidate.Reason, Ranks: ranks,
			Fused: float32(candidate.Fused), Score: narrow(candidate.Score), Probability: narrow(candidate.Probability), Selected: candidate.Selected,
		})
	}
	select {
	case r.traces <- entry:
	default:
		r.log.WarnContext(ctx, "route record queue full, dropping record", "trace", id)
	}
}

func label(ctx context.Context, id string) {
	trace.SpanFromContext(ctx).SetAttributes(attribute.String("skillroute.trace.id", id))
}

func narrow(value *float64) *float32 {
	if value == nil {
		return nil
	}
	narrowed := float32(*value)
	return &narrowed
}

func (r *Router) Run(ctx context.Context) {
	for {
		select {
		case entry := <-r.traces:
			r.write(ctx, entry)
		case <-ctx.Done():
			for {
				select {
				case entry := <-r.traces:
					r.write(ctx, entry)
				default:
					return
				}
			}
		}
	}
}

func (r *Router) write(ctx context.Context, entry record) {
	writing, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := r.store.Record(writing, entry.trace, entry.candidates); err != nil {
		r.log.Error("failed to write route record", "trace", entry.trace.ID, "error", err)
	}
}

func (r *Router) Feedback(ctx context.Context, caller iam.Caller, outcome protocol.Outcome) error {
	call := domain.Call{Method: protocol.Feedback}
	if _, _, err := skill.Split(outcome.URI); err != nil {
		return problem.Invalid("%v", err)
	}
	found, err := r.scopes.view(ctx, caller)
	if err != nil {
		r.calls.fail(ctx, caller, call, err)
		return err
	}
	id, issued, ok := r.seal.Open(outcome.Trace, principal(caller))
	age := time.Since(issued)
	if !ok || age > r.retention || outcome.Source == protocol.Choice && age > choiceWindow {
		call.Outcome, call.Reason = domain.NotFound, domain.Missing
		r.calls.record(ctx, found, call, 0)
		return problem.NotFound("Trace not found or expired: call route again")
	}
	call.Trace, outcome.Trace = id, id
	call.Skill = found.canonical(outcome.URI)
	rows, err := r.store.Skills(ctx, []string{call.Skill})
	if err != nil {
		r.calls.fail(ctx, caller, call, err)
		return err
	}
	call.Outcome, call.Reason = domain.NotFound, domain.Missing
	if len(rows) == 1 {
		call.Reason = found.judge(rows[0].ID, rows[0].URI, rows[0].NodeID, rows[0].Visibility)
	}
	if call.Reason != "" {
		r.calls.record(ctx, found, call, 0)
		return problem.NotFound("%s not found", outcome.URI)
	}
	if err := r.store.InsertOutcome(ctx, schemas.InsertOutcomeParams{TraceID: outcome.Trace, SkillURI: call.Skill, Used: outcome.Used, Helpful: outcome.Helpful, Source: outcome.Source}); err != nil {
		r.calls.fail(ctx, caller, call, err)
		return err
	}
	call.Outcome = domain.OK
	r.calls.record(ctx, found, call, rows[0].NodeID)
	return nil
}

func (r *Router) Build(ctx context.Context) error {
	catalog, err := r.store.Catalog(ctx)
	if err != nil {
		return err
	}
	rows, err := r.store.Documents(ctx, []string{})
	if err != nil {
		return err
	}
	if err := r.index.Apply(ctx, documents(rows), nil); err != nil {
		return err
	}
	r.catalog.Store(catalog)
	return nil
}

func (r *Router) Sync(ctx context.Context) error {
	for {
		changes, err := r.store.Changes(ctx, schemas.ChangesParams{After: r.catalog.Load(), Count: changeBatch})
		if err != nil || len(changes) == 0 {
			return err
		}
		var uris []string
		for _, change := range changes {
			for _, uri := range []string{deref(change.SkillURI), change.Origin} {
				if uri != "" && !slices.Contains(uris, uri) {
					uris = append(uris, uri)
				}
			}
		}
		if len(uris) > 0 {
			rows, err := r.store.Documents(ctx, uris)
			if err != nil {
				return err
			}
			put := documents(rows)
			remove := slices.DeleteFunc(slices.Clone(uris), func(uri string) bool {
				return slices.ContainsFunc(put, func(document lexicon.Document) bool { return document.URI == uri })
			})
			if err := r.index.Apply(ctx, put, remove); err != nil {
				return err
			}
		}
		r.catalog.Store(changes[len(changes)-1].ID)
		if len(changes) < changeBatch {
			return nil
		}
	}
}

func documents(rows []schemas.DocumentsRow) []lexicon.Document {
	out := make([]lexicon.Document, len(rows))
	for i, row := range rows {
		out[i] = lexicon.Document{
			ID: row.ID, URI: row.URI, Node: row.NodeID, Owner: row.Owner, Visibility: row.Visibility, Listed: row.Listed, Version: row.VersionID, Description: row.Description,
			Headings: row.Headings, Triggers: row.Triggers, Summary: row.Summary, Tags: row.Tags, Questions: row.Questions,
			Requires: row.Requires, OS: row.OS, Commands: row.Commands,
		}
	}
	return out
}
