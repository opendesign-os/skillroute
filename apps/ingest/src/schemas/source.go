package schemas

import (
	"time"

	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
)

type Outcome struct {
	URI      string                  `json:"uri"`
	Version  string                  `json:"version,omitempty"`
	State    string                  `json:"state,omitempty"`
	Created  bool                    `json:"created" doc:"false 表示同样的内容已经入库过"`
	Error    string                  `json:"error,omitempty"`
	Findings []value_objects.Finding `json:"findings" doc:"校验结果：error 阻止入库，warning 只提示"`
}

type Outcomes struct {
	Outcomes []Outcome `json:"outcomes"`
}

type Upload struct {
	Namespace string `query:"namespace" doc:"目标命名空间，需要 write 权限；默认是调用方自己的命名空间" example:"acme/billing"`
	Channel   string `query:"channel" default:"stable" doc:"审核通过后移动的通道"`
}

type UploadInput struct {
	Upload
	RawBody []byte `contentType:"application/zip" doc:"zip：技能在根目录，或者每个技能一个顶层目录"`
}

type Source struct {
	ID        int64     `json:"id"`
	Repo      string    `json:"repo"`
	Ref       string    `json:"ref" doc:"绑定的分支"`
	Path      string    `json:"path" doc:"仓库里的目录：本身是技能，或者每个子目录是一个技能；空表示仓库根目录"`
	Namespace string    `json:"namespace"`
	Channel   string    `json:"channel" doc:"审核通过后移动的通道"`
	Head      string    `json:"head,omitempty" doc:"最近一次同步的 commit"`
	Error     string    `json:"error,omitempty" doc:"最近一次同步的错误"`
	SyncedAt  time.Time `json:"synced_at,omitzero" doc:"最近一次同步的时间"`
}

type Sources struct {
	Sources []Source `json:"sources"`
}

type SourceQuery struct {
	Namespace string `query:"namespace" doc:"命名空间前缀"`
}

type Binding struct {
	Repo      string `json:"repo" doc:"仓库地址，https 或 ssh" example:"https://github.com/acme/skills.git"`
	Ref       string `json:"ref" doc:"分支" example:"main"`
	Path      string `json:"path,omitempty" doc:"仓库里的目录：本身是技能，或者每个子目录是一个技能；空表示仓库根目录" example:"skills"`
	Namespace string `json:"namespace" example:"acme/billing"`
	Channel   string `json:"channel,omitempty" default:"stable" doc:"审核通过后移动的通道"`
}

type BindInput struct {
	Body Binding
}

type SourcePath struct {
	ID int64 `path:"id" doc:"来源 ID"`
}

type PushInput struct {
	Signature string `header:"X-Hub-Signature-256" doc:"GitHub、Gitea、Forgejo：sha256=<HMAC-SHA256>"`
	Token     string `header:"X-Gitlab-Token" doc:"GitLab：webhook 密钥"`
	RawBody   []byte `contentType:"application/json"`
}

type Push struct {
	Sources []int64 `json:"sources" doc:"要同步的来源"`
}

type NamespacePath struct {
	Namespace string `path:"namespace" doc:"命名空间前缀，整体 URL 编码" example:"acme/billing"`
}

type GrantPath struct {
	NamespacePath
	Principal string `path:"principal" doc:"user:<用户名> 或 team:<组织>/<团队>，整体 URL 编码" example:"team:acme/billing"`
}

type Assignment struct {
	Role string `json:"role" enum:"read,write,admin"`
}

type GrantInput struct {
	GrantPath
	Body Assignment
}

type Grants struct {
	Grants []value_objects.Grant `json:"grants"`
}

type Policy struct {
	Prefix string `json:"prefix" readOnly:"true" doc:"规则所在的前缀；为空表示默认规则"`
	Review string `json:"review" enum:"manual,auto" doc:"manual 人工审批，auto 扫描没有 error 时自动通过；public 技能总是人工"`
}

type PolicyInput struct {
	NamespacePath
	Body Policy
}
