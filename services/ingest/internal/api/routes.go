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
	huma.Register(secured, huma.Operation{OperationID: "list-skills", Method: http.MethodGet, Path: "/skills", Summary: "Browse skills visible to the caller, with whether each is on for the caller's agents", Tags: []string{skills}, Errors: []int{401}}, handler.ListSkills)
	huma.Register(secured, huma.Operation{OperationID: "get-skill", Method: http.MethodGet, Path: "/skills/{skill}", Summary: "Skill detail: channels, overrides, the caller's permissions and availability", Tags: []string{skills}, Errors: []int{401, 404}}, handler.GetSkill)
	huma.Register(secured, huma.Operation{OperationID: "update-skill", Method: http.MethodPatch, Path: "/skills/{skill}", Summary: "Deprecate, list or set a successor (skills.skills.manage)", Tags: []string{skills}, Errors: []int{401, 403, 404, 415, 422}}, handler.UpdateSkill)
	huma.Register(secured, huma.Operation{OperationID: "delete-skill", Method: http.MethodDelete, Path: "/skills/{skill}", Summary: "Delete a skill with all its versions, grants and availability rules (skills.skills.manage)", Tags: []string{skills}, Errors: []int{401, 403, 404}}, handler.DeleteSkill)
	huma.Register(secured, huma.Operation{OperationID: "list-skill-audits", Method: http.MethodGet, Path: "/skills/{skill}/audits", Summary: "Audit records of a skill and its versions, newest first (skills.versions.write)", Tags: []string{skills}, Errors: []int{401, 403, 404, 422}}, handler.ListSkillAudits)
	huma.Register(secured, huma.Operation{OperationID: "list-versions", Method: http.MethodGet, Path: "/skills/{skill}/versions", Summary: "Versions; unreviewed, rejected and revoked versions need skills.versions.read", Tags: []string{skills}, Errors: []int{401, 404}}, handler.ListVersions)
	huma.Register(secured, huma.Operation{OperationID: "get-version", Method: http.MethodGet, Path: "/skills/{skill}/versions/{version}", Summary: "Version detail: frontmatter, file manifest, metadata, effective values and reviews", Tags: []string{skills}, Errors: []int{401, 404, 502}}, handler.GetVersion)
	huma.Register(secured, huma.Operation{OperationID: "set-override", Method: http.MethodPut, Path: "/skills/{skill}/overrides/{field}", Summary: "Override the domain, tags, requires or expanded questions; overrides stay in effect across versions (skills.versions.write)", Tags: []string{skills}, Errors: []int{401, 403, 404, 415, 422}}, handler.SetOverride)
	huma.Register(secured, huma.Operation{OperationID: "remove-override", Method: http.MethodDelete, Path: "/skills/{skill}/overrides/{field}", Summary: "Remove an override and fall back to the generated value (skills.versions.write)", Tags: []string{skills}, Errors: []int{401, 403, 404}}, handler.RemoveOverride)

	review := "Reviews"
	huma.Register(secured, huma.Operation{OperationID: "list-reviews", Method: http.MethodGet, Path: "/reviews", Summary: "Versions and public requests awaiting the caller's decision", Tags: []string{review}, Errors: []int{401}}, handler.ListReviews)
	huma.Register(secured, huma.Operation{OperationID: "review-version", Method: http.MethodPost, Path: "/skills/{skill}/versions/{version}/reviews", Summary: "Decide on a version awaiting review, or give platform review to a published version of a public skill that lacks it; skills.public.review decides for public skills, skills.versions.review for the rest", Tags: []string{review}, Errors: []int{401, 403, 404, 409, 415, 422}}, handler.ReviewVersion)
	huma.Register(secured, huma.Operation{OperationID: "set-visibility", Method: http.MethodPut, Path: "/skills/{skill}/visibility", Summary: "Change visibility; making a skill public is a request decided by a platform reviewer (skills.skills.manage)", Tags: []string{review}, Errors: []int{401, 403, 404, 415, 422}}, handler.SetVisibility)
	huma.Register(secured, huma.Operation{OperationID: "review-visibility", Method: http.MethodPost, Path: "/skills/{skill}/reviews", Summary: "Decide on a request to make a skill public, listing the reviewed versions when approving (skills.public.review)", Tags: []string{review}, Errors: []int{401, 403, 404, 409, 415, 422}}, handler.DecideVisibility)

	publish := "Publishing"
	huma.Register(secured, huma.Operation{OperationID: "move-channel", Method: http.MethodPut, Path: "/skills/{skill}/channels/{channel}", Summary: "Point a channel to a published version to release or roll back (skills.versions.write)", Tags: []string{publish}, Errors: []int{401, 403, 404, 409, 415, 422}}, handler.MoveChannel)
	huma.Register(secured, huma.Operation{OperationID: "remove-channel", Method: http.MethodDelete, Path: "/skills/{skill}/channels/{channel}", Summary: "Delete a channel (skills.versions.write)", Tags: []string{publish}, Errors: []int{401, 403, 404}}, handler.RemoveChannel)
	huma.Register(secured, huma.Operation{OperationID: "withdraw-version", Method: http.MethodPatch, Path: "/skills/{skill}/versions/{version}", Summary: "Yank (skills.versions.write) or revoke (skills.skills.manage) a version", Tags: []string{publish}, Errors: []int{401, 403, 404, 409, 415, 422}}, handler.WithdrawVersion)
	huma.Register(secured, huma.Operation{OperationID: "delete-version", Method: http.MethodDelete, Path: "/skills/{skill}/versions/{version}", Summary: "Delete a draft or rejected version (skills.versions.write)", Tags: []string{publish}, Errors: []int{401, 403, 404, 409}}, handler.DeleteVersion)
	huma.Register(secured, huma.Operation{OperationID: "erase-blob", Method: http.MethodDelete, Path: "/blobs/{digest}", Summary: "Erase content by digest for legal reasons: revoke every version of the owner that contains it, delete the object and refuse it from then on (skills.skills.manage on the platform)", Tags: []string{publish}, Errors: []int{401, 403, 404, 422, 502}}, handler.EraseBlob)

	huma.Register(secured, huma.Operation{OperationID: "upload", Method: http.MethodPost, Path: "/uploads", Summary: "Upload a zip to ingest, which needs skills.versions.write on the namespace; the same content returns the existing version", Tags: []string{"Ingestion"}, Errors: []int{401, 403, 404, 409, 413, 415, 422}, MaxBodyBytes: domain.ArchiveLimit, BodyReadTimeout: 2 * time.Minute}, handler.Upload)

	sources := "Sources"
	huma.Register(secured, huma.Operation{OperationID: "list-sources", Method: http.MethodGet, Path: "/sources", Summary: "Source bindings on namespaces where the caller has skills.sources.write", Tags: []string{sources}, Errors: []int{401}}, handler.ListSources)
	huma.Register(secured, huma.Operation{OperationID: "bind-source", Method: http.MethodPost, Path: "/sources", Summary: "Bind a branch and directory of a git repository to a namespace (skills.sources.write)", Tags: []string{sources}, Errors: []int{401, 403, 404, 409, 415, 422}, DefaultStatus: http.StatusCreated}, handler.BindSource)
	huma.Register(secured, huma.Operation{OperationID: "unbind-source", Method: http.MethodDelete, Path: "/sources/{id}", Summary: "Unbind a source; ingested versions stay (skills.sources.write)", Tags: []string{sources}, Errors: []int{401, 403, 404}}, handler.UnbindSource)
	huma.Register(secured, huma.Operation{OperationID: "sync-source", Method: http.MethodPost, Path: "/sources/{id}/sync", Summary: "Fetch the latest content of a source and ingest it now; 409 while the source is syncing (skills.sources.write)", Tags: []string{sources}, Errors: []int{401, 403, 404, 409, 502}}, handler.SyncSource)
	huma.Register(secured, huma.Operation{OperationID: "list-namespaces", Method: http.MethodGet, Path: "/namespaces", Summary: "Namespaces where the caller has skills.versions.write, with skill counts and the effective review setting", Tags: []string{sources}, Errors: []int{401}}, handler.ListNamespaces)

	availability := "Availability"
	huma.Register(secured, huma.Operation{OperationID: "list-availability", Method: http.MethodGet, Path: "/availability", Summary: "Availability rules of the caller's tenant and the caller's own choices", Tags: []string{availability}, Errors: []int{401}}, handler.ListAvailability)
	huma.Register(secured, huma.Operation{OperationID: "set-availability", Method: http.MethodPut, Path: "/availability", Summary: "Create or change a rule for the tenant or a group, or the caller's own choice on a skill (skills.availability.write)", Tags: []string{availability}, Errors: []int{401, 403, 404, 415, 422}}, handler.SetAvailability)
	huma.Register(secured, huma.Operation{OperationID: "delete-availability", Method: http.MethodDelete, Path: "/availability/{id}", Summary: "Delete a rule or the caller's own choice (skills.availability.write)", Tags: []string{availability}, Errors: []int{401, 403, 404}}, handler.DeleteAvailability)

	huma.Register(secured, huma.Operation{OperationID: "rebuild", Method: http.MethodPost, Path: "/rebuild", Summary: "Rebuild all derived data and vectors from metadata and content (skills.derived.rebuild)", Tags: []string{"Operations"}, Errors: []int{401, 403}, DefaultStatus: http.StatusAccepted}, handler.Rebuild)
}
