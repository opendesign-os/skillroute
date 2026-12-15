package models

import (
	"encoding/json"
	"time"

	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type VersionPath struct {
	SkillPath
	Version string `path:"version" doc:"版本号" example:"sha256:91ab0c…"`
}

type Version struct {
	ID        string        `json:"id" doc:"版本号：文件清单的 sha256"`
	Label     string        `json:"label,omitempty" doc:"frontmatter 的 metadata.version，只用于展示"`
	State     string        `json:"state" enum:"draft,review,published,rejected,yanked,revoked"`
	Source    domain.Origin `json:"source"`
	CreatedBy string        `json:"created_by"`
	CreatedAt time.Time     `json:"created_at"`
}

type Versions struct {
	Versions []Version `json:"versions"`
}

type Review struct {
	Kind    string          `json:"kind" enum:"duplicates,scan,decision,platform,visibility"`
	Verdict string          `json:"verdict" enum:"pass,warn,fail,approved,rejected"`
	Detail  json.RawMessage `json:"detail"`
	Actor   string          `json:"actor"`
	At      time.Time       `json:"at"`
}

type VersionDetail struct {
	Version
	Frontmatter map[string]any     `json:"frontmatter" doc:"原样的 frontmatter"`
	Manifest    []skill.File       `json:"manifest"`
	Channels    []string           `json:"channels" doc:"指向这个版本的通道"`
	Annotation  *domain.Annotation `json:"annotation,omitempty" doc:"作者声明、规则推断和模型生成合并后的领域、标签、依赖和扩展问法；还没生成时为空"`
	Effective   domain.Effective   `json:"effective" doc:"生效值：有人工修正用修正，否则用合并的结果"`
	Conflicts   []string           `json:"conflicts" doc:"人工修正与本版本生成结果不一致的字段，需要复核"`
	Reviews     []Review           `json:"reviews"`
}

type Withdrawal struct {
	State string `json:"state" enum:"yanked,revoked" doc:"yanked 下架（write）：离开通道和路由，按版本号仍可读取；revoked 撤回（admin）：任何读取都拒绝"`
}

type WithdrawInput struct {
	VersionPath
	Body Withdrawal
}

type Decision struct {
	Decision string `json:"decision" enum:"approved,rejected"`
	Comment  string `json:"comment,omitempty" maxLength:"2000"`
}

type DecideVersionInput struct {
	VersionPath
	Body Decision
}

type Clearance struct {
	Decision string   `json:"decision" enum:"approved,rejected"`
	Comment  string   `json:"comment,omitempty" maxLength:"2000"`
	Versions []string `json:"versions,omitempty" maxItems:"100" doc:"审核过、随请求一并通过平台审核的已发布版本；通过时每个通道指向的版本都要在里面，否则返回 409，需要重新查看后再审批"`
}

type DecideSkillInput struct {
	SkillPath
	Body Clearance
}

type Approval struct {
	URI        string    `json:"uri"`
	Version    string    `json:"version,omitempty" doc:"待审核的版本；为空表示把技能设为 public 的请求"`
	Label      string    `json:"label,omitempty" doc:"待审核版本的版本号"`
	Visibility string    `json:"visibility" enum:"public,internal,private" doc:"版本所属技能的可见性，或请求的可见性"`
	Scan       string    `json:"scan,omitempty" enum:"pass,warn,fail" doc:"待审核版本的扫描结论"`
	CreatedBy  string    `json:"created_by" doc:"提交版本或请求的人"`
	CreatedAt  time.Time `json:"created_at" doc:"提交时间"`
}

type Approvals struct {
	Approvals []Approval `json:"approvals"`
}

type ChannelPath struct {
	SkillPath
	Channel string `path:"channel" example:"stable"`
}

type Target struct {
	Version string `json:"version" doc:"已发布的版本号"`
}

type ChannelInput struct {
	ChannelPath
	Body Target
}
