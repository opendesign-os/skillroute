package protocol

import (
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type FilePath struct {
	File    string `path:"file" doc:"File URI without skill://, URL-encoded as a whole" example:"acme/billing/refunds/SKILL.md"`
	Version string `query:"version" doc:"Version; defaults to the stable channel"`
}

func (p FilePath) URI() string {
	return skill.URI(p.File)
}
