package domain

import (
	"context"
	"slices"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

const (
	OK        = "ok"
	NotFound  = "not_found"
	Forbidden = "forbidden"
	Failed    = "error"

	Missing = "missing"
	Denied  = "denied"
	Off     = "off"

	Router = "router"
	Edge   = "edge"

	MCP = "mcp"
	Web = "web"
	API = "api"

	pathLimit = 50
)

type Call struct {
	CreatedAt     time.Time
	Node          int64
	Member        string
	PrincipalType string
	PrincipalID   string
	Client        string
	Harness       string
	Source        string
	Entrypoint    string
	Method        string
	Skill         string
	Version       string
	Paths         []string
	Outcome       string
	Reason        string
	Trace         string
	Count         int32
}

type key struct {
	minute        time.Time
	node          int64
	member        string
	principalType string
	principalID   string
	client        string
	harness       string
	source        string
	entrypoint    string
	method        string
	skill         string
	version       string
	outcome       string
	reason        string
	trace         string
	load          bool
}

func (c Call) key() key {
	return key{
		minute: c.CreatedAt.UTC().Truncate(time.Minute), node: c.Node, member: c.Member, principalType: c.PrincipalType, principalID: c.PrincipalID,
		client: c.Client, harness: c.Harness, source: c.Source, entrypoint: c.Entrypoint, method: c.Method, skill: c.Skill, version: c.Version,
		outcome: c.Outcome, reason: c.Reason, trace: c.Trace, load: slices.Equal(c.Paths, []string{skill.Filename}),
	}
}

type entrypointKey struct{}

func NewContext(ctx context.Context, entrypoint string) context.Context {
	return context.WithValue(ctx, entrypointKey{}, entrypoint)
}

func Entrypoint(ctx context.Context) string {
	if entrypoint, ok := ctx.Value(entrypointKey{}).(string); ok {
		return entrypoint
	}
	return API
}

func Refusal(reason, entrypoint string) string {
	if reason == Off && entrypoint == Web {
		return ""
	}
	return reason
}

type Batch map[key]*Call

func (b Batch) Add(call Call) {
	merged, ok := b[call.key()]
	if !ok {
		call.Paths = slices.Clone(call.Paths)
		b[call.key()] = &call
		return
	}
	merged.Count += call.Count
	for _, path := range call.Paths {
		if len(merged.Paths) < pathLimit && !slices.Contains(merged.Paths, path) {
			merged.Paths = append(merged.Paths, path)
		}
	}
}

func (b Batch) Take(now time.Time, all bool) []Call {
	open := now.UTC().Truncate(time.Minute)
	var ready []Call
	for found, call := range b {
		if all || call.Method == protocol.Route || found.minute.Before(open) {
			ready = append(ready, *call)
			delete(b, found)
		}
	}
	slices.SortFunc(ready, func(first, second Call) int { return first.CreatedAt.Compare(second.CreatedAt) })
	return ready
}
