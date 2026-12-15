package models

import (
	"github.com/opendesign-os/skillroute/packages/go/protocol"
)

type TraceInput struct {
	DryRun bool `query:"dry_run" doc:"只返回结果，不写路由记录，用于调试"`
	Body   protocol.Task
}
