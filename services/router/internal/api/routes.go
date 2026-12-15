package api

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func register(public, secured huma.API, h *handlers) {
	huma.Register(public, rest.Operation("health", http.MethodGet, "/health", "数据库和本地索引状态", "运维", 503), h.Health)

	routing := "路由"
	huma.Register(secured, rest.Operation("create-trace", http.MethodPost, "/traces", "路由一次任务请求：推荐、反问或不推荐，并写入路由记录", routing, 401, 415, 422), h.CreateTrace)
	huma.Register(secured, rest.Operation("create-outcome", http.MethodPost, "/outcomes", "记录推荐的技能是否用了、有没有帮助", routing, 401, 415, 422), h.CreateOutcome)

	skills := "技能"
	huma.Register(secured, rest.Operation("list-skills", http.MethodGet, "/skills", "调用方可见、标记为 listed 的已发布技能", skills, 401), h.ListSkills)
	huma.Register(secured, rest.Operation("get-skill", http.MethodGet, "/skills/{skill}", "技能的文件清单和原样的 frontmatter", skills, 401, 404, 502), h.GetSkill)
	huma.Register(secured, rest.Operation("read-file", http.MethodGet, "/files/{file}", "按文件 URI 读取原始字节；只能读到技能目录下、调用方可见的文件", skills, 401, 404, 502), h.ReadFile)
	public.OpenAPI().Paths["/files/{file}"].Get.Responses["200"].Content = map[string]*huma.MediaType{"application/octet-stream": {Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}}}
	huma.Register(secured, rest.Operation("list-events", http.MethodGet, "/events", "调用方可见的技能的变更事件，按 id 增量读取", skills, 401), h.ListEvents)
	huma.Register(secured, rest.Operation("get-stats", http.MethodGet, "/stats", "近 30 天调用方可见的技能的推荐、加载和反馈次数，以及技能之间的依赖、后继、近似重复和互相抢推荐", "运行统计", 401), h.GetStats)
	huma.Register(secured, rest.Operation("list-evals", http.MethodGet, "/evals", "评测运行列表，按时间倒序（admin:*）", "评测", 401, 403), h.ListEvals)
	huma.Register(secured, rest.Operation("get-eval", http.MethodGet, "/evals/{id}", "一次评测的指标、混淆矩阵、可靠性曲线、门禁结论和拟合的校准参数（admin:*）", "评测", 401, 403, 404), h.GetEval)
	huma.Register(secured, rest.Operation("list-commands", http.MethodGet, "/commands", "调用方可见的技能声明的全部命令，Edge 据此探测本机有哪些命令", skills, 401), h.ListCommands)

	rest.Describe(public.OpenAPI())
}
