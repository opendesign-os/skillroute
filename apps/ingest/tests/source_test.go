package tests

import (
	"net/http"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
)

func (e *env) source(token string, id int64) schemas.Source {
	e.t.Helper()
	var list schemas.Sources
	require.Equal(e.t, http.StatusOK, e.call(token, http.MethodGet, "/sources", nil, &list))
	for _, s := range list.Sources {
		if s.ID == id {
			return s
		}
	}
	e.t.Fatalf("来源 %d 不在列表里", id)
	return schemas.Source{}
}

func TestChannelsHaveOneSource(t *testing.T) {
	e := setup(t, false)
	a, b := filepath.Join(e.repos, "a"), filepath.Join(e.repos, "b")
	repository(t, a, map[string]string{"refunds/SKILL.md": skillMD("refunds", "# from a\n")})
	head := repository(t, b, map[string]string{"refunds/SKILL.md": skillMD("refunds", "# from b\n")})
	first := e.bind("carol", map[string]string{"repo": address(a), "ref": "main", "path": "refunds", "namespace": "acme/billing"})
	second := e.bind("carol", map[string]string{"repo": address(b), "ref": "main", "path": "/refunds/", "namespace": "acme/billing"})
	assert.Equal(t, "refunds", second.Path)
	assert.Equal(t, entities.Stable, second.Channel)
	assert.Equal(t, http.StatusConflict, e.call("carol", http.MethodPost, "/sources", map[string]string{"repo": address(a), "ref": "main", "path": "refunds", "namespace": "acme/billing"}, nil))
	outcomes := e.sync("carol", first.ID)
	require.Len(t, outcomes, 1)
	e.drain()
	require.Equal(t, http.StatusOK, e.decide("carol", refundsURI, outcomes[0].Version, "approved"))
	outcomes = e.sync("carol", second.ID)
	assert.Contains(t, outcomes[0].Error, "一个通道只能有一个来源")
	status := e.source("carol", second.ID)
	assert.NotEmpty(t, status.Error)
	assert.Equal(t, head, status.Head)
	assert.False(t, status.SyncedAt.IsZero())
	require.Equal(t, http.StatusNoContent, e.call("carol", http.MethodDelete, "/sources/"+strconv.FormatInt(first.ID, 10), nil, nil))
	outcomes = e.sync("carol", second.ID)
	assert.Empty(t, outcomes[0].Error, "an unbound source releases its channels")
}

func TestWebhookSyncsBoundSources(t *testing.T) {
	e := setup(t, false)
	dir := filepath.Join(e.repos, "skills")
	head := repository(t, dir, map[string]string{
		"skills/refunds/SKILL.md":  skillMD("refunds", "# r\n"),
		"skills/invoices/SKILL.md": skillMD("invoices", "# i\n"),
		"skills/README.md":         "repo",
	})
	bound := e.bind("carol", map[string]string{"repo": address(dir), "ref": "main", "path": "skills", "namespace": "acme/billing"})
	push := func(body string) []int64 {
		status, sources := e.push(body)
		require.Equal(t, http.StatusAccepted, status)
		return sources
	}
	assert.Empty(t, push(`{"ref":"refs/heads/develop","after":"1234","repository":{"clone_url":"`+address(dir)+`"}}`), "other branches do not match")
	assert.Equal(t, []int64{bound.ID}, push(`{"ref":"refs/heads/main","after":"1234","project":{"git_http_url":"`+address(dir)+`"}}`))
	e.drain()
	var page schemas.Skills
	require.Equal(t, http.StatusOK, e.call("carol", http.MethodGet, "/skills?namespace=acme%2Fbilling", nil, &page))
	assert.Len(t, page.Skills, 2)
	var versions schemas.Versions
	require.Equal(t, http.StatusOK, e.call("carol", http.MethodGet, at(refundsURI, "versions"), nil, &versions))
	require.Len(t, versions.Versions, 1, "pushes of one branch coalesce into the same content")
	origin := versions.Versions[0].Source
	assert.Equal(t, "git", origin.Kind)
	assert.Equal(t, head, origin.Commit)
	assert.Equal(t, "skills/refunds", origin.Path)
	assert.Equal(t, bound.ID, origin.Source)
	assert.Equal(t, entities.Review, versions.Versions[0].State)
	assert.Empty(t, push(`{"ref":"refs/heads/main","after":"0000000000000000000000000000000000000000","deleted":true,"repository":{"clone_url":"`+address(dir)+`"}}`), "deleted branches are ignored")
}

func TestFollowMovesChannelsToPublishedContent(t *testing.T) {
	e := setup(t, false)
	dir := filepath.Join(e.repos, "s")
	repository(t, dir, map[string]string{"refunds/SKILL.md": skillMD("refunds", "# same\n")})
	run(t, dir, "branch", "develop")
	develop := e.bind("carol", map[string]string{"repo": address(dir), "ref": "develop", "path": "refunds", "namespace": "acme/billing", "channel": "beta"})
	main := e.bind("carol", map[string]string{"repo": address(dir), "ref": "main", "path": "refunds", "namespace": "acme/billing"})
	outcomes := e.sync("carol", develop.ID)
	e.drain()
	require.Equal(t, http.StatusOK, e.decide("carol", refundsURI, outcomes[0].Version, "approved"))
	assert.Equal(t, outcomes[0].Version, e.channel(refundsURI, "beta"), "develop publishes to beta")
	assert.Empty(t, e.channel(refundsURI, entities.Stable))
	again := e.sync("carol", main.ID)
	assert.False(t, again[0].Created)
	assert.Equal(t, outcomes[0].Version, e.channel(refundsURI, entities.Stable), "main catches up with the published content")
}

func TestBindNeedsAnAllowedRepository(t *testing.T) {
	e := setup(t, false)
	dir := filepath.Join(e.repos, "skills")
	repository(t, dir, map[string]string{"skills/refunds/SKILL.md": skillMD("refunds", "# r\n")})
	outside := filepath.Join(t.TempDir(), "private")
	repository(t, outside, map[string]string{"SKILL.md": skillMD("private", "")})
	assert.Equal(t, http.StatusForbidden, e.call("carol", http.MethodPost, "/sources", map[string]string{"repo": address(outside), "ref": "main", "namespace": "acme/billing"}, nil))
	assert.Equal(t, http.StatusForbidden, e.call("eve", http.MethodPost, "/sources", map[string]string{"repo": address(dir), "ref": "main", "namespace": "acme/billing"}, nil))
	assert.Equal(t, http.StatusUnprocessableEntity, e.call("carol", http.MethodPost, "/sources", map[string]string{"repo": "https://oauth2:glpat-secret@git.example.com/acme/skills.git", "ref": "main", "namespace": "acme/billing"}, nil))
	assert.Equal(t, http.StatusUnprocessableEntity, e.call("carol", http.MethodPost, "/sources", map[string]string{"repo": address(dir), "ref": "../main", "namespace": "acme/billing"}, nil))
	bound := e.bind("carol", map[string]string{"repo": address(dir), "ref": "main", "path": "skills", "namespace": "acme/billing"})
	e.bind("carol", map[string]string{"repo": address(dir), "ref": "main", "path": "skills/refunds", "namespace": "acme/billing/refunds"})
	var list schemas.Sources
	require.Equal(t, http.StatusOK, e.call("carol", http.MethodGet, "/sources?namespace=acme%2Fbilling%2Frefunds", nil, &list))
	assert.Len(t, list.Sources, 1, "listing filters by namespace prefix")
	require.Equal(t, http.StatusOK, e.call("eve", http.MethodGet, "/sources", nil, &list))
	assert.Empty(t, list.Sources, "sources are visible to writers only")
	assert.Equal(t, http.StatusNotFound, e.call("carol", http.MethodPost, "/sources/999/sync", nil, nil))
	assert.Len(t, e.sync("carol", bound.ID), 1)
}
