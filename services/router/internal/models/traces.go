package models

import (
	"github.com/opendesign-os/skillroute/packages/go/protocol"
)

type TraceInput struct {
	DryRun bool `query:"dry_run" doc:"When true, route without writing a route record or a call record and return a null id, for debugging and replay; defaults to false"`
	Body   protocol.Task
}
