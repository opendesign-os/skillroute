package models

import (
	"time"

	"github.com/opendesign-os/skillroute/packages/go/protocol"
)

type CallFilter struct {
	MemberID string    `query:"member_id" json:"member_id,omitempty" doc:"Member the calls were made as"`
	SkillURI string    `query:"skill_uri" json:"skill_uri,omitempty" doc:"Skill URI, with or without skill://; a trailing * matches every skill under the prefix" example:"acme/billing/*"`
	Harness  string    `query:"harness" json:"harness,omitempty" doc:"Harness name, such as claude-code"`
	Client   string    `query:"client" json:"client,omitempty" doc:"OAuth client ID"`
	Method   string    `query:"method" json:"method,omitempty" enum:"route,list,get,read,feedback,gap"`
	Outcome  string    `query:"outcome" json:"outcome,omitempty" enum:"ok,not_found,forbidden,error"`
	Source   string    `query:"source" json:"source,omitempty" enum:"router,edge"`
	Since    time.Time `query:"since" json:"since,omitzero" doc:"Start of the time range, inclusive"`
	Until    time.Time `query:"until" json:"until,omitzero" doc:"End of the time range, exclusive; defaults to now"`
}

type CallQuery struct {
	CallFilter
	After int64  `query:"after" doc:"Pagination cursor: next from the previous page"`
	Order string `query:"order" enum:"asc,desc" default:"desc" doc:"desc pages newest first for the console; asc with after pulls new calls incrementally"`
	Limit int32  `query:"limit" default:"50" minimum:"1" maximum:"1000"`
}

type CallExport struct {
	CallFilter
	Format string `query:"format" enum:"csv,json" default:"csv"`
}

type Call struct {
	ID            int64     `json:"id" doc:"Assigned in commit order"`
	CreatedAt     time.Time `json:"created_at" doc:"Time of the call; for calls merged per minute, the first of them"`
	MemberID      string    `json:"member_id,omitempty" doc:"Member the call was made as; the impersonated member during impersonation"`
	PrincipalType string    `json:"principal_type" enum:"member,key,system" doc:"Who made the call: the member (the platform admin during impersonation), an API key, or system for gap rows"`
	PrincipalID   string    `json:"principal_id,omitempty"`
	Client        string    `json:"client,omitempty" doc:"OAuth client from the token"`
	Harness       string    `json:"harness,omitempty" doc:"Harness the host reports, from MCP clientInfo or the User-Agent; for reference only"`
	Source        string    `json:"source" enum:"router,edge" doc:"router: served by the router; edge: reported by Edge from its local cache, for reference only"`
	Method        string    `json:"method" enum:"route,list,get,read,feedback,gap" doc:"gap: calls dropped because the queue was full, counted in count"`
	SkillURI      string    `json:"skill_uri,omitempty"`
	VersionID     string    `json:"version_id,omitempty"`
	Paths         []string  `json:"paths" doc:"Files read, deduplicated, at most 50"`
	Outcome       string    `json:"outcome,omitempty" enum:"ok,not_found,forbidden,error"`
	Reason        string    `json:"reason,omitempty" enum:"missing,denied,off" doc:"Why not_found: missing (absent or not visible), denied (deny rule) or off (availability); only for readers on the tenant"`
	TraceID       string    `json:"trace_id,omitempty" doc:"Route record of the call"`
	Count         int64     `json:"count" doc:"Number of calls merged into this row"`
}

type Calls struct {
	Calls []Call `json:"calls"`
	Next  int64  `json:"next,omitzero" doc:"Cursor for the next page, passed as after; empty when there is no next page"`
}

type Facet struct {
	Field string `json:"field" enum:"method,outcome,source,harness,client,member_id,skill_uri"`
	Value string `json:"value" doc:"Value of the field; empty for calls without it"`
	Count int64  `json:"count" doc:"Number of calls"`
}

type Bucket struct {
	Start   time.Time `json:"start" doc:"Start of the bucket: a minute, an hour or a day, depending on the time range"`
	Outcome string    `json:"outcome" doc:"Outcome; empty for gap rows"`
	Count   int64     `json:"count" doc:"Number of calls"`
}

type Facets struct {
	Facets    []Facet  `json:"facets" doc:"Number of calls per value of each filter field"`
	Histogram []Bucket `json:"histogram" doc:"Number of calls per time bucket and outcome"`
}

type Download struct {
	ContentType string `header:"Content-Type"`
	Disposition string `header:"Content-Disposition"`
	Body        []byte
}

type ReportInput struct {
	Body protocol.Reports
}
