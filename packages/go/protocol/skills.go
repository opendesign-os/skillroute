package protocol

import (
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type SkillQuery struct {
	After string `query:"after" doc:"分页游标：上一页最后一个技能的 URI"`
	Limit int32  `query:"limit" default:"50" minimum:"1" maximum:"100"`
}

type Skill struct {
	URI         string `json:"uri" example:"skill://acme/billing/refunds"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version" doc:"stable 通道指向的版本"`
}

type Skills struct {
	Skills []Skill `json:"skills"`
	Next   string  `json:"next,omitempty" doc:"下一页的游标；为空表示没有下一页"`
}

type SkillPath struct {
	Skill   string `path:"skill" doc:"去掉 skill:// 的技能 URI，整体 URL 编码" example:"acme/billing/refunds"`
	Version string `query:"version" doc:"版本号；不传时取 stable 通道"`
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
	Frontmatter map[string]any `json:"frontmatter" doc:"原样的 frontmatter"`
	Files       []File         `json:"files"`
}

type Commands struct {
	Commands []string `json:"commands" doc:"调用方可见的技能在 scripts.yaml 里声明的全部命令，去重排序"`
}
