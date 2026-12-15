package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/opendesign-os/skillroute/clients/edge/internal/clients"
	"github.com/opendesign-os/skillroute/clients/edge/internal/domain"
	"github.com/opendesign-os/skillroute/clients/edge/internal/repositories"
	"github.com/opendesign-os/skillroute/packages/go/lexicon"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/rest"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

const probePeriod = 10 * time.Minute

type EdgeOptions struct {
	Remote      *clients.Router
	Cache       *repositories.Cache
	Rules       domain.Rules
	Platform    string
	Interactive bool
	Log         *slog.Logger
}

type Edge struct {
	remote      *clients.Router
	cache       *repositories.Cache
	rules       domain.Rules
	platform    string
	interactive bool
	log         *slog.Logger

	mu       sync.Mutex
	roots    map[string]bool
	commands []string
	probed   time.Time
	index    *lexicon.Index
	indexed  []string
}

func NewEdge(o EdgeOptions) *Edge {
	if o.Log == nil {
		o.Log = slog.Default()
	}
	return &Edge{remote: o.Remote, cache: o.Cache, rules: o.Rules, platform: o.Platform, interactive: o.Interactive, log: o.Log, roots: map[string]bool{}}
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
	e.log.Warn("路由服务不可用，改用本机缓存的技能做关键词路由", "error", err)
	return e.offline(ctx, task)
}

func (e *Edge) List(ctx context.Context, q protocol.SkillQuery) (protocol.Skills, error) {
	return e.remote.List(ctx, q)
}

func (e *Edge) Get(ctx context.Context, in protocol.SkillPath) (protocol.Manifest, error) {
	uri := in.URI()
	if in.Version != "" {
		if manifest, ok := e.manifest(uri, in.Version); ok {
			return manifest, nil
		}
	}
	manifest, err := e.remote.Get(ctx, in)
	if unreachable(err) && in.Version == "" {
		if cached, ok := e.latest()[uri]; ok {
			return cached, nil
		}
	}
	if err != nil {
		return protocol.Manifest{}, err
	}
	e.remember(manifest)
	return manifest, nil
}

func (e *Edge) Read(ctx context.Context, in protocol.FilePath) (skill.Content, error) {
	uri := in.URI()
	manifest, err := e.locate(ctx, uri, in.Version)
	if err != nil {
		return skill.Content{}, err
	}
	found := slices.IndexFunc(manifest.Files, func(f protocol.File) bool { return f.URI == uri })
	if found < 0 {
		return skill.Content{}, rest.Fail(http.StatusNotFound, fmt.Sprintf("技能 %s 的清单里没有 %s", manifest.URI, uri))
	}
	file := manifest.Files[found]
	name := strings.TrimPrefix(uri, manifest.URI+"/")
	content := skill.Content{URI: uri, Version: manifest.Version, Digest: file.Digest, Type: skill.Media(name)}
	if path, data, ok := e.cache.File(manifest.URI, manifest.Version, name, file.Digest); ok {
		content.Path, content.Data = path, data
		return content, nil
	}
	data, _, err := e.remote.Read(ctx, protocol.FilePath{File: skill.Path(uri), Version: manifest.Version})
	if err != nil {
		return skill.Content{}, err
	}
	if content.Path, err = e.cache.Put(manifest.URI, manifest.Version, name, file.Digest, data); err != nil {
		return skill.Content{}, err
	}
	content.Data = data
	return content, nil
}

func (e *Edge) Feedback(ctx context.Context, o protocol.Outcome) error {
	return e.remote.Feedback(ctx, o)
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
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (e *Edge) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.index == nil {
		return nil
	}
	return e.index.Close()
}

func (e *Edge) sync(ctx context.Context, after int64) int64 {
	for {
		page, err := e.remote.Events(ctx, after)
		if err != nil {
			return after
		}
		for _, event := range page.Events {
			if event.Action == "revoke" && event.Version != "" {
				if err := e.cache.Drop(event.URI, event.Version); err != nil {
					e.log.Warn("清理撤回版本的缓存失败", "uri", event.URI, "version", event.Version, "error", err)
				}
			}
			after = event.ID
		}
		if page.Next == 0 {
			return after
		}
	}
}

func (e *Edge) available(ctx context.Context) []string {
	e.mu.Lock()
	fresh, commands := time.Since(e.probed) < probePeriod, e.commands
	e.mu.Unlock()
	if fresh {
		return commands
	}
	declared, err := e.remote.Commands(ctx)
	if err != nil {
		return commands
	}
	commands = clients.Available(declared)
	e.mu.Lock()
	e.commands, e.probed = commands, time.Now()
	e.mu.Unlock()
	return commands
}

func (e *Edge) locate(ctx context.Context, uri, version string) (protocol.Manifest, error) {
	prefixes := skill.Prefixes(uri)
	e.mu.Lock()
	for i := len(prefixes) - 1; i >= 0; i-- {
		if e.roots[skill.URI(prefixes[i])] {
			e.mu.Unlock()
			return e.Get(ctx, protocol.SkillPath{Skill: prefixes[i], Version: version})
		}
	}
	e.mu.Unlock()
	for i := len(prefixes) - 2; i >= 0; i-- {
		manifest, err := e.Get(ctx, protocol.SkillPath{Skill: prefixes[i], Version: version})
		if !absent(err) {
			return manifest, err
		}
	}
	return protocol.Manifest{}, rest.Fail(http.StatusNotFound, uri+" 不在任何技能里")
}

func (e *Edge) remember(manifest protocol.Manifest) {
	e.mu.Lock()
	e.roots[manifest.URI] = true
	e.mu.Unlock()
	data, err := json.Marshal(manifest)
	if err == nil {
		err = e.cache.PutManifest(manifest.URI, manifest.Version, data)
	}
	if err != nil {
		e.log.Warn("缓存技能清单失败", "uri", manifest.URI, "error", err)
	}
}

func (e *Edge) manifest(uri, version string) (protocol.Manifest, bool) {
	data, ok := e.cache.Manifest(uri, version)
	if !ok {
		return protocol.Manifest{}, false
	}
	var manifest protocol.Manifest
	if json.Unmarshal(data, &manifest) != nil || manifest.URI != uri {
		return protocol.Manifest{}, false
	}
	e.mu.Lock()
	e.roots[uri] = true
	e.mu.Unlock()
	return manifest, true
}

func (e *Edge) latest() map[string]protocol.Manifest {
	latest := map[string]protocol.Manifest{}
	all, err := e.cache.Manifests()
	if err != nil {
		e.log.Warn("读取缓存的技能清单失败", "error", err)
	}
	for _, data := range all {
		var manifest protocol.Manifest
		if json.Unmarshal(data, &manifest) == nil && manifest.URI != "" {
			latest[manifest.URI] = manifest
		}
	}
	return latest
}

func (e *Edge) offline(ctx context.Context, task protocol.Task) (protocol.Trace, error) {
	mode := protocol.Offline
	trace := protocol.Trace{Decision: protocol.NoRoute, Skills: []protocol.Candidate{}, Candidates: []protocol.Candidate{}, Timings: map[string]float64{}, Fallback: &mode}
	latest := e.latest()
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
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.index == nil {
		index, err := lexicon.OpenIndex()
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
	if err := e.index.Apply(documents, gone); err != nil {
		return nil, err
	}
	e.indexed = e.indexed[:0]
	for uri := range latest {
		e.indexed = append(e.indexed, uri)
	}
	return e.index.Lexicon(ctx, request, func(lexicon.Document) bool { return true }, 3)
}

func unreachable(err error) bool {
	if err == nil {
		return false
	}
	var problem *rest.ErrorModel
	if errors.As(err, &problem) {
		return problem.Status >= http.StatusInternalServerError
	}
	return !errors.Is(err, context.Canceled)
}

func absent(err error) bool {
	var problem *rest.ErrorModel
	return errors.As(err, &problem) && problem.Status == http.StatusNotFound
}
