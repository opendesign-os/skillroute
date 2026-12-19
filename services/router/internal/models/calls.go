package models

import (
	"time"

	"github.com/opendesign-os/skillroute/packages/go/protocol"
)

type CallFilter struct {
	MemberID   string    `query:"member_id" json:"member_id,omitempty" doc:"Only calls made as this member, by member ID (a UUID); during impersonation that is the impersonated member"`
	SkillURI   string    `query:"skill_uri" json:"skill_uri,omitempty" doc:"Only calls about this skill, by URI with or without skill://; matched exactly, or with a trailing * as a prefix covering every skill under it" example:"acme/billing/*"`
	Harness    string    `query:"harness" json:"harness,omitempty" doc:"Only calls from this harness, by its name without version, such as claude-code"`
	Client     string    `query:"client" json:"client,omitempty" doc:"Only calls made with tokens of this OAuth client ID, such as skillroute-edge or skillroute-console"`
	Method     string    `query:"method" json:"method,omitempty" enum:"route,list,get,read,feedback,gap" doc:"Only calls of this method: route (routing a task), list (listing skills), get (reading a manifest), read (reading a file), feedback (recording an outcome) or gap (calls dropped because the queue was full)"`
	Outcome    string    `query:"outcome" json:"outcome,omitempty" enum:"ok,not_found,forbidden,error" doc:"Only calls with this outcome: ok (succeeded), not_found (absent or unusable for the caller), forbidden (permission missing) or error (internal or upstream failure)"`
	Source     string    `query:"source" json:"source,omitempty" enum:"router,edge" doc:"Only calls served by the router itself (router) or reported by Edge from its local cache (edge)"`
	Entrypoint string    `query:"entrypoint" json:"entrypoint,omitempty" enum:"mcp,web,api" doc:"Only calls that came in this way: mcp (an MCP client, through /mcp or Edge), web (the console) or api (any other use of the API)"`
	Since      time.Time `query:"since" json:"since,omitzero" doc:"Start of the time range as an RFC 3339 time, inclusive; no lower bound when omitted"`
	Until      time.Time `query:"until" json:"until,omitzero" doc:"End of the time range as an RFC 3339 time, exclusive; defaults to one minute after the current time"`
}

type CallQuery struct {
	CallFilter
	After int64  `query:"after" doc:"Pagination cursor: next from the previous page, a call id; desc then returns calls with a smaller id and asc calls with a larger id; omitted or 0 starts at the newest call for desc and the oldest for asc"`
	Order string `query:"order" enum:"asc,desc" default:"desc" doc:"desc lists calls by id from newest to oldest, for paging in the console; asc lists them by increasing id, so passing the last id seen as after pulls new calls incrementally"`
	Limit int32  `query:"limit" default:"50" minimum:"1" maximum:"1000" doc:"Maximum number of calls on the page"`
}

type CallExport struct {
	CallFilter
	Format string `query:"format" enum:"csv,json" default:"csv" doc:"File format: csv has a header row and one row per call, with paths as a JSON array and times in RFC 3339 UTC; json is a Calls object without next"`
}

type Call struct {
	ID            int64     `json:"id" doc:"Call record id, assigned in commit order; passed as after when paging"`
	CreatedAt     time.Time `json:"created_at" doc:"Time of the call, RFC 3339; for a row merging calls of the same minute, the time of the first of them"`
	MemberID      string    `json:"member_id,omitempty" doc:"Member ID (a UUID) the call was made as, the impersonated member during impersonation; absent for tenant and system API keys and for gap rows"`
	PrincipalType string    `json:"principal_type" enum:"member,key,system" doc:"Who made the call: the member (the system admin during impersonation), an API key, or system for gap rows"`
	PrincipalID   string    `json:"principal_id,omitempty" doc:"Id of the principal: the member ID of the caller, of the impersonating system admin during impersonation, or the numeric id of the API key; absent for system"`
	Client        string    `json:"client,omitempty" doc:"OAuth client ID of the token, such as skillroute-edge or skillroute-console; absent for API keys and gap rows"`
	Harness       string    `json:"harness,omitempty" doc:"Harness name without version, from the first product of the User-Agent or from MCP clientInfo, such as claude-code; self-reported and for reference only; absent when unknown and for calls from the console"`
	Source        string    `json:"source" enum:"router,edge" doc:"router: served by the router; edge: reported by Edge from its local cache, for reference only"`
	Entrypoint    string    `json:"entrypoint,omitempty" enum:"mcp,web,api" doc:"How the call came in: web when the token was issued to the console client skillroute-console; mcp when it came through /mcp, was reported by Edge, used a token of the Edge client skillroute-edge, or carried skillroute-edge in its User-Agent; api otherwise. web rests on the signed token, while mcp and api partly rest on the self-reported User-Agent; absent for gap rows"`
	Method        string    `json:"method" enum:"route,list,get,read,feedback,gap" doc:"route: routing a task; list: listing skills; get: reading a manifest; read: reading a file; feedback: recording an outcome; gap: calls dropped because the queue was full, counted in count"`
	SkillURI      string    `json:"skill_uri,omitempty" doc:"URI of the skill the call was about, such as skill://acme/billing/refunds; absent for route, list and gap calls and for calls refused before a skill was named"`
	VersionID     string    `json:"version_id,omitempty" doc:"Version ID served, the sha256: content digest of the version; absent when no version was resolved, as for route, list, feedback and gap calls"`
	Paths         []string  `json:"paths" doc:"Paths of the files read, relative to the skill directory, such as SKILL.md; deduplicated across merged calls and at most 50; empty when no file was read"`
	Outcome       string    `json:"outcome,omitempty" enum:"ok,not_found,forbidden,error" doc:"ok: succeeded; not_found: the skill, version, file or trace was absent or unusable for the caller, see reason; forbidden: the caller lacked the permission; error: internal or upstream failure; absent for gap rows"`
	Reason        string    `json:"reason,omitempty" enum:"missing,denied,off" doc:"Why the call failed: missing (absent or not visible, including invalid or expired traces), denied (a deny rule, or the permission refused for forbidden) or off (turned off by availability); only shown to readers granted skills.calls.read on the whole tenant of the call or on the platform"`
	TraceID       string    `json:"trace_id,omitempty" doc:"Id of the route record (a UUID) that a route call wrote or that feedback referred to, not the signed handle returned by POST /traces; absent for other calls"`
	Count         int64     `json:"count" doc:"Number of identical calls of the same minute merged into this row; for gap rows, the number of calls dropped"`
}

type Calls struct {
	Calls []Call `json:"calls" doc:"Call records in the requested order"`
	Next  int64  `json:"next,omitzero" doc:"Id of the last call when the page is full, passed as after for the next page; absent when the page holds fewer than limit calls"`
}

type Facet struct {
	Field string `json:"field" enum:"method,outcome,source,entrypoint,harness,client,member_id,skill_uri" doc:"Filter field counted, named as its query parameter"`
	Value string `json:"value" doc:"Value of the field; empty for calls without it"`
	Count int64  `json:"count" doc:"Number of calls with this value, counting each call merged into a row"`
}

type Bucket struct {
	Start   time.Time `json:"start" doc:"Start of the bucket in UTC, RFC 3339; buckets are days when since is omitted or the range exceeds 7 days, hours when it exceeds 6 hours, and minutes otherwise"`
	Outcome string    `json:"outcome" doc:"Outcome of the calls in the bucket: ok, not_found, forbidden or error; empty for gap rows"`
	Count   int64     `json:"count" doc:"Number of calls with this outcome in the bucket"`
}

type Facets struct {
	Facets    []Facet  `json:"facets" doc:"Number of calls per value of each filter field, under all the filters"`
	Histogram []Bucket `json:"histogram" doc:"Number of calls per time bucket and outcome, oldest bucket first"`
}

type Download struct {
	ContentType string `header:"Content-Type" doc:"text/csv for format=csv, application/json for format=json"`
	Disposition string `header:"Content-Disposition" doc:"attachment, with the file name calls.csv or calls.json"`
	Body        []byte
}

type ReportInput struct {
	Body protocol.Reports
}
