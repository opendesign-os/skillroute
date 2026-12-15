package models

import (
	"encoding/json"
	"time"

	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
)

type VersionPath struct {
	SkillPath
	Version string `path:"version" doc:"Version" example:"sha256:91ab0c…"`
}

type Version struct {
	ID        string        `json:"id" doc:"Version: sha256 of the file manifest"`
	Label     string        `json:"label,omitempty" doc:"metadata.version from the frontmatter, for display only"`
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
	Frontmatter map[string]any     `json:"frontmatter" doc:"Frontmatter as written"`
	Manifest    []skill.File       `json:"manifest"`
	Channels    []string           `json:"channels" doc:"Channels pointing to this version"`
	Annotation  *domain.Annotation `json:"annotation,omitempty" doc:"Domain, tags, requires and expanded questions merged from author declarations, rule inference and model generation; empty until generated"`
	Effective   domain.Effective   `json:"effective" doc:"Effective values: the override when present, otherwise the merged result"`
	Conflicts   []string           `json:"conflicts" doc:"Fields whose override differs from what this version generated; they need another look"`
	Reviews     []Review           `json:"reviews"`
}

type Withdrawal struct {
	State string `json:"state" enum:"yanked,revoked" doc:"yanked (write): leaves channels and routing but stays readable by version; revoked (admin): every read is refused"`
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
	Versions []string `json:"versions,omitempty" maxItems:"100" doc:"Reviewed published versions that pass platform review with the request; when approving, the version of every channel must be listed, otherwise 409 asks for another look"`
}

type DecideSkillInput struct {
	SkillPath
	Body Clearance
}

type Approval struct {
	URI        string    `json:"uri"`
	Version    string    `json:"version,omitempty" doc:"Version awaiting review; empty for a request to make the skill public"`
	Label      string    `json:"label,omitempty" doc:"Label of the version awaiting review"`
	Visibility string    `json:"visibility" enum:"public,internal,private" doc:"Visibility of the version's skill, or the requested visibility"`
	Scan       string    `json:"scan,omitempty" enum:"pass,warn,fail" doc:"Scan verdict of the version awaiting review"`
	CreatedBy  string    `json:"created_by" doc:"Who submitted the version or request"`
	CreatedAt  time.Time `json:"created_at" doc:"When it was submitted"`
}

type Approvals struct {
	Approvals []Approval `json:"approvals"`
}

type ChannelPath struct {
	SkillPath
	Channel string `path:"channel" example:"stable"`
}

type Target struct {
	Version string `json:"version" doc:"Published version"`
}

type ChannelInput struct {
	ChannelPath
	Body Target
}
