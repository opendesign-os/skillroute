package models

import (
	"encoding/json"
	"time"
)

type Audit struct {
	ID            int64           `json:"id" doc:"Commit order"`
	CreatedAt     time.Time       `json:"created_at"`
	NodeID        int64           `json:"node_id" doc:"Node of the object: the tenant or the platform for directory changes, the node of the resource for product changes"`
	MemberID      *string         `json:"member_id" doc:"Member acted for: the caller, the member of a user key or the impersonated member; null for machine actions"`
	PrincipalType string          `json:"principal_type" enum:"member,key,system" doc:"Who made the call: the signed-in member (the system admin while impersonating), the key, or system for background tasks and server commands"`
	PrincipalID   *string         `json:"principal_id"`
	Client        *string         `json:"client" doc:"OAuth client of the token"`
	Address       *string         `json:"address" doc:"Source IP"`
	Action        string          `json:"action" example:"iam.bindings.create"`
	ObjectType    *string         `json:"object_type"`
	ObjectID      *string         `json:"object_id"`
	Outcome       string          `json:"outcome" enum:"success,denied"`
	Details       json.RawMessage `json:"details" doc:"Values before and after the change, and act while impersonating"`
}

type Audits struct {
	Audits []Audit `json:"audits"`
	Next   int64   `json:"next,omitzero" doc:"Cursor for the next page; absent when there is no next page"`
}

type AuditFilter struct {
	MemberID      string    `query:"member_id" json:"member_id,omitempty"`
	AccountID     string    `query:"account_id" json:"account_id,omitempty" doc:"Records of every member of this account, across tenants"`
	PrincipalType string    `query:"principal_type" json:"principal_type,omitempty" enum:"member,key,system"`
	PrincipalID   string    `query:"principal_id" json:"principal_id,omitempty"`
	Client        string    `query:"client" json:"client,omitempty"`
	Action        string    `query:"action" json:"action,omitempty" doc:"An action, or a prefix of whole segments such as iam.bindings"`
	ObjectType    string    `query:"object_type" json:"object_type,omitempty"`
	ObjectID      string    `query:"object_id" json:"object_id,omitempty" doc:"An object ID; also matches IDs below it written as <id>/<more>, such as versions of a skill"`
	Outcome       string    `query:"outcome" json:"outcome,omitempty" enum:"success,denied"`
	Since         time.Time `query:"since" json:"since,omitzero" doc:"Records at or after this time"`
	Until         time.Time `query:"until" json:"until,omitzero" doc:"Records before this time"`
}

type AuditQuery struct {
	AuditFilter
	Order string `query:"order" enum:"asc,desc" default:"desc" doc:"desc lists the newest first; asc with after pulls new records in commit order"`
	After int64  `query:"after" doc:"Pagination cursor: ID of the last record already read"`
	Limit int32  `query:"limit" default:"50" minimum:"1" maximum:"1000"`
}

type HistoryQuery struct {
	After int64 `query:"after" doc:"Pagination cursor: ID of the last record on the previous page"`
	Limit int32 `query:"limit" default:"50" minimum:"1" maximum:"100"`
}

type FacetQuery struct {
	AuditFilter
	Bucket string `query:"bucket" enum:"hour,day,week,month" default:"day" doc:"Width of the histogram buckets, in UTC"`
}

type Facet struct {
	Field string `json:"field" enum:"action,outcome,principal_type,member_id,client,object_type"`
	Value string `json:"value" doc:"Empty for records without the field"`
	Count int64  `json:"count"`
}

type Bucket struct {
	CreatedAt time.Time `json:"created_at" doc:"Start of the bucket"`
	Count     int64     `json:"count"`
}

type AuditFacets struct {
	Facets    []Facet  `json:"facets"`
	Histogram []Bucket `json:"histogram"`
}

type ExportQuery struct {
	AuditFilter
	Format string `query:"format" json:"format" enum:"csv,json,ocsf" default:"csv" doc:"csv or json lists the records; ocsf writes OCSF 1.3 API Activity (class_uid 6003) events"`
	Order  string `query:"order" json:"order" enum:"asc,desc" default:"desc"`
	After  int64  `query:"after" json:"after,omitzero" doc:"ID of the last record already exported"`
	Limit  int32  `query:"limit" json:"limit" default:"1000" minimum:"1" maximum:"10000"`
}

type Export struct {
	ContentType        string `header:"Content-Type"`
	ContentDisposition string `header:"Content-Disposition"`
	Body               []byte
}
