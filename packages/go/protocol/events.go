package protocol

import (
	"time"
)

const (
	Revoke       = "revoke"
	Delete       = "delete"
	Move         = "move"
	Availability = "availability"
)

type EventQuery struct {
	After int64 `query:"after" doc:"Pagination cursor: next from the previous page"`
	Limit int32 `query:"limit" default:"100" minimum:"1" maximum:"500"`
}

type Event struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	Action    string    `json:"action" doc:"Change type, such as channel, yank, revoke, delete, move, visibility, status, derive or availability"`
	URI       string    `json:"uri,omitempty" doc:"Skill URI; absent for availability, which changes which skills are on for the caller's tenant"`
	Version   string    `json:"version,omitempty"`
	Origin    string    `json:"origin,omitempty" doc:"Previous URI of a moved skill"`
}

type Events struct {
	Events []Event `json:"events"`
	Next   int64   `json:"next,omitzero" doc:"Cursor for the next page, passed as after; events the caller cannot see are skipped, so a page may hold fewer events; empty when there is no next page"`
}
