package protocol

import (
	"time"
)

const (
	Revoke       = "revoke"
	Delete       = "delete"
	Move         = "move"
	Availability = "availability"
	Newest       = "desc"
)

type EventQuery struct {
	After int64  `query:"after" doc:"Pagination cursor: next from the previous page"`
	Limit int32  `query:"limit" default:"100" minimum:"1" maximum:"500" doc:"Maximum number of events read for the page, counting those skipped because the caller cannot see them"`
	Order string `query:"order" enum:"asc,desc" default:"asc" doc:"asc reads oldest first, for following changes incrementally; desc reads newest first, for showing recent changes"`
}

type Event struct {
	ID        int64     `json:"id" doc:"Event id, increasing in commit order; after and next are event ids"`
	CreatedAt time.Time `json:"created_at" doc:"When the change was recorded, RFC 3339"`
	Action    string    `json:"action" doc:"Change type: ingest, annotate, override, derive, update, status, request (public visibility requested or withdrawn), visibility, approve, reject, certify, channel, yank, revoke, move, delete or availability"`
	URI       string    `json:"uri,omitempty" doc:"Skill URI; absent for availability, which changes which skills are on for the caller's tenant"`
	Version   string    `json:"version,omitempty" doc:"ID of the version the change concerns, such as the version a channel moved to; absent for a removed channel, for changes to the whole skill and for availability"`
	Origin    string    `json:"origin,omitempty" doc:"Previous URI of a moved skill"`
}

type Events struct {
	Events []Event `json:"events" doc:"Events visible to the caller, by id ascending for order=asc and descending for order=desc"`
	Next   int64   `json:"next,omitzero" doc:"Cursor for the next page, passed as after; set whenever limit events were read, counting the ones the caller cannot see and skipped, so a page may hold fewer events and the next page may be empty; omitted when fewer were read"`
}
