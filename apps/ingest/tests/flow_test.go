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

func TestUploadReviewPublishDerive(t *testing.T) {
	e := setup(t, false)
	e.skill("skill://acme/billing/invoices")
	body := "# Refunds\n\nRefund an invoice.\n\n## When to use\n\nCustomer asks for money back.\n"
	out := e.upload("carol", "acme/billing", refunds(body))
	require.Empty(t, out.Error)
	assert.True(t, out.Created)
	assert.Equal(t, entities.Draft, out.State)
	assert.Equal(t, refundsURI, out.URI)
	again := e.upload("carol", "acme/billing", refunds(body))
	assert.False(t, again.Created, "the same content is the same version")
	assert.Equal(t, out.Version, again.Version)
	e.drain()

	var detail schemas.VersionDetail
	require.Equal(t, http.StatusOK, e.call("carol", http.MethodGet, at(refundsURI, "versions", out.Version), nil, &detail))
	assert.Equal(t, entities.Review, detail.State)
	require.NotNil(t, detail.Annotation)
	assert.Equal(t, "finance", detail.Annotation.Domain)
	assert.Equal(t, []string{"python", "refund", "billing"}, detail.Annotation.Tags)
	assert.Equal(t, "skill://acme/billing/invoices", detail.Annotation.Requires[0].URI)
	require.Len(t, detail.Reviews, 2)
	assert.Equal(t, "duplicates", detail.Reviews[0].Kind)
	assert.Equal(t, "scan", detail.Reviews[1].Kind)
	assert.Len(t, detail.Manifest, 3)
	assert.Equal(t, "refunds", detail.Frontmatter["name"])

	var queue schemas.Approvals
	require.Equal(t, http.StatusOK, e.call("carol", http.MethodGet, "/reviews", nil, &queue))
	require.Len(t, queue.Approvals, 1)
	assert.Equal(t, out.Version, queue.Approvals[0].Version)

	var approved schemas.Version
	require.Equal(t, http.StatusOK, e.call("carol", http.MethodPost, at(refundsURI, "versions", out.Version, "reviews"), map[string]string{"decision": "approved", "comment": "ok"}, &approved))
	assert.Equal(t, entities.Published, approved.State)
	assert.Equal(t, out.Version, e.channel(refundsURI, entities.Stable), "approval moves the stable channel")
	e.drain()

	put, ok := e.encoder.get(refundsURI)
	require.True(t, ok)
	assert.Equal(t, out.Version, put.Version)
	assert.Equal(t, "private", put.Visibility)
	assert.Equal(t, []string{"linux", "macos"}, put.OS)
	assert.Equal(t, []string{"python3"}, put.Commands)
	assert.Contains(t, put.Body, "Refund an invoice")
	assert.Len(t, put.Questions, 2)
	entry, err := e.store.Entry(e.ctx, refundsURI)
	require.NoError(t, err)
	assert.Equal(t, "Customer asks for money back.", entry.Triggers)
	assert.Equal(t, "finance", entry.Domain)
	assert.Equal(t, []string{"skill://acme/billing/invoices"}, entry.Requires)

	require.Equal(t, http.StatusOK, e.call("carol", http.MethodPut, at(refundsURI, "overrides", "questions"), map[string]any{"value": []string{"客户要退款怎么办"}}, nil))
	e.drain()
	put, _ = e.encoder.get(refundsURI)
	assert.Equal(t, []string{"客户要退款怎么办"}, put.Questions, "overrides reach the encoder")
	require.Equal(t, http.StatusOK, e.call("carol", http.MethodGet, at(refundsURI, "versions", out.Version), nil, &detail))
	assert.Equal(t, []string{"客户要退款怎么办"}, detail.Effective.Questions)
	assert.Equal(t, []string{"questions"}, detail.Conflicts)

	var history struct{ Events []schemas.Event }
	require.Equal(t, http.StatusOK, e.call("carol", http.MethodGet, at(refundsURI, "events"), nil, &history))
	var actions []string
	for _, event := range history.Events {
		actions = append(actions, event.Action)
	}
	assert.Equal(t, []string{"ingest", "annotate", "approve", "channel", "override"}, actions)
	var origin value_objects.Origin
	require.NoError(t, json.Unmarshal(history.Events[0].Detail, &origin))
	assert.Equal(t, "upload", origin.Kind)
	assert.True(t, strings.HasPrefix(detail.Version.ID, "sha256:"))
}
