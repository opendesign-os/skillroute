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

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/packages/go/encoder"
	"github.com/opendesign-os/skillroute/packages/go/lexicon"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/router/internal/clients"
	"github.com/opendesign-os/skillroute/services/router/internal/domain"
	"github.com/opendesign-os/skillroute/services/router/internal/repositories"
	"github.com/opendesign-os/skillroute/services/router/internal/schemas"
)

const (
	cacheSize = 10000
	queueSize = 1000
	batchSize = 1000
)

type Recall struct {
	K       int                `yaml:"k" json:"k"`
	Limit   int                `yaml:"limit" json:"limit"`
	Weights map[string]float64 `yaml:"weights" json:"weights"`
	Timeout time.Duration      `yaml:"timeout" json:"timeout"`
}

type Rerank struct {
	URL         string        `yaml:"url" json:"url"`
	Model       string        `yaml:"model" json:"model"`
	Key         string        `yaml:"key" json:"-"`
	Instruction string        `yaml:"instruction" json:"instruction"`
	Limit       int           `yaml:"limit" json:"limit"`
	First       int           `yaml:"first" json:"first"`
	Timeout     time.Duration `yaml:"timeout" json:"timeout"`
}

type Policy struct {
	Recall      Recall             `yaml:"recall" json:"recall"`
	Rerank      Rerank             `yaml:"rerank" json:"rerank"`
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
			return fmt.Errorf("recall.weights 只能包含 lexicon、grams、dense，不能是 %q", name)
		}
	}
	switch {
	case p.Recall.K < 1 || p.Recall.Limit < 1:
		return errors.New("recall 的 k 和 limit 都要大于 0")
	case p.Rerank.First < 1 || p.Rerank.Limit < p.Rerank.First:
		return errors.New("rerank 的 first 要大于 0，且不大于 limit")
	case p.Cost.Wrong <= 0 || p.Cost.Miss <= 0 || p.Cost.Ask <= 0:
		return errors.New("cost 的 wrong、miss、ask 都要大于 0")
	case p.Select.Cap < 1:
		return errors.New("select.cap 要大于 0")
	case p.Prior.Samples < 1 || p.Prior.Cap < 0 || p.Prior.Cap > 0.5:
		return errors.New("prior.samples 要大于 0，prior.cap 在 0 到 0.5 之间")
	}
	return nil
}

func (p Policy) Version() string {
	data, _ := json.Marshal(p)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])[:12]
}

type Router struct {
	store    *repositories.Store
	index    *lexicon.Index
	encoder  *encoder.Client
	reranker *clients.Reranker
	policy   Policy
	redact   []string
	version  string
	scores   *lru.Cache[string, float64]
	traces   chan record
	catalog  atomic.Int64
	shifts   atomic.Pointer[map[string]float64]
	log      *slog.Logger
}

type record struct {
	trace      schemas.InsertTraceParams
	candidates []schemas.InsertCandidatesParams
}

type routing struct {
	recalled    []string
	task        protocol.Task
	request     string
	hash        string
	terms       []string
	caller      access.Caller
	grants      []access.Grant
	interactive bool
	fallback    string
	timings     map[string]float64
	lap         time.Time
}

func newRouter(o Options) (*Router, error) {
	scores, err := lru.New[string, float64](cacheSize)
	if err != nil {
		return nil, err
	}
	return &Router{
		store: o.Store, index: o.Index, encoder: o.Encoder, reranker: o.Reranker, policy: o.Policy, redact: o.Redact,
		version: o.Policy.Version(), scores: scores, traces: make(chan record, queueSize), log: o.Log,
	}, nil
}

func (r *Router) Catalog() int64 {
	return r.catalog.Load()
}

func (r *Router) Size() int {
	return r.index.Size()
}

func (r *Router) Route(ctx context.Context, caller access.Caller, task protocol.Task, dry bool) (protocol.Trace, error) {
	s, trace, candidates, err := r.run(ctx, caller, task)
	if err == nil && !dry {
		r.enqueue(s, &trace, candidates)
	}
	return trace, err
}

func (r *Router) Replay(ctx context.Context, caller access.Caller, task protocol.Task) (protocol.Trace, []string, error) {
	s, trace, _, err := r.run(ctx, caller, task)
	if err != nil {
		return trace, nil, err
	}
	return trace, s.recalled, nil
}

func (r *Router) run(ctx context.Context, caller access.Caller, task protocol.Task) (*routing, protocol.Trace, []domain.Candidate, error) {
	request := domain.Normalize(task.Request)
	sum := sha256.Sum256([]byte(request))
	s := &routing{
		task: task, request: request, hash: hex.EncodeToString(sum[:]), terms: r.index.Terms(request), caller: caller,
		interactive: task.Interactive == nil || *task.Interactive, timings: map[string]float64{}, lap: time.Now(),
	}
	var err error
	if s.grants, err = grants(ctx, r.store, caller); err != nil {
		return s, protocol.Trace{}, nil, err
	}
	decision, skills, candidates, err := r.explicit(ctx, s)
	if err == nil && decision == "" {
		decision, skills, candidates, err = r.retrieve(ctx, s)
	} else if err == nil {
		for _, c := range candidates {
			s.recalled = append(s.recalled, c.URI)
		}
	}
	if err != nil {
		return s, protocol.Trace{}, nil, err
	}
	return s, r.trace(s, decision, skills, candidates), candidates, nil
}

func (s *routing) stage(name string) {
	now := time.Now()
	s.timings[name] = math.Round(float64(now.Sub(s.lap).Microseconds())/100) / 10
	s.lap = now
}

func (r *Router) explicit(ctx context.Context, s *routing) (string, []domain.Candidate, []domain.Candidate, error) {
	reasons := map[string]string{}
	var uris []string
	for _, uri := range s.task.Explicit {
		reasons[uri] = protocol.Rule
		uris = append(uris, uri)
	}
	for _, uri := range domain.References(s.request) {
		if _, ok := reasons[uri]; !ok {
			reasons[uri] = protocol.Explicit
			uris = append(uris, uri)
		}
	}
	names := domain.Names(s.request)
	if len(uris) == 0 && len(names) == 0 && len(s.terms) <= 2 && len(s.task.Active) > 0 {
		last := s.task.Active[len(s.task.Active)-1]
		reasons[last] = protocol.Continue
		uris = append(uris, last)
	}
	var found []domain.Candidate
	add := func(rows []schemas.StableRow, reason string) {
		for _, row := range rows {
			_, visible := sees(s.caller, s.grants, row.URI, row.Owner, row.Visibility)
			if visible && !slices.ContainsFunc(found, func(c domain.Candidate) bool { return c.URI == row.URI }) {
				found = append(found, domain.Candidate{URI: row.URI, Version: row.VersionID, Reason: cmp.Or(reasons[row.URI], reason), Requires: row.Requires, Ranks: map[string]int{}})
			}
		}
	}
	if len(uris) > 0 {
		rows, err := r.store.Stable(ctx, uris, "")
		if err != nil {
			return "", nil, nil, err
		}
		add(rows, protocol.Explicit)
	}
	for _, name := range names {
		rows, err := r.store.Stable(ctx, nil, name)
		if err != nil {
			return "", nil, nil, err
		}
		before := len(found)
		add(rows, protocol.Explicit)
		if matched := found[before:]; len(matched) > 1 {
			if s.interactive {
				s.stage("filter")
				passages, err := r.passages(ctx, matched)
				r.annotate(s, matched, passages)
				return protocol.Ambiguous, matched, matched, err
			}
			found = found[:before+1]
		}
	}
	s.stage("filter")
	if len(found) == 0 {
		return "", nil, nil, nil
	}
	passages, err := r.passages(ctx, found)
	if err != nil {
		return "", nil, nil, err
	}
	for i := range found {
		found[i].Selected = true
	}
	r.annotate(s, found, passages)
	return protocol.Route, domain.Order(found), found, nil
}

func (r *Router) retrieve(ctx context.Context, s *routing) (string, []domain.Candidate, []domain.Candidate, error) {
	rankings, questions, err := r.recall(ctx, s)
	if err != nil {
		return "", nil, nil, err
	}
	fused := domain.Fuse(rankings, r.policy.Recall.Weights, r.policy.Recall.K)
	for _, c := range fused[:min(len(fused), r.policy.Recall.Limit)] {
		s.recalled = append(s.recalled, c.URI)
	}
	candidates := fused[:min(len(fused), r.policy.Rerank.Limit)]
	for i, c := range candidates {
		d, _ := r.index.Document(c.URI)
		candidates[i].Version, candidates[i].Requires, candidates[i].Question = d.Version, d.Requires, questions[c.URI]
	}
	s.stage("recall")
	if len(candidates) == 0 {
		return protocol.NoRoute, nil, nil, nil
	}
	passages, err := r.passages(ctx, candidates)
	if err != nil {
		return "", nil, nil, err
	}
	similarity := r.similarity(ctx, s, candidates)
	candidates = r.rerank(ctx, s, candidates, passages)
	s.stage("rerank")
	decision, skills := r.decide(s, candidates, similarity())
	r.annotate(s, candidates, passages)
	s.stage("decide")
	return decision, skills, candidates, nil
}

func (r *Router) accept(s *routing) func(lexicon.Document) bool {
	return func(d lexicon.Document) bool {
		if _, visible := sees(s.caller, s.grants, d.URI, d.Owner, d.Visibility); !visible {
			return false
		}
		if s.task.OS != "" && len(d.OS) > 0 && !slices.Contains(d.OS, s.task.OS) {
			return false
		}
		return len(s.task.Commands) == 0 || !slices.ContainsFunc(d.Commands, func(c string) bool { return !slices.Contains(s.task.Commands, c) })
	}
}

func (r *Router) recall(ctx context.Context, s *routing) (map[string][]string, map[string]*string, error) {
	accept, limit := r.accept(s), r.policy.Recall.Limit
	var lexicon, grams []string
	var hits encoder.Results
	var lexical, trigram, dense error
	var wait sync.WaitGroup
	wait.Go(func() { lexicon, lexical = r.index.Lexicon(ctx, s.request, accept, limit) })
	wait.Go(func() { grams, trigram = r.index.Grams(ctx, s.request, accept, limit) })
	if r.encoder != nil {
		wait.Go(func() {
			search, cancel := context.WithTimeout(ctx, r.policy.Recall.Timeout)
			defer cancel()
			hits, dense = r.encoder.Search(search, encoder.Query{Text: s.request, Limit: limit, Filter: r.filter(s)})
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
			r.log.WarnContext(ctx, "向量召回失败，只用关键词召回", "error", dense)
		}
		s.fallback = protocol.Keyword
		return rankings, questions, nil
	}
	for _, hit := range hits.Results {
		if d, ok := r.index.Document(hit.URI); ok && accept(d) {
			rankings[protocol.Dense] = append(rankings[protocol.Dense], hit.URI)
			questions[hit.URI] = hit.Question
		}
	}
	return rankings, questions, nil
}

func (r *Router) filter(s *routing) encoder.Filter {
	filter := encoder.Filter{User: s.caller.User, Orgs: s.caller.Orgs, Prefixes: s.caller.Prefixes(s.grants, access.Read), OS: s.task.OS}
	if len(s.task.Commands) > 0 {
		filter.Commands = s.task.Commands
	}
	return filter
}

func (r *Router) similarity(ctx context.Context, s *routing, candidates []domain.Candidate) func() map[[2]string]float64 {
	if r.encoder == nil || s.fallback == protocol.Keyword || len(candidates) < 2 {
		return func() map[[2]string]float64 { return nil }
	}
	uris := make([]string, len(candidates))
	for i, c := range candidates {
		uris[i] = c.URI
	}
	done := make(chan map[[2]string]float64, 1)
	go func() {
		compare, cancel := context.WithTimeout(ctx, r.policy.Rerank.Timeout)
		defer cancel()
		result, err := r.encoder.Similarity(compare, encoder.Comparison{Text: s.request, URIs: uris})
		if err != nil || len(result.Overlap) != len(uris) {
			r.log.WarnContext(ctx, "残差相似度不可用，只推荐第一名", "error", err)
			done <- nil
			return
		}
		pairs := map[[2]string]float64{}
		for i, row := range result.Overlap {
			for j, value := range row {
				pairs[[2]string{uris[i], uris[j]}] = value
			}
		}
		done <- pairs
	}()
	return func() map[[2]string]float64 { return <-done }
}

func (r *Router) rerank(ctx context.Context, s *routing, candidates []domain.Candidate, passages map[string]schemas.PassagesRow) []domain.Candidate {
	if r.reranker == nil {
		s.fallback = protocol.Rank
		return candidates
	}
	deadline := time.Now().Add(r.policy.Rerank.Timeout)
	scoring, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	first := min(r.policy.Rerank.First, len(candidates))
	if err := r.score(scoring, s, candidates[:first], passages); err != nil {
		r.log.WarnContext(ctx, "重排失败，按召回排名决策", "error", err)
		s.fallback = protocol.Rank
		return candidates
	}
	if first < len(candidates) && !r.settled(s, candidates[:first]) && time.Now().Before(deadline) {
		if err := r.score(scoring, s, candidates[first:], passages); err != nil {
			r.log.WarnContext(ctx, "第二批重排失败，只用第一批", "error", err)
		}
	}
	slices.SortStableFunc(candidates, func(a, b domain.Candidate) int { return cmp.Compare(ranking(b), ranking(a)) })
	return candidates
}

func ranking(c domain.Candidate) float64 {
	if c.Score == nil {
		return math.Inf(-1)
	}
	return *c.Score
}

func (r *Router) settled(s *routing, batch []domain.Candidate) bool {
	if domain.Compound(s.request) {
		return false
	}
	ps := make([]float64, len(batch))
	for i, c := range batch {
		ps[i] = *c.P
	}
	slices.SortFunc(ps, func(a, b float64) int { return cmp.Compare(b, a) })
	second := 0.0
	if len(ps) > 1 {
		second = ps[1]
	}
	return ps[0] >= r.policy.Cost.Confident() && ps[0]-second >= r.policy.Select.Gap
}

func (r *Router) score(ctx context.Context, s *routing, batch []domain.Candidate, passages map[string]schemas.PassagesRow) error {
	key := func(c domain.Candidate) string { return s.hash + "\x00" + c.URI + "\x00" + c.Version }
	var pending []int
	var documents []string
	for i, c := range batch {
		if value, ok := r.scores.Get(key(c)); ok {
			r.set(&batch[i], value)
			continue
		}
		p := passages[c.URI]
		pending = append(pending, i)
		documents = append(documents, domain.Passage(c.URI, p.Description, p.Body))
	}
	if len(pending) == 0 {
		return nil
	}
	values, err := r.reranker.Score(ctx, s.request, documents)
	if err != nil {
		return err
	}
	for k, i := range pending {
		r.scores.Add(key(batch[i]), values[k])
		r.set(&batch[i], values[k])
	}
	return nil
}

func (r *Router) set(c *domain.Candidate, score float64) {
	p := r.policy.Calibration.Probability(score)
	if shifts := r.shifts.Load(); shifts != nil {
		p = domain.Shift(p, (*shifts)[c.URI])
	}
	c.Score, c.P = &score, &p
}

func (r *Router) Learn(ctx context.Context) error {
	since := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, 1-statsDays)
	rows, err := r.store.Totals(ctx, since)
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

func (r *Router) passages(ctx context.Context, candidates []domain.Candidate) (map[string]schemas.PassagesRow, error) {
	uris := make([]string, len(candidates))
	for i, c := range candidates {
		uris[i] = c.URI
	}
	rows, err := r.store.Passages(ctx, uris)
	out := make(map[string]schemas.PassagesRow, len(rows))
	for _, row := range rows {
		out[row.SkillURI] = row
	}
	return out, err
}

func (r *Router) decide(s *routing, candidates []domain.Candidate, pairs map[[2]string]float64) (string, []domain.Candidate) {
	if s.fallback == protocol.Rank {
		switch {
		case domain.Agree(candidates[0]):
			candidates[0].Selected = true
			return protocol.Route, candidates[:1]
		case s.interactive:
			return protocol.Ambiguous, slices.Clone(candidates[:min(3, len(candidates))])
		}
		return protocol.NoRoute, nil
	}
	n := 0
	for n < len(candidates) && candidates[n].P != nil {
		n++
	}
	scored := candidates[:n]
	var overlap [][]float64
	if pairs != nil {
		overlap = make([][]float64, len(scored))
		for i, a := range scored {
			overlap[i] = make([]float64, len(scored))
			for j, b := range scored {
				overlap[i][j] = pairs[[2]string{a.URI, b.URI}]
			}
		}
	}
	decision, chosen, substitutes := domain.Decide(scored, overlap, s.interactive, r.policy.Cost, r.policy.Select)
	for _, i := range substitutes {
		candidates[i].Substitute = true
	}
	picked := make([]domain.Candidate, len(chosen))
	for k, i := range chosen {
		if decision == protocol.Route {
			candidates[i].Selected = true
		}
		picked[k] = candidates[i]
	}
	if decision == protocol.Route {
		return decision, domain.Order(picked)
	}
	return decision, picked
}

func (r *Router) annotate(s *routing, candidates []domain.Candidate, passages map[string]schemas.PassagesRow) {
	for i, c := range candidates {
		p := passages[c.URI]
		candidates[i].Evidence = domain.Evidence(s.terms, []string{p.Description, p.Triggers, p.Headings, p.Summary}, r.index.Terms)
	}
}

func (r *Router) trace(s *routing, decision string, skills, candidates []domain.Candidate) protocol.Trace {
	latest := map[string]domain.Candidate{}
	for _, c := range candidates {
		latest[c.URI] = c
	}
	trace := protocol.Trace{Decision: decision, Skills: make([]protocol.Candidate, len(skills)), Candidates: make([]protocol.Candidate, len(candidates)), Timings: s.timings, Config: r.version, Catalog: r.Catalog()}
	for i, c := range skills {
		trace.Skills[i] = candidate(latest[c.URI])
	}
	for i, c := range candidates {
		trace.Candidates[i] = candidate(c)
	}
	if s.fallback != "" {
		trace.Fallback = &s.fallback
	}
	return trace
}

func candidate(c domain.Candidate) protocol.Candidate {
	return protocol.Candidate{
		URI: c.URI, Version: c.Version, Reason: c.Reason, Ranks: c.Ranks, Fused: c.Fused, Score: c.Score, P: c.P,
		Requires: c.Requires, Question: c.Question, Evidence: c.Evidence, Selected: c.Selected, Substitute: c.Substitute,
	}
}

func (r *Router) enqueue(s *routing, trace *protocol.Trace, candidates []domain.Candidate) {
	id := uuid.Must(uuid.NewV7()).String()
	trace.ID = &id
	request, kept := s.request, s.task
	if slices.ContainsFunc(s.caller.Orgs, func(org string) bool { return slices.Contains(r.redact, org) }) {
		request, kept.Request = strings.Join(s.terms, " "), "sha256:"+s.hash
	}
	task, _ := json.Marshal(kept)
	timings, _ := json.Marshal(s.timings)
	rec := record{trace: schemas.InsertTraceParams{
		ID: id, Caller: s.caller.User, Request: request, Context: task, Decision: trace.Decision,
		Fallback: trace.Fallback, Timings: timings, Config: trace.Config, Catalog: trace.Catalog,
	}}
	if s.task.Harness != "" {
		rec.trace.Harness = &s.task.Harness
	}
	for i, c := range candidates {
		ranks, _ := json.Marshal(c.Ranks)
		rec.candidates = append(rec.candidates, schemas.InsertCandidatesParams{
			TraceID: id, Position: int32(i), SkillURI: c.URI, VersionID: c.Version, Reason: c.Reason, Ranks: ranks,
			Fused: float32(c.Fused), Score: narrow(c.Score), P: narrow(c.P), Selected: c.Selected,
		})
	}
	select {
	case r.traces <- rec:
	default:
		r.log.Warn("路由记录队列已满，丢弃一条记录", "trace", id)
	}
}

func narrow(v *float64) *float32 {
	if v == nil {
		return nil
	}
	f := float32(*v)
	return &f
}

func (r *Router) Run(ctx context.Context) {
	for {
		select {
		case rec := <-r.traces:
			r.write(ctx, rec)
		case <-ctx.Done():
			for {
				select {
				case rec := <-r.traces:
					r.write(ctx, rec)
				default:
					return
				}
			}
		}
	}
}

func (r *Router) write(ctx context.Context, rec record) {
	writing, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := r.store.Record(writing, rec.trace, rec.candidates); err != nil {
		r.log.Error("写入路由记录失败", "trace", rec.trace.ID, "error", err)
	}
}

func (r *Router) Feedback(ctx context.Context, o protocol.Outcome) error {
	if _, _, err := skill.Split(o.URI); err != nil {
		return invalid("%v", err)
	}
	return r.store.InsertOutcome(ctx, schemas.InsertOutcomeParams{TraceID: o.Trace, SkillURI: o.URI, Used: o.Used, Helpful: o.Helpful, Source: o.Source})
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
	if err := r.index.Apply(documents(rows), nil); err != nil {
		return err
	}
	r.catalog.Store(catalog)
	return nil
}

func (r *Router) Sync(ctx context.Context) error {
	for {
		changes, err := r.store.Changes(ctx, r.catalog.Load(), batchSize)
		if err != nil || len(changes) == 0 {
			return err
		}
		var uris []string
		for _, c := range changes {
			if c.SkillURI != nil && !slices.Contains(uris, *c.SkillURI) {
				uris = append(uris, *c.SkillURI)
			}
		}
		if len(uris) > 0 {
			rows, err := r.store.Documents(ctx, uris)
			if err != nil {
				return err
			}
			put := documents(rows)
			remove := slices.DeleteFunc(slices.Clone(uris), func(uri string) bool {
				return slices.ContainsFunc(put, func(d lexicon.Document) bool { return d.URI == uri })
			})
			if err := r.index.Apply(put, remove); err != nil {
				return err
			}
		}
		r.catalog.Store(changes[len(changes)-1].ID)
		if len(changes) < batchSize {
			return nil
		}
	}
}

func documents(rows []schemas.DocumentsRow) []lexicon.Document {
	out := make([]lexicon.Document, len(rows))
	for i, row := range rows {
		out[i] = lexicon.Document{
			URI: row.SkillURI, Version: row.VersionID, Owner: row.Owner, Visibility: row.Visibility, Description: row.Description,
			Headings: row.Headings, Triggers: row.Triggers, Summary: row.Summary, Tags: row.Tags, Questions: row.Questions,
			Requires: row.Requires, OS: row.OS, Commands: row.Commands,
		}
	}
	return out
}
