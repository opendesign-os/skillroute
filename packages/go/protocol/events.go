package protocol

import (
	"time"
)

type EventQuery struct {
	After int64 `query:"after" doc:"分页游标：上一页最后一个事件的 id"`
	Limit int32 `query:"limit" default:"100" minimum:"1" maximum:"500"`
}

type Event struct {
	ID      int64     `json:"id"`
	At      time.Time `json:"at"`
	Action  string    `json:"action" doc:"变更类型，如 channel、yank、revoke、visibility、status、derive"`
	URI     string    `json:"uri"`
	Version string    `json:"version,omitempty"`
}

type Events struct {
	Events []Event `json:"events"`
	Next   int64   `json:"next,omitempty" doc:"下一页的游标，作为 after 传入；为空表示没有下一页"`
}
