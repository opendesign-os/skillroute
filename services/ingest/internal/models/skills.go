package models

import (
	"encoding/json"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type SkillPath struct {
	Skill string `path:"skill" doc:"去掉 skill:// 的技能 URI，整体 URL 编码" example:"acme/billing/refunds"`
}

func (p SkillPath) URI() string {
	return skill.URI(p.Skill)
}

type Skill struct {
	URI        string `json:"uri" example:"skill://acme/billing/refunds"`
	Visibility string `json:"visibility" enum:"public,internal,private"`
	Requested  string `json:"requested,omitempty" doc:"等待平台审核的可见性请求"`
	Status     string `json:"status" enum:"active,deprecated" doc:"deprecated 停用：仍可读取，不参与自动推荐"`
	Listed     bool   `json:"listed" doc:"是否出现在 skills/list 的部分列表里"`
	Successor  string `json:"successor,omitempty" doc:"改名或转移后的新 URI"`
}

type Listing struct {
	Skill
	Stable      string   `json:"stable,omitempty" doc:"stable 通道指向的版本"`
	Label       string   `json:"label,omitempty" doc:"stable 版本的版本号"`
	Description string   `json:"description"`
	Domain      string   `json:"domain"`
	Tags        []string `json:"tags"`
	Trigger     bool     `json:"trigger" doc:"stable 版本的 SKILL.md 有触发段（“何时使用”等标题下的内容）"`
}

type SkillQuery struct {
	Namespace string `query:"namespace" doc:"命名空间前缀，按整段匹配"`
	Q         string `query:"q" doc:"在 URI 和描述里查找"`
	Domain    string `query:"domain"`
	Tag       string `query:"tag"`
	After     string `query:"after" doc:"分页游标：上一页最后一个技能的 URI"`
	Limit     int32  `query:"limit" default:"50" minimum:"1" maximum:"100"`
}

type Skills struct {
	Skills []Listing `json:"skills"`
	Next   string    `json:"next,omitempty" doc:"下一页的游标；为空表示没有下一页"`
}

type Channel struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type SkillDetail struct {
	Skill
	Role      string                     `json:"role" enum:"none,read,write,admin" doc:"调用方在这个技能上的角色"`
	Channels  []Channel                  `json:"channels"`
	Certified []string                   `json:"certified" doc:"经平台审核员审核通过的版本；public 技能的通道只能指向这些版本"`
	Overrides map[string]json.RawMessage `json:"overrides" doc:"人工修正，按字段；换版本后继续生效"`
}

type SkillChange struct {
	Status    *string `json:"status,omitempty" enum:"active,deprecated" doc:"deprecated 停用：仍可读取，不参与自动推荐"`
	Listed    *bool   `json:"listed,omitempty" doc:"是否出现在 skills/list 的部分列表里"`
	Successor *string `json:"successor,omitempty" doc:"改名或转移后的新 URI，同时停用本技能；空字符串取消"`
}

type UpdateSkillInput struct {
	SkillPath
	Body SkillChange
}

type Event struct {
	ID      int64           `json:"id"`
	At      time.Time       `json:"at"`
	Actor   string          `json:"actor"`
	Action  string          `json:"action"`
	URI     string          `json:"uri,omitempty" doc:"技能 URI；授权、审核策略和来源绑定这类命名空间上的变更没有"`
	Version string          `json:"version,omitempty"`
	Label   string          `json:"label,omitempty" doc:"版本号；版本已删除或没有版本号时为空"`
	Detail  json.RawMessage `json:"detail,omitempty"`
}

type EventQuery struct {
	After int64 `query:"after" doc:"分页游标：上一页最后一个事件的 id；事件按时间倒序"`
	Limit int32 `query:"limit" default:"100" minimum:"1" maximum:"500"`
}

type EventsInput struct {
	SkillPath
	EventQuery
}

type Events struct {
	Events []Event `json:"events"`
	Next   int64   `json:"next,omitempty" doc:"下一页的游标，作为 after 传入；为空表示没有下一页"`
}

type FieldPath struct {
	SkillPath
	Field string `path:"field" enum:"domain,tags,requires,questions"`
}

type Override struct {
	Field string          `json:"field,omitempty" readOnly:"true"`
	Value json.RawMessage `json:"value" doc:"domain 是领域列表中的一个；tags、requires（技能 URI）、questions 是字符串数组"`
}

type OverrideInput struct {
	FieldPath
	Body Override
}

type Visibility struct {
	Visibility string `json:"visibility" enum:"public,internal,private" doc:"设为 public 需要平台审核：admin 发起请求，平台审核员审批；再次提交当前可见性撤回请求"`
}

type VisibilityInput struct {
	SkillPath
	Body Visibility
}

type Rebuild struct {
	Skills int `json:"skills" doc:"排队重建的技能数"`
}

type Health struct {
	Database string `json:"database" doc:"数据库状态"`
}

type Caller struct {
	User     string   `json:"user" doc:"用户名，也是用户自己的命名空间"`
	Orgs     []string `json:"orgs" doc:"所在的组织"`
	Teams    []string `json:"teams" doc:"所在的团队，写作 组织/团队"`
	Admins   []string `json:"admins" doc:"身份提供方分组映射来的 admin 前缀；* 表示平台管理员"`
	Reviewer bool     `json:"reviewer" doc:"是否平台审核员"`
}
