package services

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/opendesign-os/skillroute/clients/edge/internal/clients"
	"github.com/opendesign-os/skillroute/clients/edge/internal/clients/router"
	"github.com/opendesign-os/skillroute/clients/edge/internal/domain"
	"github.com/opendesign-os/skillroute/clients/edge/internal/repositories"
	"github.com/opendesign-os/skillroute/packages/go/adapter"
	"github.com/opendesign-os/skillroute/packages/go/ingest"
	"github.com/opendesign-os/skillroute/packages/go/lexicon"
	"github.com/opendesign-os/skillroute/packages/go/problem"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

const (
	probePeriod = 10 * time.Minute
	reportLimit = 10000
	reportBatch = 1000
)

type EdgeOptions struct {
	Remote      *router.Router
	Publisher   *ingest.Publisher
	Cache       *repositories.Cache
	Rules       domain.Rules
	Platform    string
	Interactive bool
	Log         *slog.Logger
}

type Edge struct {
	remote      *router.Router
	publisher   *ingest.Publisher
	cache       *repositories.Cache
	rules       domain.Rules
	platform    string
	interactive bool
	log         *slog.Logger

	mutex    sync.Mutex
	roots    map[string]bool
	commands []string
	probed   time.Time
	index    *lexicon.Index
	indexed  []string
	pending  []pending
}

type pending struct {
	product string
	report  protocol.Report
}

func NewEdge(options EdgeOptions) *Edge {
	return &Edge{remote: options.Remote, publisher: options.Publisher, cache: options.Cache, rules: options.Rules, platform: options.Platform, interactive: options.Interactive, log: options.Log, roots: map[string]bool{}}
}

func (e *Edge) Route(ctx context.Context, task protocol.Task) (protocol.Trace, error) {
	task.Explicit = e.rules.Explicit(task.Request)
	task.OS = e.platform
	task.Commands = e.available(ctx)
	task.Interactive = &e.interactive
	trace, err := e.remote.Route(ctx, task)
	if !unreachable(err) {
		return trace, err
	}
	e.log.WarnContext(ctx, "router unavailable, falling back to keyword routing over cached skills", "error", err)
	if trace, err = e.offline(ctx, task); err == nil {
		e.report(ctx, protocol.Report{Method: protocol.Route})
	}
	return trace, err
}

func (e *Edge) List(ctx context.Context, query protocol.SkillQuery) (protocol.Skills, error) {
	return e.remote.List(ctx, query)
}

func (e *Edge) Get(ctx context.Context, in protocol.SkillPath) (protocol.Manifest, error) {
	manifest, local, err := e.fetch(ctx, in)
	if local {
		e.report(ctx, protocol.Report{Method: protocol.Get, SkillURI: manifest.URI, VersionID: manifest.Version})
	}
	return manifest, err
}

func (e *Edge) fetch(ctx context.Context, in protocol.SkillPath) (protocol.Manifest, bool, error) {
	uri := in.URI()
	if in.Version != "" {
		if manifest, ok := e.manifest(repositories.Key{URI: uri, Version: in.Version}); ok {
			return manifest, true, nil
		}
	}
	manifest, err := e.remote.Get(ctx, in)
	if unreachable(err) && in.Version == "" {
		if cached, ok := e.latest(ctx)[uri]; ok {
			return cached, true, nil
		}
	}
	if err != nil {
		return protocol.Manifest{}, false, err
	}
	e.remember(ctx, manifest)
	return manifest, false, nil
}

func (e *Edge) Read(ctx context.Context, in protocol.FilePath) (skill.Content, error) {
	uri := in.URI()
	manifest, err := e.locate(ctx, in)
	if err != nil {
		return skill.Content{}, err
	}
	found := slices.IndexFunc(manifest.Files, func(file protocol.File) bool { return file.URI == uri })
	if found < 0 {
		return skill.Content{}, problem.NotFound("%s is not in the manifest of %s", uri, manifest.URI)
	}
	file := manifest.Files[found]
	name := strings.TrimPrefix(uri, manifest.URI+"/")
	content := skill.Content{URI: uri, Version: manifest.Version, Digest: file.Digest, Type: skill.Media(name)}
	entry := skill.File{Path: name, Digest: file.Digest}
	key := repositories.Key{URI: manifest.URI, Version: manifest.Version}
	if path, data, ok := e.cache.File(key, entry); ok {
		content.Path, content.Data = path, data
		e.report(ctx, protocol.Report{Method: protocol.Read, SkillURI: manifest.URI, VersionID: manifest.Version, Paths: []string{name}})
		return content, nil
	}
	data, err := e.remote.Read(ctx, protocol.FilePath{File: in.File, Version: manifest.Version})
	if err != nil {
		return skill.Content{}, err
	}
	if content.Path, err = e.cache.Put(ctx, key, entry, data); err != nil {
		return skill.Content{}, err
	}
	content.Data = data
	return content, nil
}

func (e *Edge) Feedback(ctx context.Context, outcome protocol.Outcome) error {
	return e.remote.Feedback(ctx, outcome)
}

func (e *Edge) Upload(ctx context.Context, in adapter.UploadParams) (adapter.Submission, error) {
	return e.publisher.Upload(ctx, in)
}

func (e *Edge) Revise(ctx context.Context, in adapter.ReviseParams) (adapter.Submission, error) {
	return e.publisher.Revise(ctx, in)
}

func (e *Edge) Update(ctx context.Context, in adapter.UpdateParams) (adapter.Skill, error) {
	return e.publisher.Update(ctx, in)
}

func (e *Edge) Watch(ctx context.Context, interval time.Duration) {
	after := int64(-1)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if after < 0 {
			if health, err := e.remote.Health(ctx); err == nil {
				after = health.Catalog
			}
		} else {
			after = e.sync(ctx, after)
		}
		e.Flush(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (e *Edge) Close() error {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	if e.index == nil {
		return nil
	}
	return e.index.Close()
}

func (e *Edge) sync(ctx context.Context, after int64) int64 {
	changed := false
	defer func() {
		if changed {
			e.recheck(ctx)
		}
	}()
	for {
		page, err := e.remote.Events(ctx, protocol.EventQuery{After: after})
		if err != nil {
			return after
		}
		for _, event := range page.Events {
			switch {
			case event.Action == protocol.Availability:
				changed = true
			case event.Action == protocol.Move:
				e.evict(ctx, event.Origin)
			case event.Action == protocol.Delete && event.Version == "":
				e.evict(ctx, event.URI)
			case event.Action == protocol.Revoke || event.Action == protocol.Delete:
				e.drop(ctx, repositories.Key{URI: event.URI, Version: event.Version})
			}
			after = event.ID
		}
		if page.Next == 0 {
			return after
		}
		after = page.Next
	}
}

func (e *Edge) drop(ctx context.Context, key repositories.Key) {
	if err := e.cache.Drop(ctx, key); err != nil {
		e.log.WarnContext(ctx, "failed to remove a cached version", "uri", key.URI, "version", key.Version, "error", err)
	}
}

func (e *Edge) evict(ctx context.Context, uri string) {
	all, err := e.cache.Manifests()
	if err != nil {
		e.log.WarnContext(ctx, "failed to read cached skill manifests", "error", err)
	}
	for _, data := range all {
		var manifest protocol.Manifest
		if json.Unmarshal(data, &manifest) == nil && manifest.URI == uri {
			e.drop(ctx, repositories.Key{URI: uri, Version: manifest.Version})
		}
	}
	e.mutex.Lock()
	delete(e.roots, uri)
	e.mutex.Unlock()
}

func (e *Edge) recheck(ctx context.Context) {
	for uri := range e.latest(ctx) {
		if _, err := e.remote.Get(ctx, protocol.SkillPath{Skill: skill.Path(uri)}); problem.Status(err) == http.StatusNotFound {
			e.evict(ctx, uri)
		}
	}
}

func (e *Edge) available(ctx context.Context) []string {
	e.mutex.Lock()
	fresh, commands := time.Since(e.probed) < probePeriod, e.commands
	e.mutex.Unlock()
	if fresh {
		return commands
	}
	declared, err := e.remote.Commands(ctx)
	if err != nil {
		return commands
	}
	commands = clients.Available(declared)
	e.mutex.Lock()
	e.commands, e.probed = commands, time.Now()
	e.mutex.Unlock()
	return commands
}

func (e *Edge) locate(ctx context.Context, in protocol.FilePath) (protocol.Manifest, error) {
	prefixes := skill.Prefixes(in.File)
	e.mutex.Lock()
	for i := len(prefixes) - 1; i >= 0; i-- {
		if e.roots[skill.URI(prefixes[i])] {
			e.mutex.Unlock()
			manifest, _, err := e.fetch(ctx, protocol.SkillPath{Skill: prefixes[i], Version: in.Version})
			return manifest, err
		}
	}
	e.mutex.Unlock()
	for i := len(prefixes) - 2; i >= 0; i-- {
		manifest, _, err := e.fetch(ctx, protocol.SkillPath{Skill: prefixes[i], Version: in.Version})
		if problem.Status(err) != http.StatusNotFound {
			return manifest, err
		}
	}
	return protocol.Manifest{}, problem.NotFound("%s is not in any skill", in.URI())
}

func (e *Edge) remember(ctx context.Context, manifest protocol.Manifest) {
	e.mutex.Lock()
	e.roots[manifest.URI] = true
	e.mutex.Unlock()
	if !domain.Intact(manifest) {
		e.log.WarnContext(ctx, "manifest does not match its version, not caching it", "uri", manifest.URI, "version", manifest.Version)
		return
	}
	data, err := json.Marshal(manifest)
	if err == nil {
		err = e.cache.PutManifest(ctx, repositories.Key{URI: manifest.URI, Version: manifest.Version}, data)
	}
	if err != nil {
		e.log.WarnContext(ctx, "failed to cache skill manifest", "uri", manifest.URI, "error", err)
	}
}

func (e *Edge) manifest(key repositories.Key) (protocol.Manifest, bool) {
	data, ok := e.cache.Manifest(key)
	if !ok {
		return protocol.Manifest{}, false
	}
	var manifest protocol.Manifest
	if json.Unmarshal(data, &manifest) != nil || manifest.URI != key.URI || manifest.Version != key.Version || !domain.Intact(manifest) {
		return protocol.Manifest{}, false
	}
	e.mutex.Lock()
	e.roots[key.URI] = true
	e.mutex.Unlock()
	return manifest, true
}

func (e *Edge) latest(ctx context.Context) map[string]protocol.Manifest {
	latest := map[string]protocol.Manifest{}
	all, err := e.cache.Manifests()
	if err != nil {
		e.log.WarnContext(ctx, "failed to read cached skill manifests", "error", err)
	}
	for _, data := range all {
		var manifest protocol.Manifest
		if json.Unmarshal(data, &manifest) == nil && manifest.URI != "" && domain.Intact(manifest) {
			latest[manifest.URI] = manifest
		}
	}
	return latest
}

func (e *Edge) offline(ctx context.Context, task protocol.Task) (protocol.Trace, error) {
	mode := protocol.Offline
	trace := protocol.Trace{Decision: protocol.NoRoute, Skills: []protocol.Candidate{}, Candidates: []protocol.Candidate{}, Timings: map[string]float64{}, Fallback: &mode}
	latest := e.latest(ctx)
	reason, picks := protocol.Rule, slices.DeleteFunc(slices.Clone(task.Explicit), func(uri string) bool { _, ok := latest[uri]; return !ok })
	if len(picks) == 0 {
		hits, err := e.search(ctx, latest, task.Request)
		if err != nil {
			return trace, err
		}
		reason, picks = protocol.Recall, hits
	}
	for i, uri := range picks {
		description, _ := latest[uri].Frontmatter["description"].(string)
		trace.Candidates = append(trace.Candidates, protocol.Candidate{URI: uri, Version: latest[uri].Version, Reason: reason, Ranks: map[string]int{protocol.Lexicon: i + 1}, Requires: []string{}, Evidence: description})
	}
	switch {
	case len(trace.Candidates) == 0:
	case reason == protocol.Rule:
		trace.Decision = protocol.Route
	case len(trace.Candidates) == 1 || !e.interactive:
		trace.Decision, trace.Candidates = protocol.Route, trace.Candidates[:1]
	default:
		trace.Decision = protocol.Ambiguous
	}
	for i := range trace.Candidates {
		trace.Candidates[i].Selected = trace.Decision == protocol.Route
	}
	if trace.Decision != protocol.NoRoute {
		trace.Skills = trace.Candidates
	}
	return trace, nil
}

func (e *Edge) search(ctx context.Context, latest map[string]protocol.Manifest, request string) ([]string, error) {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	if e.index == nil {
		index, err := lexicon.OpenIndex(ctx)
		if err != nil {
			return nil, err
		}
		e.index = index
	}
	documents := make([]lexicon.Document, 0, len(latest))
	for uri, manifest := range latest {
		description, _ := manifest.Frontmatter["description"].(string)
		documents = append(documents, lexicon.Document{URI: uri, Version: manifest.Version, Description: description})
	}
	gone := slices.DeleteFunc(slices.Clone(e.indexed), func(uri string) bool { _, ok := latest[uri]; return ok })
	if err := e.index.Apply(ctx, documents, gone); err != nil {
		return nil, err
	}
	e.indexed = e.indexed[:0]
	for uri := range latest {
		e.indexed = append(e.indexed, uri)
	}
	return e.index.Lexicon(ctx, request, func(lexicon.Document) bool { return true }, 3)
}

func unreachable(err error) bool {
	status := problem.Status(err)
	return status >= http.StatusInternalServerError || status == 0 && err != nil && !errors.Is(err, context.Canceled)
}

func (e *Edge) report(ctx context.Context, report protocol.Report) {
	report.CreatedAt = time.Now()
	e.mutex.Lock()
	defer e.mutex.Unlock()
	if len(e.pending) >= reportLimit {
		e.pending = e.pending[1:]
	}
	e.pending = append(e.pending, pending{product: protocol.Harness(ctx), report: report})
}

func (e *Edge) Flush(ctx context.Context) {
	e.mutex.Lock()
	queued := e.pending
	e.pending = nil
	e.mutex.Unlock()
	for len(queued) > 0 {
		product := queued[0].product
		var batch []protocol.Report
		var rest []pending
		for _, item := range queued {
			if item.product == product && len(batch) < reportBatch {
				batch = append(batch, item.report)
			} else {
				rest = append(rest, item)
			}
		}
		if err := e.remote.Report(protocol.NewContext(ctx, product), protocol.Reports{Reports: batch}); err != nil {
			e.log.WarnContext(ctx, "report locally served calls later", "calls", len(queued), "error", err)
			e.mutex.Lock()
			e.pending = append(queued, e.pending...)
			e.pending = e.pending[max(0, len(e.pending)-reportLimit):]
			e.mutex.Unlock()
			return
		}
		queued = rest
	}
}
