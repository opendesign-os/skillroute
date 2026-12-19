package models

import (
	"time"
)

type UsageQuery struct {
	Since      time.Time `query:"since" doc:"Start of the period as an RFC 3339 time, rounded down to a UTC day; defaults to 30 days before until; the period spans at most 366 days"`
	Until      time.Time `query:"until" doc:"End of the period as an RFC 3339 time, exclusive, rounded up to a UTC day; defaults to the end of today (UTC)"`
	Bucket     string    `query:"bucket" enum:"day,week" default:"day" doc:"Length of each point in series: a UTC day, or a week starting on Monday"`
	By         string    `query:"by" enum:"skill,harness,entrypoint,group,member" default:"skill" doc:"What rows break the period down by: skill, harness, entrypoint, group or member; group lists only groups with at least 5 active members; member needs skills.calls.read and lists only the members it covers"`
	SkillURI   string    `query:"skill_uri" doc:"Only skills with this URI, with or without skill://; matched exactly, or with a trailing * as a prefix covering every skill under it" example:"acme/billing/*"`
	Source     string    `query:"source" enum:"public,tenant,shared,personal" doc:"Only skills of this source relative to the caller's tenant: personal (in a personal space), tenant (of the caller's tenant), public (public skills of other tenants) or shared (other skills of other tenants); all sources when omitted"`
	Entrypoint string    `query:"entrypoint" enum:"mcp,web,api" doc:"Only usage that came in this way: mcp (an MCP client, through /mcp or Edge), web (the console) or api (any other use of the API); all when omitted"`
}

type Counts struct {
	Candidates  int64 `json:"candidates" doc:"Times skills were candidates in a route record, by entering reranking or being matched explicitly"`
	Recommended int64 `json:"recommended" doc:"Times skills were recommended"`
	Adopted     int64 `json:"adopted" doc:"Times skills were recommended and then reported used, by loading with the trace or by feedback; adopted / recommended is the adoption rate"`
	Loaded      int64 `json:"loaded" doc:"Successful reads of SKILL.md, served by the router or reported by Edge; each one loads a skill"`
	Read        int64 `json:"read" doc:"Successful reads of other files of skills, served by the router or reported by Edge"`
	Helpful     int64 `json:"helpful" doc:"Route records in which feedback said a skill helped"`
	Unhelpful   int64 `json:"unhelpful" doc:"Route records in which feedback said a skill did not help"`
	Members     int64 `json:"members" doc:"Distinct members who loaded or read skills; computed from call records, so only within their retention"`
}

type Period struct {
	Start time.Time `json:"start" doc:"First UTC day of the point, as an RFC 3339 time at midnight UTC; a Monday for weekly points"`
	Counts
}

type Row struct {
	Key string `json:"key" doc:"Skill URI, harness name (empty when unknown), entrypoint (mcp, web or api), group ID or member ID, by the by parameter"`
	Counts
}

type Usage struct {
	AsOf     time.Time `json:"as_of,omitzero" doc:"When the daily summary, recomputed every hour, last ran, as an RFC 3339 time; totals, series and skill, harness or entrypoint rows include data up to this time, while member counts and group or member rows are live; absent before the first summary"`
	Total    Counts    `json:"total" doc:"Totals of the period"`
	Previous Counts    `json:"previous" doc:"Totals of the period of the same length just before it, for comparison"`
	Series   []Period  `json:"series" doc:"Totals per point of the period, a day or a week by the bucket parameter, oldest first; every point of the period is present, with zero counts when there was no usage"`
	Rows     []Row     `json:"rows" doc:"Totals of the period per skill, harness, entrypoint, group or member, by the by parameter"`
}
