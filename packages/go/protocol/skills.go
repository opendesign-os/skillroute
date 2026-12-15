package protocol

import (
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type SkillQuery struct {
	After string `query:"after" doc:"Pagination cursor: URI of the last skill on the previous page"`
	Limit int32  `query:"limit" default:"50" minimum:"1" maximum:"100"`
}

type Skill struct {
	URI         string `json:"uri" example:"skill://acme/billing/refunds"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version" doc:"Version the stable channel points to"`
}

type Skills struct {
	Skills []Skill `json:"skills"`
	Next   string  `json:"next,omitempty" doc:"Cursor for the next page; empty when there is no next page"`
}

type SkillPath struct {
	Skill   string `path:"skill" doc:"Skill URI without skill://, URL-encoded as a whole" example:"acme/billing/refunds"`
	Version string `query:"version" doc:"Version; defaults to the stable channel"`
}

func (p SkillPath) URI() string {
	return skill.URI(p.Skill)
}

type File struct {
	URI    string `json:"uri" example:"skill://acme/billing/refunds/SKILL.md"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}

type Manifest struct {
	URI         string         `json:"uri"`
	Version     string         `json:"version"`
	Frontmatter map[string]any `json:"frontmatter" doc:"Frontmatter as written"`
	Files       []File         `json:"files"`
}

type Commands struct {
	Commands []string `json:"commands" doc:"All commands declared in scripts.yaml by skills visible to the caller, deduplicated and sorted"`
}
