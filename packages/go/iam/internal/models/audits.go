package models

import (
	"encoding/json"
	"time"
)

type Audit struct {
	ID            int64           `json:"id" doc:"Record ID; IDs increase in commit order, so pulling with after in ascending order misses no record"`
	CreatedAt     time.Time       `json:"created_at" doc:"When the record was written"`
	NodeID        int64           `json:"node_id" doc:"Node of the object: the tenant or the platform for directory changes, the node of the resource for product changes"`
	MemberID      *string         `json:"member_id" doc:"Member acted for: the caller, the member of a user key or the impersonated member; null for machine actions"`
	MemberName    *string         `json:"member_name" doc:"Current name of the member acted for, or their email when the account has no name or the invitation is not accepted yet; null without member_id or once the member is gone"`
	PrincipalType string          `json:"principal_type" enum:"member,key,system" doc:"Who made the call: the signed-in member (the system admin while impersonating), the key, or system for background tasks and server commands"`
	PrincipalID   *string         `json:"principal_id" doc:"ID of the caller: a member ID for member, a key ID for key, null for system"`
	PrincipalName *string         `json:"principal_name" doc:"Current name or email of the calling member when principal_type is member; null otherwise"`
	Client        *string         `json:"client" doc:"OAuth client ID of the token the call used; null for API keys, sessions and background tasks"`
	Address       *string         `json:"address" doc:"Source IP address of the request, taken from the first X-Forwarded-For entry when present; null for background tasks"`
	Action        string          `json:"action" example:"iam.bindings.create" doc:"What was done, written as <domain>.<resource>.<verb>; a denied record names the action that was attempted"`
	ObjectType    *string         `json:"object_type" doc:"Type of the object acted on, such as node, member, group, key, role, binding, setting, request, impersonation or a product resource type; null when the action has no object"`
	ObjectID      *string         `json:"object_id" doc:"ID of the object; parts of an object, such as versions of a skill, are written as <id>/<more>"`
	Outcome       string          `json:"outcome" enum:"success,denied" doc:"success for a completed action, denied for an attempt refused for lack of permission"`
	Details       json.RawMessage `json:"details" doc:"JSON object, usually with the values before and after the change; while impersonating it is wrapped as act.sub, the system admin's account ID, and change, the values"`
}

type Audits struct {
	Audits []Audit `json:"audits" doc:"Audit records of this page, in the requested order"`
	Next   int64   `json:"next,omitzero" doc:"Cursor to pass as after for the next page; present whenever this page is full, so the next page may be empty"`
}

type AuditFilter struct {
	MemberID      string    `query:"member_id" json:"member_id,omitempty" doc:"Only records acted for this member ID"`
	AccountID     string    `query:"account_id" json:"account_id,omitempty" doc:"Records of every member of this account, across tenants"`
	PrincipalType string    `query:"principal_type" json:"principal_type,omitempty" enum:"member,key,system" doc:"Only records made by this kind of caller"`
	PrincipalID   string    `query:"principal_id" json:"principal_id,omitempty" doc:"Only records whose caller has this member ID or key ID"`
	Client        string    `query:"client" json:"client,omitempty" doc:"Only records made through this OAuth client ID"`
	Action        string    `query:"action" json:"action,omitempty" doc:"An action, or a prefix of whole segments such as iam.bindings"`
	ObjectType    string    `query:"object_type" json:"object_type,omitempty" doc:"Only records about objects of this type"`
	ObjectID      string    `query:"object_id" json:"object_id,omitempty" doc:"An object ID; also matches IDs below it written as <id>/<more>, such as versions of a skill"`
	Outcome       string    `query:"outcome" json:"outcome,omitempty" enum:"success,denied" doc:"Only successful or only denied records"`
	Since         time.Time `query:"since" json:"since,omitzero" doc:"Only records at or after this time, in RFC 3339; defaults to the earliest record"`
	Until         time.Time `query:"until" json:"until,omitzero" doc:"Only records before this time, in RFC 3339; defaults to one minute from now"`
}

type AuditQuery struct {
	AuditFilter
	Order string `query:"order" enum:"asc,desc" default:"desc" doc:"desc lists the newest first; asc with after pulls new records in commit order"`
	After int64  `query:"after" doc:"Pagination cursor: ID of the last record already read"`
	Limit int32  `query:"limit" default:"50" minimum:"1" maximum:"1000" doc:"Maximum number of records to return"`
}

type HistoryQuery struct {
	After int64 `query:"after" doc:"Pagination cursor: ID of the last record on the previous page"`
	Limit int32 `query:"limit" default:"50" minimum:"1" maximum:"100" doc:"Maximum number of records to return"`
}

type FacetQuery struct {
	AuditFilter
	Bucket string `query:"bucket" enum:"hour,day,week,month" default:"day" doc:"Width of the histogram buckets, in UTC"`
}

type Facet struct {
	Field string  `json:"field" enum:"action,outcome,principal_type,member_id,client,object_type" doc:"Field the records are grouped by"`
	Value string  `json:"value" doc:"Value of the field; empty for records without the field"`
	Label *string `json:"label" doc:"Readable form of the value: for member_id, the member's current name or email; null for other fields and for members that are gone"`
	Count int64   `json:"count" doc:"Number of matching records with this value"`
}

type Bucket struct {
	CreatedAt time.Time `json:"created_at" doc:"Start of the bucket, in UTC"`
	Count     int64     `json:"count" doc:"Number of matching records in the bucket"`
}

type AuditFacets struct {
	Facets    []Facet  `json:"facets" doc:"Number of matching records per value of action, outcome, principal_type, member_id, client and object_type"`
	Histogram []Bucket `json:"histogram" doc:"Number of matching records per time bucket; buckets without records are left out"`
}

type ExportQuery struct {
	AuditFilter
	Format string `query:"format" json:"format" enum:"csv,json,ocsf" default:"csv" doc:"csv or json lists the records; ocsf writes OCSF 1.3 API Activity (class_uid 6003) events"`
	Order  string `query:"order" json:"order" enum:"asc,desc" default:"desc" doc:"desc exports the newest first; asc exports in commit order, for incremental exports with after"`
	After  int64  `query:"after" json:"after,omitzero" doc:"ID of the last record already exported"`
	Limit  int32  `query:"limit" json:"limit" default:"1000" minimum:"1" maximum:"10000" doc:"Maximum number of records in the file"`
}

type Export struct {
	ContentType        string `header:"Content-Type" doc:"text/csv; charset=utf-8 for csv, application/json for json and ocsf"`
	ContentDisposition string `header:"Content-Disposition" doc:"Attachment named audits.csv, audits.json or audits.ocsf.json"`
	Body               []byte
}
