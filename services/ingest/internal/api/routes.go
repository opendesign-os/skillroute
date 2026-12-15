package api

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
)

func register(public, secured huma.API, handler *handlers) {
	huma.Register(public, huma.Operation{OperationID: "health", Method: http.MethodGet, Path: "/health", Summary: "Database status", Tags: []string{"Operations"}, Errors: []int{503}}, handler.Health)
	huma.Register(public, huma.Operation{OperationID: "push", Method: http.MethodPost, Path: "/webhooks/{kind}", Summary: "Push webhook of a source kind: after verifying the signature, sync the sources it affects", Description: "The source kind verifies the request with the signature headers of the sending platform, such as X-Hub-Signature-256 or X-Gitlab-Token for git.", Tags: []string{"Sources"}, Errors: []int{401, 404, 413, 415, 503}, DefaultStatus: http.StatusAccepted, MaxBodyBytes: 25 << 20, SkipValidateBody: true}, handler.Push)

	skills := "Skills"
	huma.Register(secured, huma.Operation{OperationID: "list-skills", Method: http.MethodGet, Path: "/skills", Summary: "Browse skills visible to the caller", Tags: []string{skills}, Errors: []int{401}}, handler.ListSkills)
	huma.Register(secured, huma.Operation{OperationID: "get-skill", Method: http.MethodGet, Path: "/skills/{skill}", Summary: "Skill detail: channels, overrides and the caller's role", Tags: []string{skills}, Errors: []int{401, 404}}, handler.GetSkill)
	huma.Register(secured, huma.Operation{OperationID: "update-skill", Method: http.MethodPatch, Path: "/skills/{skill}", Summary: "Deprecate, list or set a successor (admin)", Tags: []string{skills}, Errors: []int{401, 403, 404, 415}}, handler.UpdateSkill)
	huma.Register(secured, huma.Operation{OperationID: "list-skill-events", Method: http.MethodGet, Path: "/skills/{skill}/events", Summary: "Change history of a skill, newest first (write)", Tags: []string{skills}, Errors: []int{401, 403, 404}}, handler.ListSkillEvents)
	huma.Register(secured, huma.Operation{OperationID: "list-events", Method: http.MethodGet, Path: "/events", Summary: "Changes visible to the caller, newest first: skill changes plus grants, review policies and source bindings on namespaces the caller can see", Tags: []string{skills}, Errors: []int{401}}, handler.ListEvents)
	huma.Register(secured, huma.Operation{OperationID: "list-versions", Method: http.MethodGet, Path: "/skills/{skill}/versions", Summary: "Versions; unreviewed, rejected and revoked versions are visible only with write", Tags: []string{skills}, Errors: []int{401, 404}}, handler.ListVersions)
	huma.Register(secured, huma.Operation{OperationID: "get-version", Method: http.MethodGet, Path: "/skills/{skill}/versions/{version}", Summary: "Version detail: frontmatter, file manifest, metadata, effective values and reviews", Tags: []string{skills}, Errors: []int{401, 404, 502}}, handler.GetVersion)
	huma.Register(secured, huma.Operation{OperationID: "set-override", Method: http.MethodPut, Path: "/skills/{skill}/overrides/{field}", Summary: "Override the domain, tags, requires or expanded questions; overrides stay in effect across versions (write)", Tags: []string{skills}, Errors: []int{401, 403, 404, 415}}, handler.SetOverride)
	huma.Register(secured, huma.Operation{OperationID: "remove-override", Method: http.MethodDelete, Path: "/skills/{skill}/overrides/{field}", Summary: "Remove an override and fall back to the generated value (write)", Tags: []string{skills}, Errors: []int{401, 403, 404}}, handler.RemoveOverride)

	review := "Reviews"
	huma.Register(secured, huma.Operation{OperationID: "list-reviews", Method: http.MethodGet, Path: "/reviews", Summary: "Versions and public requests awaiting the caller's decision", Tags: []string{review}, Errors: []int{401}}, handler.ListReviews)
	huma.Register(secured, huma.Operation{OperationID: "review-version", Method: http.MethodPost, Path: "/skills/{skill}/versions/{version}/reviews", Summary: "Decide on a version awaiting review, or give platform review to a published version of a public skill that lacks it; platform reviewers decide for public skills, namespace admins for the rest", Tags: []string{review}, Errors: []int{401, 403, 404, 409, 415}}, handler.ReviewVersion)
	huma.Register(secured, huma.Operation{OperationID: "set-visibility", Method: http.MethodPut, Path: "/skills/{skill}/visibility", Summary: "Change visibility; making a skill public is requested by an admin and decided by a platform reviewer (admin)", Tags: []string{review}, Errors: []int{401, 403, 404, 415}}, handler.SetVisibility)
	huma.Register(secured, huma.Operation{OperationID: "review-visibility", Method: http.MethodPost, Path: "/skills/{skill}/reviews", Summary: "Decide on a request to make a skill public, listing the reviewed versions when approving (platform reviewer)", Tags: []string{review}, Errors: []int{401, 403, 404, 409, 415}}, handler.DecideVisibility)

	publish := "Publishing"
	huma.Register(secured, huma.Operation{OperationID: "move-channel", Method: http.MethodPut, Path: "/skills/{skill}/channels/{channel}", Summary: "Point a channel to a published version to release or roll back (write)", Tags: []string{publish}, Errors: []int{401, 403, 404, 409, 415}}, handler.MoveChannel)
	huma.Register(secured, huma.Operation{OperationID: "remove-channel", Method: http.MethodDelete, Path: "/skills/{skill}/channels/{channel}", Summary: "Delete a channel (write)", Tags: []string{publish}, Errors: []int{401, 403, 404}}, handler.RemoveChannel)
	huma.Register(secured, huma.Operation{OperationID: "withdraw-version", Method: http.MethodPatch, Path: "/skills/{skill}/versions/{version}", Summary: "Yank or revoke a version", Tags: []string{publish}, Errors: []int{401, 403, 404, 409, 415}}, handler.WithdrawVersion)
	huma.Register(secured, huma.Operation{OperationID: "delete-version", Method: http.MethodDelete, Path: "/skills/{skill}/versions/{version}", Summary: "Delete a draft or rejected version (write)", Tags: []string{publish}, Errors: []int{401, 403, 404, 409}}, handler.DeleteVersion)

	huma.Register(secured, huma.Operation{OperationID: "upload", Method: http.MethodPost, Path: "/uploads", Summary: "Upload a zip to ingest, which needs write on the namespace; the same content returns the existing version", Tags: []string{"Ingestion"}, Errors: []int{401, 403, 413, 415}, MaxBodyBytes: domain.ArchiveLimit, BodyReadTimeout: 2 * time.Minute}, handler.Upload)

	sources := "Sources"
	huma.Register(secured, huma.Operation{OperationID: "list-sources", Method: http.MethodGet, Path: "/sources", Summary: "Source bindings the caller has write on", Tags: []string{sources}, Errors: []int{401}}, handler.ListSources)
	huma.Register(secured, huma.Operation{OperationID: "bind-source", Method: http.MethodPost, Path: "/sources", Summary: "Bind a branch and directory of a git repository to a namespace (write)", Tags: []string{sources}, Errors: []int{401, 403, 409, 415}, DefaultStatus: http.StatusCreated}, handler.BindSource)
	huma.Register(secured, huma.Operation{OperationID: "unbind-source", Method: http.MethodDelete, Path: "/sources/{id}", Summary: "Unbind a source; ingested versions stay (write)", Tags: []string{sources}, Errors: []int{401, 403, 404}}, handler.UnbindSource)
	huma.Register(secured, huma.Operation{OperationID: "sync-source", Method: http.MethodPost, Path: "/sources/{id}/sync", Summary: "Fetch the latest content of a source and ingest it now; 409 while the source is syncing (write)", Tags: []string{sources}, Errors: []int{401, 403, 404, 409, 502}}, handler.SyncSource)

	namespaces := "Namespaces"
	huma.Register(secured, huma.Operation{OperationID: "get-caller", Method: http.MethodGet, Path: "/caller", Summary: "Current caller: user, organizations, teams, admin prefixes and whether a platform reviewer; the console decides which entries to show from it", Tags: []string{namespaces}, Errors: []int{401}}, handler.GetCaller)
	huma.Register(secured, huma.Operation{OperationID: "list-namespaces", Method: http.MethodGet, Path: "/namespaces", Summary: "Namespaces the caller has write or admin on, with skill and grant counts and the effective review policy", Tags: []string{namespaces}, Errors: []int{401}}, handler.ListNamespaces)
	huma.Register(secured, huma.Operation{OperationID: "list-grants", Method: http.MethodGet, Path: "/namespaces/{namespace}/grants", Summary: "Grants on the prefix, its parents and its children (admin)", Tags: []string{namespaces}, Errors: []int{401, 403}}, handler.ListGrants)
	huma.Register(secured, huma.Operation{OperationID: "grant", Method: http.MethodPut, Path: "/namespaces/{namespace}/grants/{principal}", Summary: "Grant a prefix to a user or team (admin)", Tags: []string{namespaces}, Errors: []int{401, 403, 415}}, handler.Grant)
	huma.Register(secured, huma.Operation{OperationID: "remove-grant", Method: http.MethodDelete, Path: "/namespaces/{namespace}/grants/{principal}", Summary: "Remove a grant (admin)", Tags: []string{namespaces}, Errors: []int{401, 403, 404}}, handler.RemoveGrant)
	huma.Register(secured, huma.Operation{OperationID: "get-policy", Method: http.MethodGet, Path: "/namespaces/{namespace}/policy", Summary: "Effective review policy of a prefix (write)", Tags: []string{namespaces}, Errors: []int{401, 403}}, handler.GetPolicy)
	huma.Register(secured, huma.Operation{OperationID: "set-policy", Method: http.MethodPut, Path: "/namespaces/{namespace}/policy", Summary: "Set whether versions of private and internal skills need manual approval (admin)", Tags: []string{namespaces}, Errors: []int{401, 403, 415}}, handler.SetPolicy)

	huma.Register(secured, huma.Operation{OperationID: "rebuild", Method: http.MethodPost, Path: "/rebuild", Summary: "Rebuild all derived data and vectors from metadata and content (admin:*)", Tags: []string{"Operations"}, Errors: []int{401, 403}, DefaultStatus: http.StatusAccepted}, handler.Rebuild)
}
