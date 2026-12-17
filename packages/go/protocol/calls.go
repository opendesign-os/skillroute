package protocol

import (
	"time"
)

const (
	List     = "list"
	Get      = "get"
	Read     = "read"
	Feedback = "feedback"
	Gap      = "gap"
)

type Report struct {
	Method    string    `json:"method" enum:"route,get,read" doc:"route: offline routing; get: a manifest served from the local cache; read: a file served from the local cache"`
	SkillURI  string    `json:"skill_uri,omitempty" doc:"Skill URI; required for get and read"`
	VersionID string    `json:"version_id,omitempty"`
	Paths     []string  `json:"paths,omitempty" maxItems:"50" doc:"Files read, relative to the skill directory"`
	CreatedAt time.Time `json:"created_at"`
}

type Reports struct {
	Reports []Report `json:"reports" minItems:"1" maxItems:"1000"`
}
