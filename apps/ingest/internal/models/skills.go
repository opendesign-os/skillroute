package models

import (
	"encoding/json"
	"time"

	"github.com/opendesign-os/skillroute/apps/ingest/internal/domain"
)

type Output[T any] struct {
	Body T
}

type SkillPath struct {
	Skill string `path:"skill" doc:"去掉 skill:// 的技能 URI，整体 URL 编码" example:"acme/billing/refunds"`
}

func (p SkillPath) URI() string {
	return domain.URI(p.Skill)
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
	Description string   `json:"description"`
	Domain      string   `json:"domain"`
	Tags        []string `json:"tags"`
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
	Version string          `json:"version,omitempty"`
	Detail  json.RawMessage `json:"detail,omitempty"`
}

type EventQuery struct {
	After int64 `query:"after" doc:"分页游标：上一页最后一个事件的 id"`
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
	Mode     string `json:"mode" enum:"team,personal"`
	Database string `json:"database" doc:"数据库状态"`
}
