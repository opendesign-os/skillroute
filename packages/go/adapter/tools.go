package adapter

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/opendesign-os/skillroute/packages/go/protocol"
)

type RouteParams struct {
	Request string   `json:"request" jsonschema:"The user's task request for this turn, as written"`
	Active  []string `json:"active,omitempty" jsonschema:"SKILL.md URIs of the skills already loaded in this session, in load order, for continuation"`
}

type Suggestion struct {
	URI         string   `json:"uri" jsonschema:"URI of the skill's SKILL.md; pass it to load"`
	Version     string   `json:"version" jsonschema:"Version; pass it to load to pin the content"`
	Probability *float64 `json:"probability,omitempty" jsonschema:"Calibrated probability"`
	Reason      string   `json:"reason" jsonschema:"Why it was recommended: explicit (named in the request), rule (project rule), continue (carried over from the session) or recall (retrieved)"`
	Evidence    string   `json:"evidence,omitempty" jsonschema:"Evidence: the excerpt with the most word overlap with the request"`
}

type RouteResult struct {
	Decision  string       `json:"decision" jsonschema:"route: skills recommended; ambiguous: ask the user first; no_route: no skill fits"`
	Skills    []Suggestion `json:"skills" jsonschema:"For route, skills sorted by dependency; for ambiguous, the candidates for the user to choose from"`
	Questions []string     `json:"questions,omitempty" jsonschema:"Questions to ask the user when ambiguous"`
	Trace     string       `json:"trace,omitempty" jsonschema:"Handle of the route record; pass it unchanged to load and feedback; it stays valid while the route record is kept, 30 days by default"`
	Fallback  string       `json:"fallback,omitempty" jsonschema:"Fallback: keyword uses keyword recall only; rank skips reranking; offline means the router is unavailable and only the local cache was searched"`
}

type LoadParams struct {
	URI     string `json:"uri" jsonschema:"URI of the skill's SKILL.md, such as skill://acme/billing/refunds/SKILL.md"`
	Version string `json:"version,omitempty" jsonschema:"Version; defaults to stable"`
	Trace   string `json:"trace,omitempty" jsonschema:"Trace returned by route"`
}

type LoadResult struct {
	URI     string          `json:"uri" jsonschema:"URI of the skill's SKILL.md; every other file of the skill is in the same directory"`
	Version string          `json:"version" jsonschema:"Version; pass the same one to read"`
	Files   []protocol.File `json:"files" jsonschema:"All files of the skill"`
	Text    string          `json:"text" jsonschema:"Source label followed by the whole SKILL.md; follow it to complete the task"`
	Path    string          `json:"path,omitempty" jsonschema:"Path of the skill directory in the local cache, for running scripts; only through Edge"`
}

type ReadParams struct {
	URI     string `json:"uri" jsonschema:"URI of a file in a skill, such as skill://acme/billing/refunds/references/policy.md"`
	Version string `json:"version,omitempty" jsonschema:"Version returned by load"`
}

type ReadResult struct {
	URI    string `json:"uri"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
	Text   string `json:"text,omitempty" jsonschema:"Source label followed by the content of a text file; absent for binary files, which are used through path or resources/read"`
	Path   string `json:"path,omitempty" jsonschema:"Path of the file in the local cache; only through Edge"`
}

type FeedbackParams struct {
	Trace   string `json:"trace" jsonschema:"Trace returned by route"`
	URI     string `json:"uri" jsonschema:"URI of the skill's SKILL.md"`
	Used    bool   `json:"used" jsonschema:"Whether the skill was used"`
	Helpful *bool  `json:"helpful,omitempty" jsonschema:"Whether it helped; omit when unknown"`
}

type SkillEntry struct {
	URI         string          `json:"uri"`
	Frontmatter map[string]any  `json:"frontmatter"`
	Resources   []protocol.File `json:"resources"`
}

type ListSkillsParams struct {
	mcp.ParamsBase
	Cursor string `json:"cursor,omitempty"`
}

type ListSkillsResult struct {
	mcp.ResultBase
	mcp.Cacheable
	ResultType string       `json:"resultType"`
	Skills     []SkillEntry `json:"skills"`
	NextCursor string       `json:"nextCursor,omitempty"`
}

type GetSkillParams struct {
	mcp.ParamsBase
	URI string `json:"uri"`
}

type GetSkillResult struct {
	mcp.ResultBase
	mcp.Cacheable
	ResultType string     `json:"resultType"`
	Skill      SkillEntry `json:"skill"`
}

type ReadDirectoryParams struct {
	mcp.ParamsBase
	URI    string `json:"uri"`
	Cursor string `json:"cursor,omitempty"`
}

type ReadDirectoryResult struct {
	mcp.ResultBase
	mcp.Cacheable
	ResultType string          `json:"resultType"`
	Resources  []*mcp.Resource `json:"resources"`
	NextCursor string          `json:"nextCursor,omitempty"`
}
