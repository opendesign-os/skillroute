package models

import (
	"time"
)

type UsageQuery struct {
	Since    time.Time `query:"since" doc:"Start of the period, rounded down to a UTC day; defaults to 30 days before until"`
	Until    time.Time `query:"until" doc:"End of the period, exclusive, rounded up to a UTC day; defaults to the end of today"`
	Bucket   string    `query:"bucket" enum:"day,week" default:"day" doc:"Length of each point in series"`
	By       string    `query:"by" enum:"skill,harness,group,member" default:"skill" doc:"What rows break the period down by; group lists only groups with at least 5 active members; member needs skills.calls.read"`
	SkillURI string    `query:"skill_uri" doc:"Skill URI, with or without skill://; a trailing * matches every skill under the prefix" example:"acme/billing/*"`
	Source   string    `query:"source" enum:"public,tenant,shared,personal" doc:"Source of the skills relative to the caller's tenant"`
}

type Counts struct {
	Candidates  int64 `json:"candidates" doc:"Times skills entered reranking"`
	Recommended int64 `json:"recommended" doc:"Times skills were recommended"`
	Adopted     int64 `json:"adopted" doc:"Times skills were loaded after a recommendation; adopted / recommended is the adoption rate"`
	Loaded      int64 `json:"loaded" doc:"Times SKILL.md was read"`
	Read        int64 `json:"read" doc:"Times other files of skills were read"`
	Helpful     int64 `json:"helpful" doc:"Times feedback said a skill helped"`
	Unhelpful   int64 `json:"unhelpful" doc:"Times feedback said a skill did not help"`
	Members     int64 `json:"members" doc:"Distinct members who loaded or read skills; computed from call records, so only within their retention"`
}

type Period struct {
	Start time.Time `json:"start" doc:"First UTC day of the point"`
	Counts
}

type Row struct {
	Key string `json:"key" doc:"Skill URI, harness name (empty when unknown), group ID or member ID, by the by parameter"`
	Counts
}

type Usage struct {
	AsOf     time.Time `json:"as_of,omitzero" doc:"When the daily summary was last computed; counts from routing and feedback include data up to this time; absent before the first summary"`
	Total    Counts    `json:"total" doc:"Totals of the period"`
	Previous Counts    `json:"previous" doc:"Totals of the period of the same length just before it"`
	Series   []Period  `json:"series" doc:"Totals per day or week of the period"`
	Rows     []Row     `json:"rows" doc:"Totals of the period per skill, harness, group or member"`
}
