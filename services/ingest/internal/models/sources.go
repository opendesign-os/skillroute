package models

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/opendesign-os/skillroute/packages/go/access"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
)

type Result struct {
	URI      string           `json:"uri"`
	Version  string           `json:"version,omitempty"`
	Label    string           `json:"label,omitempty" doc:"Label: metadata.version from the frontmatter"`
	State    string           `json:"state,omitempty"`
	Created  bool             `json:"created" doc:"false when the same content was ingested before"`
	Error    string           `json:"error,omitempty"`
	Findings []domain.Finding `json:"findings" doc:"Check results: error blocks ingestion; warning is advisory"`
}

type Results struct {
	Results []Result `json:"results"`
}

type Upload struct {
	Namespace string `query:"namespace" doc:"Target namespace, which needs write permission; defaults to the caller's own namespace" example:"acme/billing"`
	Channel   string `query:"channel" default:"stable" doc:"Channel moved after approval"`
}

type UploadInput struct {
	Upload
	RawBody []byte `contentType:"application/zip" doc:"zip with a skill at the root, or one skill in each top-level directory"`
}

type Source struct {
	ID        int64           `json:"id"`
	Kind      string          `json:"kind" enum:"git" doc:"Source kind"`
	Location  domain.Location `json:"location" doc:"Location in the source; fields depend on the kind: repo, ref and path for git"`
	Namespace string          `json:"namespace"`
	Channel   string          `json:"channel" doc:"Channel moved after approval"`
	Revision  string          `json:"revision,omitempty" doc:"Revision of the last sync: the commit for git"`
	Error     string          `json:"error,omitempty" doc:"Error of the last sync"`
	SyncedAt  time.Time       `json:"synced_at,omitzero" doc:"Time of the last sync"`
}

type Sources struct {
	Sources []Source `json:"sources"`
}

type SourceQuery struct {
	Namespace string `query:"namespace" doc:"Namespace prefix"`
}

type Binding struct {
	Kind      string          `json:"kind" enum:"git" doc:"Source kind"`
	Location  domain.Location `json:"location" doc:"Location in the source. For git: repo is the repository address (https or ssh), ref is the branch, and path is a directory in the repository that is a skill itself or holds one skill per subdirectory; omit it for the repository root" example:"{\"repo\": \"https://github.com/acme/skills.git\", \"ref\": \"main\", \"path\": \"skills\"}"`
	Namespace string          `json:"namespace" example:"acme/billing"`
	Channel   string          `json:"channel,omitempty" default:"stable" doc:"Channel moved after approval"`
}

type BindInput struct {
	Body Binding
}

type SourcePath struct {
	ID int64 `path:"id" doc:"Source ID"`
}

type PushInput struct {
	Kind    string      `path:"kind" doc:"Source kind" example:"git"`
	Header  http.Header `json:"-"`
	RawBody []byte      `contentType:"application/json"`
}

func (in *PushInput) Resolve(ctx huma.Context) []error {
	in.Header = http.Header{}
	ctx.EachHeader(func(name, value string) { in.Header.Add(name, value) })
	return nil
}

type Push struct {
	Sources []int64 `json:"sources" doc:"Sources to sync"`
}

type NamespacePath struct {
	Namespace string `path:"namespace" doc:"Namespace prefix, URL-encoded as a whole" example:"acme/billing"`
}

type GrantPath struct {
	NamespacePath
	Principal string `path:"principal" doc:"user:<user> or team:<org>/<team>, URL-encoded as a whole" example:"team:acme/billing"`
}

type Assignment struct {
	Role string `json:"role" enum:"read,write,admin"`
}

type GrantInput struct {
	GrantPath
	Body Assignment
}

type Grants struct {
	Grants []access.Grant `json:"grants"`
}

type Policy struct {
	Prefix string `json:"prefix" readOnly:"true" doc:"Prefix the rule is set on; empty for the default rule"`
	Review string `json:"review" enum:"manual,auto" doc:"manual: a person approves; auto: approved when the scan has no error; public skills are always manual"`
}

type PolicyInput struct {
	NamespacePath
	Body Policy
}

type Namespace struct {
	Prefix    string `json:"prefix" example:"acme/billing"`
	Role      string `json:"role" enum:"write,admin" doc:"Caller's role on this prefix"`
	Skills    int64  `json:"skills" doc:"Number of skills under the prefix"`
	Grants    int64  `json:"grants" doc:"Number of grants on the prefix and the prefixes below it"`
	Review    string `json:"review" enum:"manual,auto" doc:"Effective review policy"`
	Inherited bool   `json:"inherited" doc:"Whether the review policy is inherited from a parent prefix or the default rule"`
}

type Namespaces struct {
	Namespaces []Namespace `json:"namespaces"`
}
