package models

import (
	"github.com/opendesign-os/skillroute/packages/go/protocol"
)

type TraceInput struct {
	DryRun bool `query:"dry_run" doc:"Return the result without writing a route record, for debugging"`
	Body   protocol.Task
}
