package models

import (
	"time"

	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/access"
)

type Result struct {
	URI      string           `json:"uri"`
	Version  string           `json:"version,omitempty"`
	Label    string           `json:"label,omitempty" doc:"版本号，即 frontmatter 的 metadata.version"`
	State    string           `json:"state,omitempty"`
	Created  bool             `json:"created" doc:"false 表示同样的内容已经入库过"`
	Error    string           `json:"error,omitempty"`
	Findings []domain.Finding `json:"findings" doc:"校验结果：error 阻止入库，warning 只提示"`
}

type Results struct {
	Results []Result `json:"results"`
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
	ID        int64           `json:"id"`
	Kind      string          `json:"kind" enum:"git" doc:"来源类型"`
	Location  domain.Location `json:"location" doc:"来源的位置，字段随类型而定：git 是 repo、ref、path"`
	Namespace string          `json:"namespace"`
	Channel   string          `json:"channel" doc:"审核通过后移动的通道"`
	Revision  string          `json:"revision,omitempty" doc:"最近一次同步的修订号：git 是 commit"`
	Error     string          `json:"error,omitempty" doc:"最近一次同步的错误"`
	SyncedAt  time.Time       `json:"synced_at,omitzero" doc:"最近一次同步的时间"`
}

type Sources struct {
	Sources []Source `json:"sources"`
}

type SourceQuery struct {
	Namespace string `query:"namespace" doc:"命名空间前缀"`
}

type Binding struct {
	Kind      string          `json:"kind" enum:"git" doc:"来源类型"`
	Location  domain.Location `json:"location" doc:"来源的位置。git：repo 是仓库地址（https 或 ssh），ref 是分支，path 是仓库里的目录（本身是技能，或者每个子目录是一个技能；省略表示仓库根目录）" example:"{\"repo\": \"https://github.com/acme/skills.git\", \"ref\": \"main\", \"path\": \"skills\"}"`
	Namespace string          `json:"namespace" example:"acme/billing"`
	Channel   string          `json:"channel,omitempty" default:"stable" doc:"审核通过后移动的通道"`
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
	Grants []access.Grant `json:"grants"`
}

type Policy struct {
	Prefix string `json:"prefix" readOnly:"true" doc:"规则所在的前缀；为空表示默认规则"`
	Review string `json:"review" enum:"manual,auto" doc:"manual 人工审批，auto 扫描没有 error 时自动通过；public 技能总是人工"`
}

type PolicyInput struct {
	NamespacePath
	Body Policy
}

type Namespace struct {
	Prefix    string `json:"prefix" example:"acme/billing"`
	Role      string `json:"role" enum:"write,admin" doc:"调用方在这个前缀上的角色"`
	Skills    int64  `json:"skills" doc:"前缀下的技能数"`
	Grants    int64  `json:"grants" doc:"前缀及其下级前缀上的授权数"`
	Review    string `json:"review" enum:"manual,auto" doc:"生效的审核策略"`
	Inherited bool   `json:"inherited" doc:"审核策略继承自上级前缀或默认规则"`
}

type Namespaces struct {
	Namespaces []Namespace `json:"namespaces"`
}
