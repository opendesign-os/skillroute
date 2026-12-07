package models

import "github.com/opendesign-os/skillroute/libs/go/skill"

type FilePath struct {
	File    string `path:"file" doc:"去掉 skill:// 的文件 URI，整体 URL 编码" example:"acme/billing/refunds/SKILL.md"`
	Version string `query:"version" doc:"版本号；不传时取 stable 通道"`
}

func (p FilePath) URI() string {
	return skill.URI(p.File)
}

type Blob struct {
	ContentType  string `header:"Content-Type"`
	ETag         string `header:"ETag"`
	CacheControl string `header:"Cache-Control"`
	Body         []byte
}
