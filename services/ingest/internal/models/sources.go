package models

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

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
	Namespace string `query:"namespace" doc:"Target namespace, which needs skills.versions.write; defaults to the caller's personal space" example:"acme/billing"`
	Channel   string `query:"channel" default:"stable" doc:"Channel moved after approval"`
}

type UploadInput struct {
	Upload
	RawBody []byte `contentType:"application/zip" doc:"zip with a skill at the root, or one skill in each top-level directory"`
}

type Source struct {
	ID        int64           `json:"id" readOnly:"true"`
	Kind      string          `json:"kind" enum:"git" doc:"Source kind"`
	Location  domain.Location `json:"location" doc:"Location in the source. For git: repo is the repository address (https or ssh), ref is the branch, and path is a directory in the repository that is a skill itself or holds one skill per subdirectory; omit it for the repository root" example:"{\"repo\": \"https://github.com/acme/skills.git\", \"ref\": \"main\", \"path\": \"skills\"}"`
	Namespace string          `json:"namespace" example:"acme/billing"`
	Channel   string          `json:"channel,omitempty" default:"stable" doc:"Channel moved after approval"`
	Revision  string          `json:"revision,omitempty" readOnly:"true" doc:"Revision of the last sync: the commit for git"`
	Error     string          `json:"error,omitempty" readOnly:"true" doc:"Error of the last sync"`
	SyncedAt  time.Time       `json:"synced_at,omitzero" readOnly:"true" doc:"Time of the last sync"`
}

type Sources struct {
	Sources []Source `json:"sources"`
}

type SourceQuery struct {
	Namespace string `query:"namespace" doc:"Namespace, matched by whole segments"`
}

type BindInput struct {
	Body Source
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

type Namespace struct {
	Path   string `json:"path" example:"acme/billing"`
	Name   string `json:"name"`
	Type   string `json:"type" doc:"Node type: tenant, a namespace type such as department, or personal"`
	Skills int64  `json:"skills" doc:"Number of skills directly in the namespace"`
	Review string `json:"review" enum:"manual,auto" doc:"Effective review setting skills.review"`
}

type Namespaces struct {
	Namespaces []Namespace `json:"namespaces"`
}
