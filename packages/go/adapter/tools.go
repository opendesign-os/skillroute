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

type File struct {
	Path string `json:"path" jsonschema:"Path relative to the skill directory, such as SKILL.md or references/policy.md"`
	Text string `json:"text,omitempty" jsonschema:"Content of a text file"`
	Data string `json:"data,omitempty" jsonschema:"Content of a binary file, base64-encoded; leave text empty"`
}

type UploadParams struct {
	Files     []File `json:"files" jsonschema:"Every file of one skill, with paths relative to the skill directory; SKILL.md must be at the root"`
	Namespace string `json:"namespace,omitempty" jsonschema:"Namespace to upload to, such as acme/billing; defaults to your personal space"`
	Channel   string `json:"channel,omitempty" jsonschema:"Channel moved to the version once it is approved; defaults to stable"`
}

type Edit struct {
	Path string `json:"path" jsonschema:"Path relative to the skill directory, such as SKILL.md or references/policy.md; a path that is not in the version adds the file"`
	Text string `json:"text" jsonschema:"Whole new content of the text file; an empty string makes the file empty"`
}

type ReviseParams struct {
	URI     string   `json:"uri" jsonschema:"URI of the skill's SKILL.md, such as skill://acme/billing/refunds/SKILL.md"`
	Version string   `json:"version,omitempty" jsonschema:"Version to change; defaults to the version on the stable channel"`
	Files   []Edit   `json:"files,omitempty" jsonschema:"Text files to add or replace"`
	Remove  []string `json:"remove,omitempty" jsonschema:"Paths of files to delete, relative to the skill directory; SKILL.md cannot be deleted"`
	Channel string   `json:"channel,omitempty" jsonschema:"Channel moved to the version once it is approved; defaults to stable"`
}

type Finding struct {
	Severity string `json:"severity" jsonschema:"error blocks the upload; warning is advisory"`
	Field    string `json:"field" jsonschema:"Field or file with the problem"`
	Message  string `json:"message"`
}

type Submission struct {
	URI      string    `json:"uri" jsonschema:"URI of the skill's SKILL.md"`
	Version  string    `json:"version" jsonschema:"Version made from the files"`
	Label    string    `json:"label,omitempty" jsonschema:"metadata.version from the frontmatter"`
	State    string    `json:"state" jsonschema:"draft: generating metadata before review; review: awaiting review; published: approved; rejected: turned down in review"`
	Created  bool      `json:"created" jsonschema:"false when the same content was uploaded before, so the existing version is returned"`
	Findings []Finding `json:"findings" jsonschema:"Warnings from the checks"`
}

type UpdateParams struct {
	URI       string   `json:"uri" jsonschema:"URI of the skill's SKILL.md, such as skill://acme/billing/refunds/SKILL.md"`
	Status    string   `json:"status,omitempty" jsonschema:"active, or deprecated: still readable but left out of automatic recommendations; omit to keep the current status"`
	Listed    *bool    `json:"listed,omitempty" jsonschema:"Whether the skill appears in skills/list and as a slash command; omit to keep the current value"`
	Successor *string  `json:"successor,omitempty" jsonschema:"SKILL.md URI of the skill that replaces this one after a rename, such as skill://acme/billing/refunds-v2/SKILL.md; setting it also deprecates this skill unless status is given, and an empty string clears it"`
	Domain    string   `json:"domain,omitempty" jsonschema:"Domain for every version instead of the generated one, from the platform's domain list, such as finance"`
	Tags      []string `json:"tags,omitempty" jsonschema:"Tags for every version instead of the generated ones: up to 16, stored in lowercase; an empty list means no tags"`
	Requires  []string `json:"requires,omitempty" jsonschema:"SKILL.md URIs of the skills this one depends on, for every version instead of the generated list: up to 20; an empty list means none"`
	Questions []string `json:"questions,omitempty" jsonschema:"Requests the skill answers, phrased as a user would, used to recall it, for every version instead of the generated ones: up to 20 of at most 500 characters; an empty list means none"`
	Reset     []string `json:"reset,omitempty" jsonschema:"Fields whose override to remove so that every version uses its generated value again: domain, tags, requires or questions"`
}

type Skill struct {
	URI       string         `json:"uri" jsonschema:"URI of the skill's SKILL.md"`
	Status    string         `json:"status" jsonschema:"active, or deprecated: still readable but left out of automatic recommendations"`
	Listed    bool           `json:"listed" jsonschema:"Whether the skill appears in skills/list and as a slash command"`
	Successor string         `json:"successor,omitempty" jsonschema:"SKILL.md URI of the skill that replaces this one; absent when not set"`
	Overrides map[string]any `json:"overrides" jsonschema:"Overrides in effect, keyed by field: domain, tags, requires (SKILL.md URIs) and questions; a field without one uses the value generated for each version"`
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
