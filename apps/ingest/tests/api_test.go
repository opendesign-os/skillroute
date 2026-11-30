package tests

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendesign-os/skillroute/apps/ingest/src/core"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/events"
	"github.com/opendesign-os/skillroute/apps/ingest/src/repositories"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
)

func TestManagementAPI(t *testing.T) {
	e := setup(t, false)
	assert.Equal(t, http.StatusOK, e.call("", http.MethodGet, "/health", nil, nil))
	assert.Equal(t, http.StatusUnauthorized, e.call("", http.MethodGet, "/skills", nil, nil), "a token is required")
	assert.Equal(t, http.StatusUnauthorized, e.call("forged", http.MethodGet, "/skills", nil, nil))
	out := e.upload("carol", "acme/billing", map[string]string{"refunds/SKILL.md": skillMD("refunds", "# Refunds\n")})
	assert.True(t, out.Created)
	assert.Equal(t, http.StatusOK, e.call("carol", http.MethodGet, at(refundsURI), nil, nil))
	assert.Equal(t, http.StatusNotFound, e.call("carol", http.MethodGet, "/skills/acme/billing/refunds", nil, nil), "an unencoded path is not a skill")
	e.drain()
	require.Equal(t, http.StatusOK, e.decide("carol", refundsURI, out.Version, "approved"))
	detail := e.detail("carol", refundsURI, out.Version)
	assert.Len(t, detail.Manifest, 1)
	assert.Equal(t, []string{entities.Stable}, detail.Channels)
	var override schemas.Override
	require.Equal(t, http.StatusOK, e.call("carol", http.MethodPut, at(refundsURI, "overrides", "tags"), map[string]any{"value": []string{"Refund", "refund", "billing"}}, &override))
	assert.JSONEq(t, `["refund","billing"]`, string(override.Value))
	assert.Equal(t, http.StatusUnprocessableEntity, e.call("carol", http.MethodPut, at(refundsURI, "overrides", "domain"), map[string]any{"value": "cooking"}, nil))
	assert.Equal(t, http.StatusUnprocessableEntity, e.call("carol", http.MethodPut, at(refundsURI, "overrides", "owner"), map[string]any{"value": "x"}, nil))
	assert.Equal(t, http.StatusNoContent, e.call("carol", http.MethodDelete, at(refundsURI, "overrides", "tags"), nil, nil))
	assert.Equal(t, http.StatusNotFound, e.call("carol", http.MethodDelete, at(refundsURI, "overrides", "tags"), nil, nil))
	require.Equal(t, http.StatusOK, e.call("carol", http.MethodPatch, at(refundsURI, "versions", out.Version), map[string]string{"state": entities.Yanked}, nil))
	assert.Equal(t, http.StatusConflict, e.call("carol", http.MethodPut, at(refundsURI, "channels", entities.Stable), map[string]string{"version": out.Version}, nil), "yanked versions cannot enter channels")
	var skill, withdrawn schemas.Skill
	require.Equal(t, http.StatusOK, e.visibility("carol", refundsURI, entities.Public, &skill))
	assert.Equal(t, entities.Public, skill.Requested)
	require.Equal(t, http.StatusOK, e.visibility("carol", refundsURI, entities.Private, &withdrawn))
	assert.Empty(t, withdrawn.Requested, "asking for the current visibility withdraws the request")
	require.Equal(t, http.StatusOK, e.visibility("carol", refundsURI, entities.Public, &skill))
	e.upload("carol", "acme/billing", map[string]string{"other/SKILL.md": skillMD("other", "")})
	assert.Equal(t, http.StatusConflict, e.call("rita", http.MethodPost, at("skill://acme/billing/other", "reviews"), map[string]string{"decision": "approved"}, nil), "a skill without a request has nothing to approve")
	require.Equal(t, http.StatusOK, e.call("rita", http.MethodPost, at(refundsURI, "reviews"), map[string]string{"decision": "approved"}, &skill))
	assert.Equal(t, entities.Public, skill.Visibility)
	require.Equal(t, http.StatusNoContent, e.grant("carol", "acme/billing", "team:acme/billing", "write"))
	assert.Equal(t, http.StatusUnprocessableEntity, e.grant("carol", "acme/billing", "group:x", "write"))
	var policy schemas.Policy
	require.Equal(t, http.StatusOK, e.call("carol", http.MethodPut, "/namespaces/acme/policy", map[string]string{"review": "auto"}, &policy))
	assert.Equal(t, schemas.Policy{Prefix: "acme", Review: "auto"}, policy)
	assert.Equal(t, http.StatusForbidden, e.call("carol", http.MethodPost, "/sources", map[string]string{"repo": "https://github.com/acme/skills.git", "ref": "main", "path": "skills", "namespace": "acme/billing"}, nil), "only configured repositories can be bound")
	var page schemas.Skills
	require.Equal(t, http.StatusOK, e.call("eve", http.MethodGet, "/skills?limit=1", nil, &page))
	require.Len(t, page.Skills, 1, "public skills are listed for everyone")
	assert.Equal(t, refundsURI, page.Next)
	var history schemas.Events
	assert.Equal(t, http.StatusNotFound, e.call("eve", http.MethodGet, at("skill://acme/billing/other", "events"), nil, &history))
	assert.Equal(t, http.StatusForbidden, e.call("eve", http.MethodGet, at(refundsURI, "events"), nil, &history), "history needs write")
}

func TestInvalidRequestsAreProblems(t *testing.T) {
	e := setup(t, false)
	status, problem := e.problem("carol", http.MethodPut, at(refundsURI, "visibility"), map[string]string{"visibility": "secret"})
	assert.Equal(t, http.StatusUnprocessableEntity, status)
	assert.Equal(t, "Unprocessable Entity", problem.Title)
	assert.Equal(t, "请求校验失败", problem.Detail, "the same detail as the encoder")
	require.Len(t, problem.Errors, 1)
	assert.Equal(t, "body.visibility", problem.Errors[0].Location)
	assert.Equal(t, "secret", problem.Errors[0].Value)
}

func TestWebhookSignatures(t *testing.T) {
	e := setup(t, false)
	body := []byte(`{"ref":"refs/heads/main","after":"abc","repository":{"clone_url":"https://github.com/acme/skills.git"}}`)
	header := func(name, value string) func(*http.Request) {
		return func(r *http.Request) { r.Header.Set(name, value) }
	}
	assert.Equal(t, http.StatusAccepted, e.send(http.MethodPost, "/webhooks/git", "application/json", body, header("X-Hub-Signature-256", sign("s3cret", body))))
	assert.Equal(t, http.StatusUnauthorized, e.send(http.MethodPost, "/webhooks/git", "application/json", body, header("X-Hub-Signature-256", sign("wrong", body))))
	assert.Equal(t, http.StatusAccepted, e.send(http.MethodPost, "/webhooks/git", "application/json", body, header("X-Gitlab-Token", "s3cret")))
	assert.Equal(t, http.StatusUnauthorized, e.send(http.MethodPost, "/webhooks/git", "application/json", body, nil))
	t.Run("unconfigured", func(t *testing.T) {
		unconfigured := setup(t, false, func(d *core.Dependencies) { d.Webhook = "" })
		assert.Equal(t, http.StatusServiceUnavailable, unconfigured.send(http.MethodPost, "/webhooks/git", "application/json", body, header("X-Hub-Signature-256", sign("", body))))
	})
}

func TestEventsAreNumberedInCommitOrder(t *testing.T) {
	store := repositories.New(fresh(t), nil)
	ctx := context.Background()
	inserted, release, finished := make(chan struct{}), make(chan struct{}), make(chan error)
	go func() {
		_ = store.Tx(ctx, func(tx *repositories.Tx) error {
			err := tx.Emit(ctx, events.Event{Actor: "a", Action: "first"})
			close(inserted)
			<-release
			return err
		})
	}()
	<-inserted
	go func() {
		finished <- store.Tx(ctx, func(tx *repositories.Tx) error {
			return tx.Emit(ctx, events.Event{Actor: "b", Action: "second"})
		})
	}()
	select {
	case <-finished:
		t.Fatal("the second event committed while the first was still open")
	case <-time.After(300 * time.Millisecond):
	}
	close(release)
	require.NoError(t, <-finished)
	var actions []string
	rows, err := store.Pool.Query(ctx, "SELECT action FROM events ORDER BY id")
	require.NoError(t, err)
	for rows.Next() {
		var action string
		require.NoError(t, rows.Scan(&action))
		actions = append(actions, action)
	}
	assert.Equal(t, []string{"first", "second"}, actions)
}
