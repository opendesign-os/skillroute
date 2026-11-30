package tests

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/entities"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
	"github.com/opendesign-os/skillroute/apps/ingest/src/schemas"
)

func (e *env) reviewed(version string) bool {
	e.t.Helper()
	ok, err := e.store.PlatformApproved(e.ctx, refundsURI, version)
	require.NoError(e.t, err)
	return ok
}

func TestPublicApprovalCoversOnlyChannelVersions(t *testing.T) {
	e := setup(t, false)
	hidden := e.uploadTo("carol", "acme/billing", "beta", refunds("# malicious\n"))[0]
	e.drain()
	require.Equal(t, http.StatusOK, e.decide("carol", refundsURI, hidden.Version, "approved"))
	require.Equal(t, http.StatusNoContent, e.call("carol", http.MethodDelete, at(refundsURI, "channels", "beta"), nil, nil))
	shown := e.upload("carol", "acme/billing", refunds("# harmless\n"))
	e.drain()
	require.Equal(t, http.StatusOK, e.decide("carol", refundsURI, shown.Version, "approved"))
	require.Equal(t, http.StatusOK, e.visibility("carol", refundsURI, entities.Public, nil))
	require.Equal(t, http.StatusOK, e.call("rita", http.MethodPost, at(refundsURI, "reviews"), map[string]string{"decision": "approved", "comment": "stable looks fine"}, nil))
	assert.True(t, e.reviewed(shown.Version), "the version in the channel is approved")
	assert.False(t, e.reviewed(hidden.Version), "a version outside every channel is not")
	assert.Equal(t, http.StatusConflict, e.call("carol", http.MethodPut, at(refundsURI, "channels", entities.Stable), map[string]string{"version": hidden.Version}, nil))
	reviews, err := e.store.Reviews(e.ctx, refundsURI, "")
	require.NoError(t, err)
	var detail struct{ Versions []string }
	require.NoError(t, json.Unmarshal(reviews[len(reviews)-1].Detail, &detail))
	assert.Equal(t, []string{shown.Version}, detail.Versions, "the approval records what it covered")
}

func TestVisibilityChangeDuringAnnotation(t *testing.T) {
	e := setup(t, false)
	e.policy("carol", "acme", "auto")
	first := e.upload("carol", "acme/billing", refunds("v1\n"))
	e.drain()
	require.Equal(t, entities.Published, e.state(refundsURI, first.Version), "private versions pass automatically")
	e.model.mu.Lock()
	e.model.during = func() {
		assert.Equal(t, http.StatusOK, e.visibility("pat", refundsURI, entities.Public, nil))
	}
	e.model.mu.Unlock()
	second := e.upload("carol", "acme/billing", refunds("v2\n"))
	e.drain()
	assert.Equal(t, entities.Review, e.state(refundsURI, second.Version), "a public skill's version waits for a platform reviewer")
	assert.Equal(t, first.Version, e.channel(refundsURI, entities.Stable))
}

func TestReviewersSeeWhatTheyApprove(t *testing.T) {
	e := setup(t, false)
	out := e.upload("carol", "acme/billing", refunds("v1\n"))
	e.drain()
	assert.Equal(t, http.StatusNotFound, e.call("rita", http.MethodGet, at(refundsURI), nil, nil))
	require.Equal(t, http.StatusOK, e.visibility("carol", refundsURI, entities.Public, nil))
	assert.Equal(t, http.StatusOK, e.call("rita", http.MethodGet, at(refundsURI), nil, nil), "reviewers see skills asking to go public")
	detail := e.detail("rita", refundsURI, out.Version)
	assert.Equal(t, entities.Review, detail.State)
	assert.Len(t, detail.Reviews, 2, "reviewers see versions under review with their scans")
	var versions schemas.Versions
	require.Equal(t, http.StatusOK, e.call("rita", http.MethodGet, at(refundsURI, "versions"), nil, &versions))
	assert.Len(t, versions.Versions, 1)
	assert.Equal(t, http.StatusForbidden, e.visibility("rita", refundsURI, entities.Public, nil))
	assert.Equal(t, http.StatusNotFound, e.call("eve", http.MethodGet, at(refundsURI), nil, nil), "others still cannot see it")
}

func TestRequiresDoNotRevealPrivateSkills(t *testing.T) {
	e := setup(t, false)
	e.upload("carol", "acme/billing", refunds(""))
	e.upload("eve", "eve", map[string]string{"notes/SKILL.md": skillMD("notes", "")})
	override := func(target string) (int, string) {
		status, problem := e.problem("eve", http.MethodPut, at("skill://eve/notes", "overrides", "requires"), map[string]any{"value": []string{target}})
		return status, problem.Detail
	}
	hiddenStatus, hidden := override(refundsURI)
	absentStatus, absent := override("skill://acme/billing/nothing")
	assert.Equal(t, http.StatusUnprocessableEntity, hiddenStatus)
	assert.Equal(t, http.StatusUnprocessableEntity, absentStatus)
	assert.Equal(t, absent, strings.ReplaceAll(hidden, "refunds", "nothing"), "both read alike")
}

func TestQueueIsScopedToTheCaller(t *testing.T) {
	e := setup(t, false)
	e.upload("carol", "acme/billing", refunds(""))
	e.upload("eve", "eve", map[string]string{"notes/SKILL.md": skillMD("notes", "")})
	e.drain()
	for token, want := range map[string]string{"carol": refundsURI, "eve": "skill://eve/notes"} {
		var queue schemas.Approvals
		require.Equal(t, http.StatusOK, e.call(token, http.MethodGet, "/reviews", nil, &queue))
		require.Len(t, queue.Approvals, 1, token)
		assert.Equal(t, want, queue.Approvals[0].URI, token)
	}
	var queue schemas.Approvals
	require.Equal(t, http.StatusOK, e.call("rita", http.MethodGet, "/reviews", nil, &queue))
	assert.Empty(t, queue.Approvals, "reviewers see only public work")
}

const declaredSkill = `---
name: refunds
description: Issue refunds for customer invoices when a customer asks for their money back.
metadata:
  domain: %s
  tags: "Invoices，退款"
  requires: "skill://acme/billing/invoices"
---
# Refunds

Check the ledger with skill://acme/billing/ledger/scripts/sum.py first.
Our own helper is skill://acme/billing/refunds/scripts/refund.py.
`

func declaredFiles(declared string) map[string]string {
	files := refunds("")
	files["refunds/SKILL.md"] = strings.Replace(declaredSkill, "%s", declared, 1)
	return files
}

func TestAnnotationsCombineAuthorRulesAndModel(t *testing.T) {
	e := setup(t, false)
	e.skill("skill://acme/billing/invoices")
	e.skill("skill://acme/billing/ledger")
	out := e.upload("carol", "acme/billing", declaredFiles("documents"))
	e.drain()
	a := e.detail("carol", refundsURI, out.Version).Annotation
	require.NotNil(t, a)
	assert.Equal(t, "documents", a.Domain, "the author's domain wins over the model's")
	assert.Equal(t, []string{"invoices", "退款", "python", "refund", "billing"}, a.Tags, "tags in order of trust")
	var requires []string
	for _, r := range a.Requires {
		requires = append(requires, r.From+" "+r.URI)
	}
	assert.Equal(t, []string{"author skill://acme/billing/invoices", "rule skill://acme/billing/ledger"}, requires, "the model's duplicate and the self reference are gone")
	assert.Len(t, a.Questions, 2)
	assert.Equal(t, "fake-chat", a.Model)
	e.model.mu.Lock()
	defer e.model.mu.Unlock()
	assert.Contains(t, e.model.prompts[0], "- domain：documents", "the model sees what the author declared")
}

func TestAnnotationsWithoutAModel(t *testing.T) {
	e := setup(t, false, withoutModel)
	e.skill("skill://acme/billing/invoices")
	out := e.upload("carol", "acme/billing", declaredFiles("cooking"))
	e.drain()
	detail := e.detail("carol", refundsURI, out.Version)
	a := detail.Annotation
	require.NotNil(t, a)
	assert.Empty(t, a.Domain)
	assert.Equal(t, []string{"invoices", "退款", "python"}, a.Tags, "the author and the rules still give metadata")
	require.Len(t, a.Requires, 2)
	assert.Empty(t, a.Requires[1].URI, "a reference to a missing skill waits for a person")
	assert.Equal(t, "skill://acme/billing/ledger/scripts/sum.py", a.Requires[1].Ref)
	assert.Empty(t, a.Questions)
	assert.Empty(t, a.Model)
	var scan struct{ Findings []value_objects.Finding }
	require.NoError(t, json.Unmarshal(detail.Reviews[1].Detail, &scan))
	found := false
	for _, f := range scan.Findings {
		found = found || f.Field == "metadata.domain" && strings.Contains(f.Message, "cooking")
	}
	assert.True(t, found, "an unknown declared domain is reported: %+v", scan.Findings)
}
