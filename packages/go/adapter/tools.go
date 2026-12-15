package adapter

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/opendesign-os/skillroute/packages/go/protocol"
)

type RouteParams struct {
	Request string   `json:"request" jsonschema:"用户这一轮的任务请求原文"`
	Active  []string `json:"active,omitempty" jsonschema:"当前会话已加载的技能 URI，按加载顺序，用于会话延续"`
}

type Suggestion struct {
	URI      string   `json:"uri" jsonschema:"技能 URI，用 load 加载"`
	Version  string   `json:"version" jsonschema:"版本号，load 时带上可固定内容"`
	P        *float64 `json:"p,omitempty" jsonschema:"校准后的概率"`
	Reason   string   `json:"reason" jsonschema:"推荐理由：explicit 显式点名，rule 项目规则，continue 会话延续，recall 检索召回"`
	Evidence string   `json:"evidence,omitempty" jsonschema:"依据：和请求用词重叠最多的摘录"`
}

type RouteResult struct {
	Decision  string       `json:"decision" jsonschema:"route 推荐，ambiguous 先问用户，no_route 没有合适的技能"`
	Skills    []Suggestion `json:"skills" jsonschema:"route 时按依赖排好序的技能；ambiguous 时是让用户选择的候选"`
	Questions []string     `json:"questions,omitempty" jsonschema:"ambiguous 时要问用户的问题"`
	Trace     string       `json:"trace,omitempty" jsonschema:"路由记录 id，load 和 feedback 时带上"`
	Fallback  string       `json:"fallback,omitempty" jsonschema:"降级：keyword 只用关键词召回，rank 没有重排，offline 路由服务不可用、只在本机缓存里找"`
}

type LoadParams struct {
	URI     string `json:"uri" jsonschema:"技能 URI，如 skill://acme/billing/refunds"`
	Version string `json:"version,omitempty" jsonschema:"版本号；不传时取 stable"`
	Trace   string `json:"trace,omitempty" jsonschema:"route 返回的路由记录 id"`
}

type LoadResult struct {
	URI     string          `json:"uri" jsonschema:"技能 URI，技能里的文件都在它下面"`
	Version string          `json:"version" jsonschema:"版本号，read 时带上同一个"`
	Files   []protocol.File `json:"files" jsonschema:"技能的全部文件"`
	Path    string          `json:"path,omitempty" jsonschema:"技能目录在本机缓存里的路径，运行脚本时用；只有经 Edge 时才有"`
}

type ReadParams struct {
	URI     string `json:"uri" jsonschema:"文件 URI，必须在技能目录下"`
	Skill   string `json:"skill" jsonschema:"文件所属的技能 URI"`
	Version string `json:"version,omitempty" jsonschema:"load 返回的版本号"`
}

type ReadResult struct {
	URI    string `json:"uri"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
	Path   string `json:"path,omitempty" jsonschema:"文件在本机缓存里的路径；只有经 Edge 时才有"`
}

type FeedbackParams struct {
	Trace   string `json:"trace" jsonschema:"route 返回的路由记录 id"`
	URI     string `json:"uri" jsonschema:"技能 URI"`
	Used    bool   `json:"used" jsonschema:"是否用了这个技能"`
	Helpful *bool  `json:"helpful,omitempty" jsonschema:"是否有帮助；不清楚时不传"`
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
	ResultType string          `json:"resultType"`
	Resources  []*mcp.Resource `json:"resources"`
	NextCursor string          `json:"nextCursor,omitempty"`
}
