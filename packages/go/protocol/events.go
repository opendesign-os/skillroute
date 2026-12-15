package protocol

import (
	"time"
)

type EventQuery struct {
	After int64 `query:"after" doc:"Pagination cursor: id of the last event on the previous page"`
	Limit int32 `query:"limit" default:"100" minimum:"1" maximum:"500"`
}

type Event struct {
	ID      int64     `json:"id"`
	At      time.Time `json:"at"`
	Action  string    `json:"action" doc:"Change type, such as channel, yank, revoke, visibility, status or derive"`
	URI     string    `json:"uri"`
	Version string    `json:"version,omitempty"`
}

type Events struct {
	Events []Event `json:"events"`
	Next   int64   `json:"next,omitzero" doc:"Cursor for the next page, passed as after; empty when there is no next page"`
}
