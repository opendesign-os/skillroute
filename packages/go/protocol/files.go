package protocol

import (
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type FilePath struct {
	File    string `path:"file" doc:"去掉 skill:// 的文件 URI，整体 URL 编码" example:"acme/billing/refunds/SKILL.md"`
	Version string `query:"version" doc:"版本号；不传时取 stable 通道"`
}

func (p FilePath) URI() string {
	return skill.URI(p.File)
}
