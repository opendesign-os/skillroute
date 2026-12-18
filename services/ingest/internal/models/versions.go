package models

import (
	"encoding/json"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
)

type VersionPath struct {
	SkillPath
	Version string `path:"version" doc:"Version ID: sha256: followed by 64 lowercase hex digits, as listed by list-versions" example:"sha256:91ab0c…"`
}

type Version struct {
	ID        string        `json:"id" doc:"Version ID: sha256: and 64 hex digits, the digest of the file manifest (the path, size and digest of every file), so identical files always give the same ID"`
	Label     string        `json:"label,omitempty" doc:"metadata.version from the frontmatter, for display only; unique within a skill and omitted when not set"`
	State     string        `json:"state" enum:"draft,review,published,rejected,yanked,revoked" doc:"draft: ingested, metadata generation, duplicate check and scan pending; review: awaiting a decision; published: approved, channels can point to it; rejected: turned down by a reviewer; yanked: taken off channels and routing but still readable by ID; revoked: every read refused and the content barred from ingestion"`
	Source    domain.Origin `json:"source" doc:"Where the version came from: the source kind (zip or git), the ID of the bound source, its location and revision, the skill's path in it, and the channel to move after approval"`
	CreatedBy string        `json:"created_by" doc:"Who ingested the version: the uploader's account ID, the principal of a key without an account such as key:<id>, or source:<id> for a bound source"`
	CreatedAt time.Time     `json:"created_at" doc:"When the version was first ingested"`
}

type Versions struct {
	Versions []Version `json:"versions" doc:"Versions newest first; draft, review, rejected and revoked versions appear only for callers who may inspect them"`
}

type Review struct {
	Kind      string          `json:"kind" enum:"duplicates,scan,decision,platform,visibility" doc:"duplicates: near-duplicate check by the encoder; scan: automatic content scan; decision: review decision on a version of a non-public skill; platform: platform review of a version of a public skill; visibility: decision on a request to make the skill public"`
	Verdict   string          `json:"verdict" enum:"pass,warn,fail,approved,rejected" doc:"pass, warn or fail for duplicates and scan: warn when near duplicates or only warnings were found, fail when the scan found errors; approved or rejected for decision, platform and visibility"`
	Detail    json.RawMessage `json:"detail" doc:"JSON that depends on kind: the near-duplicate skills with their similarity for duplicates, the findings for scan, the comment for decision and platform, and the requested visibility, comment and covered versions for visibility"`
	CreatedBy string          `json:"created_by" doc:"Who recorded the review: the reviewer's account ID, the principal of a key, or system for automatic checks and automatic approval"`
	CreatedAt time.Time       `json:"created_at" doc:"When the review was recorded"`
}

type VersionDetail struct {
	Version
	Frontmatter map[string]any     `json:"frontmatter,omitempty" doc:"Frontmatter of SKILL.md as written by the author; absent for revoked versions"`
	Manifest    []skill.File       `json:"manifest" doc:"Files of the version sorted by path, each with its sha256 digest and size in bytes; empty for revoked versions"`
	Channels    []string           `json:"channels" doc:"Names of the channels pointing to this version; empty for revoked versions"`
	Annotation  *domain.Annotation `json:"annotation,omitempty" doc:"Domain, tags, requires and expanded questions merged from author declarations, rule inference and model generation, with the origin of each requirement; absent until generated and for revoked versions"`
	Effective   domain.Effective   `json:"effective" doc:"Values in effect for this version: each field's override when set, otherwise the merged result, where requires lists only resolved skill URIs. Empty for revoked versions"`
	Conflicts   []string           `json:"conflicts" doc:"Fields whose override differs from what this version generated, so the override needs another look; empty when there is none"`
	Reviews     []Review           `json:"reviews" doc:"Automatic checks and decisions on this version, oldest first"`
}

type Withdrawal struct {
	State string `json:"state" enum:"yanked,revoked" doc:"yanked (skills.versions.write, from published): removed from every channel and from routing but still readable by ID; revoked (skills.skills.manage, from published or yanked): removed from every channel, every read refused, and the same content can never be ingested again under the owner"`
}

type WithdrawInput struct {
	VersionPath
	Body Withdrawal
}

type Decision struct {
	Decision string `json:"decision" enum:"approved,rejected" doc:"approved publishes a version in review and moves its channel, or records platform approval for a published version of a public skill; rejected marks a version in review rejected, or records a platform rejection"`
	Comment  string `json:"comment,omitempty" maxLength:"2000" doc:"Optional comment, kept with the review and in the audit log"`
}

type DecideVersionInput struct {
	VersionPath
	Body Decision
}

type Clearance struct {
	Decision string   `json:"decision" enum:"approved,rejected" doc:"approved makes the skill public; rejected drops the request and keeps the current visibility"`
	Comment  string   `json:"comment,omitempty" maxLength:"2000" doc:"Optional comment, kept with the review and in the audit log"`
	Versions []string `json:"versions,omitempty" maxItems:"100" doc:"Reviewed published versions that pass platform review with the request; when approving, the version of every channel must be listed, otherwise 409 asks for another look. Ignored when rejecting"`
}

type DecideSkillInput struct {
	SkillPath
	Body Clearance
}

type Approval struct {
	URI        string    `json:"uri" doc:"URI of the skill"`
	Version    string    `json:"version,omitempty" doc:"ID of the version awaiting review; omitted for a request to make the skill public"`
	Label      string    `json:"label,omitempty" doc:"metadata.version of the version awaiting review, for display only"`
	Visibility string    `json:"visibility" enum:"public,internal,private" doc:"Visibility of the version's skill, or the requested visibility"`
	Scan       string    `json:"scan,omitempty" enum:"pass,warn,fail" doc:"Verdict of the latest scan of the version awaiting review; omitted for requests"`
	CreatedBy  string    `json:"created_by" doc:"Account ID or principal that submitted the version or request"`
	CreatedAt  time.Time `json:"created_at" doc:"When the version was ingested or the request was made"`
}

type Approvals struct {
	Approvals []Approval `json:"approvals" doc:"Versions awaiting review, oldest first and at most 500, followed for platform reviewers by pending requests to make skills public, oldest first"`
}

type ChannelPath struct {
	SkillPath
	Channel string `path:"channel" doc:"Channel name such as stable or beta: up to 32 lowercase letters and digits, separated by single dots, underscores or hyphens" example:"stable"`
}

type Target struct {
	Version string `json:"version" doc:"ID of a published version of this skill; for a public skill the version also needs platform review"`
}

type ChannelInput struct {
	ChannelPath
	Body Target
}

type BlobPath struct {
	Digest string `path:"digest" pattern:"^sha256:[0-9a-f]{64}$" doc:"sha256 digest of the content of one file, as listed in version manifests" example:"sha256:3fa1…"`
	Owner  string `query:"owner" required:"true" doc:"Owner whose copy is erased: a tenant slug, or tenant/~username for a personal space. Content is stored per owner, so other owners keep their copies" example:"acme"`
}

type Revocation struct {
	URI     string `json:"uri" doc:"URI of the skill"`
	Version string `json:"version" doc:"ID of the revoked version"`
}

type Erasure struct {
	Revoked []Revocation `json:"revoked" doc:"Versions of the owner revoked because they contain the content; versions that were already revoked are not listed"`
}
