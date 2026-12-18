package models

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
)

type Result struct {
	URI      string           `json:"uri" doc:"URI of the skill, from the namespace and the name in SKILL.md; when the checks fail, the directory name, or ? for a skill at the zip root, stands in for the name"`
	Version  string           `json:"version,omitempty" doc:"Version ID of the content; omitted when the skill failed its checks"`
	Label    string           `json:"label,omitempty" doc:"metadata.version from the frontmatter, for display only"`
	State    string           `json:"state,omitempty" doc:"State of the version after this request: draft for new content, or the current state of an existing version; omitted when error is set"`
	Created  bool             `json:"created" doc:"true when this request created the version; false when the same content was ingested before or the skill failed"`
	Error    string           `json:"error,omitempty" doc:"Why this skill was not ingested, such as failed checks, content that was revoked or erased, a metadata.version used by another version, a channel written by another source, or a storage failure; omitted on success"`
	Findings []domain.Finding `json:"findings" doc:"Check results for paths, limits, SKILL.md and scripts.yaml: error findings block ingestion, warnings are advisory and reported even when the skill is ingested"`
}

type Results struct {
	Results []Result `json:"results" doc:"One result per skill found, sorted by directory: the skill at the root of the zip or bound directory, or each top-level directory with a SKILL.md"`
}

type Upload struct {
	Namespace string `query:"namespace" doc:"Target namespace such as acme/billing, on which the caller needs skills.versions.write. Defaults to the caller's personal space, which the first upload creates" example:"acme/billing"`
	Channel   string `query:"channel" default:"stable" doc:"Channel moved to the version once it is published, such as stable or beta"`
}

type UploadInput struct {
	Upload
	RawBody []byte `contentType:"application/zip"`
}

type Update struct {
	URI     string
	Version string
	Channel string
	Files   []domain.Entry
	Remove  []string
}

type Source struct {
	ID        int64           `json:"id" readOnly:"true" doc:"Source ID assigned by the server"`
	Kind      string          `json:"kind" enum:"git" doc:"Source kind; git is currently the only kind that can be bound"`
	Location  domain.Location `json:"location" doc:"Location in the source. For git: repo is the repository address (https or ssh), ref is the branch, and path is a directory in the repository that is a skill itself or holds one skill per subdirectory; omit it for the repository root" example:"{\"repo\": \"https://github.com/acme/skills.git\", \"ref\": \"main\", \"path\": \"skills\"}"`
	Namespace string          `json:"namespace" doc:"Namespace the skills are ingested into, on which the caller needs skills.sources.write" example:"acme/billing"`
	Channel   string          `json:"channel,omitempty" default:"stable" doc:"Channel moved to each new version once it is published; a channel of a skill can be written by only one source"`
	Revision  string          `json:"revision,omitempty" readOnly:"true" doc:"Revision of the last sync: the commit for git; omitted before the first sync"`
	Error     string          `json:"error,omitempty" readOnly:"true" doc:"Error of the last sync, such as a failed fetch or one line per skill that failed; omitted when the last sync succeeded"`
	SyncedAt  time.Time       `json:"synced_at,omitzero" readOnly:"true" doc:"When the last finished sync started, whether or not it succeeded; omitted before the first sync"`
}

type Sources struct {
	Sources []Source `json:"sources" doc:"Source bindings with the result of their last sync"`
}

type SourceQuery struct {
	Namespace string `query:"namespace" doc:"Only sources bound to this namespace or below it, matched by whole path segments"`
}

type BindInput struct {
	Body Source
}

type SourcePath struct {
	ID int64 `path:"id" doc:"Source ID, as returned by bind-source and list-sources"`
}

type PushInput struct {
	Kind    string      `path:"kind" doc:"Source kind that sent the webhook; git is currently the only kind that accepts webhooks" example:"git"`
	Header  http.Header `json:"-"`
	RawBody []byte      `contentType:"application/json"`
}

func (in *PushInput) Resolve(ctx huma.Context) []error {
	in.Header = http.Header{}
	ctx.EachHeader(func(name, value string) { in.Header.Add(name, value) })
	return nil
}

type Push struct {
	Sources []int64 `json:"sources" doc:"IDs of the bound sources whose repository and branch match the push, each queued for a sync; empty when none match"`
}

type Namespace struct {
	Path   string `json:"path" doc:"Slug path of the namespace, starting with the tenant slug, such as acme/billing or acme/~alice" example:"acme/billing"`
	Name   string `json:"name" doc:"Display name of the namespace, or its slug when it has none"`
	Type   string `json:"type" doc:"Node type: tenant, a namespace type such as department, or personal"`
	Skills int64  `json:"skills" doc:"Number of skills directly in the namespace, not counting namespaces below it"`
	Review string `json:"review" enum:"manual,auto" doc:"Effective review setting skills.review: manual needs a decision from someone with skills.versions.review, auto publishes versions of non-public skills whose scan found no errors. Personal spaces use auto"`
}

type Namespaces struct {
	Namespaces []Namespace `json:"namespaces" doc:"Namespaces sorted by path"`
}
