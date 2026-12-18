package protocol

import (
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type SkillQuery struct {
	After string `query:"after" doc:"Pagination cursor: URI of the last skill on the previous page"`
	Limit int32  `query:"limit" default:"50" minimum:"1" maximum:"100" doc:"Maximum number of skills on the page"`
}

type Skills struct {
	Skills []Manifest `json:"skills" doc:"Manifests on this page, sorted by URI"`
	Next   string     `json:"next,omitempty" doc:"Cursor for the next page, passed as after; set when the page is full and the index holds more skills after it, which may all be invisible to the caller, so the next page may be empty; omitted otherwise"`
}

type SkillPath struct {
	Skill   string `path:"skill" doc:"Skill URI without skill://, URL-encoded as a whole" example:"acme/billing/refunds"`
	Version string `query:"version" doc:"Version; defaults to the stable channel"`
}

func (p SkillPath) URI() string {
	return skill.URI(p.Skill)
}

type File struct {
	URI    string `json:"uri" example:"skill://acme/billing/refunds/SKILL.md" doc:"File URI: the skill URI, a slash and the path relative to the skill directory"`
	Digest string `json:"digest" doc:"sha256: and 64 hex digits of the file content; read-file returns it quoted as the ETag"`
	Size   int64  `json:"size" doc:"Size in bytes"`
}

type Manifest struct {
	URI         string         `json:"uri" example:"skill://acme/billing/refunds" doc:"Skill URI; the current one when the skill was requested by the old address of a moved namespace"`
	Version     string         `json:"version" doc:"Version ID, sha256: and 64 hex digits: the requested version, otherwise the one on the stable channel"`
	Frontmatter map[string]any `json:"frontmatter" doc:"Frontmatter as written"`
	Files       []File         `json:"files" doc:"Every file of the version, sorted by path"`
}

type Commands struct {
	Commands []string `json:"commands" doc:"All commands declared in scripts.yaml by skills visible to the caller, deduplicated and sorted"`
}
