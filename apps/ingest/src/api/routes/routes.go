package routes

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/opendesign-os/skillroute/apps/ingest/src/api/controllers"
	"github.com/opendesign-os/skillroute/apps/ingest/src/domain/value_objects"
)

var descriptions = map[string]string{
	"200": "成功",
	"201": "已创建",
	"202": "已受理，在后台处理",
	"204": "成功，没有响应体",
	"401": "未认证",
	"403": "没有权限",
	"404": "资源不存在或看不到",
	"409": "状态冲突",
	"413": "请求体过大",
	"415": "不支持的请求体类型",
	"422": "请求校验失败",
	"500": "内部错误",
	"502": "外部系统调用失败",
	"503": "服务不可用",
}

func init() {
	huma.DefaultArrayNullable = false
}

type route struct {
	id      string
	method  string
	path    string
	summary string
	errors  []int
}

func (r route) operation(tag string) huma.Operation {
	return huma.Operation{OperationID: r.id, Method: r.method, Path: r.path, Summary: r.summary, Tags: []string{tag}, Errors: r.errors}
}

func Register(public, secured huma.API, c *controllers.Controllers) {
	huma.Register(public, route{"health", http.MethodGet, "/health", "运行模式和数据库状态", []int{503}}.operation("运维"), c.Health)
	push := route{"push", http.MethodPost, "/webhooks/git", "git push webhook：校验签名后同步绑定了该分支的来源", []int{401, 413, 415, 503}}.operation("来源")
	push.DefaultStatus, push.MaxBodyBytes, push.SkipValidateBody = http.StatusAccepted, 25<<20, true
	huma.Register(public, push, c.Push)

	skills := "技能"
	huma.Register(secured, route{"list-skills", http.MethodGet, "/skills", "浏览调用方可见的技能", []int{401}}.operation(skills), c.ListSkills)
	huma.Register(secured, route{"get-skill", http.MethodGet, "/skills/{skill}", "技能详情：通道、人工修正和调用方的角色", []int{401, 404}}.operation(skills), c.GetSkill)
	huma.Register(secured, route{"update-skill", http.MethodPatch, "/skills/{skill}", "停用、列出和改名指向（admin）", []int{401, 403, 404, 415}}.operation(skills), c.UpdateSkill)
	huma.Register(secured, route{"list-events", http.MethodGet, "/skills/{skill}/events", "技能的变更历史（write）", []int{401, 403, 404}}.operation(skills), c.ListEvents)
	huma.Register(secured, route{"list-versions", http.MethodGet, "/skills/{skill}/versions", "版本列表；未审核、被拒和撤回的版本只对 write 可见", []int{401, 404}}.operation(skills), c.ListVersions)
	huma.Register(secured, route{"get-version", http.MethodGet, "/skills/{skill}/versions/{version}", "版本详情：frontmatter、文件清单、元数据、生效值和审核记录", []int{401, 404, 502}}.operation(skills), c.GetVersion)
	huma.Register(secured, route{"set-override", http.MethodPut, "/skills/{skill}/overrides/{field}", "修正领域、标签、依赖或扩展问法，换版本后继续生效（write）", []int{401, 403, 404, 415}}.operation(skills), c.SetOverride)
	huma.Register(secured, route{"remove-override", http.MethodDelete, "/skills/{skill}/overrides/{field}", "取消修正，恢复生成的值（write）", []int{401, 403, 404}}.operation(skills), c.RemoveOverride)

	review := "审核"
	huma.Register(secured, route{"list-reviews", http.MethodGet, "/reviews", "等待调用方审批的版本和 public 请求", []int{401}}.operation(review), c.ListReviews)
	huma.Register(secured, route{"review-version", http.MethodPost, "/skills/{skill}/versions/{version}/reviews", "审批待审核的版本：public 技能由平台审核员，其他由命名空间 admin", []int{401, 403, 404, 409, 415}}.operation(review), c.ReviewVersion)
	huma.Register(secured, route{"set-visibility", http.MethodPut, "/skills/{skill}/visibility", "修改可见性；设为 public 由 admin 发起、平台审核员审批（admin）", []int{401, 403, 404, 415}}.operation(review), c.SetVisibility)
	huma.Register(secured, route{"review-visibility", http.MethodPost, "/skills/{skill}/reviews", "审批设为 public 的请求（平台审核员）", []int{401, 403, 404, 409, 415}}.operation(review), c.DecideVisibility)

	publish := "发布"
	huma.Register(secured, route{"move-channel", http.MethodPut, "/skills/{skill}/channels/{channel}", "把通道指向已发布的版本，用于发布和回滚（write）", []int{401, 403, 404, 409, 415}}.operation(publish), c.MoveChannel)
	huma.Register(secured, route{"remove-channel", http.MethodDelete, "/skills/{skill}/channels/{channel}", "删除通道（write）", []int{401, 403, 404}}.operation(publish), c.RemoveChannel)
	huma.Register(secured, route{"withdraw-version", http.MethodPatch, "/skills/{skill}/versions/{version}", "下架或撤回版本", []int{401, 403, 404, 409, 415}}.operation(publish), c.WithdrawVersion)
	huma.Register(secured, route{"delete-version", http.MethodDelete, "/skills/{skill}/versions/{version}", "删除 draft 或 rejected 版本（write）", []int{401, 403, 404, 409}}.operation(publish), c.DeleteVersion)

	upload := route{"upload", http.MethodPost, "/uploads", "上传 zip 入库，命名空间需要 write；同样的内容返回已有版本", []int{401, 403, 413, 415}}.operation("入库")
	upload.MaxBodyBytes, upload.BodyReadTimeout = value_objects.ArchiveLimit, 2*time.Minute
	huma.Register(secured, upload, c.Upload)

	sources := "来源"
	huma.Register(secured, route{"list-sources", http.MethodGet, "/sources", "调用方有 write 的来源绑定", []int{401}}.operation(sources), c.ListSources)
	bind := route{"bind-source", http.MethodPost, "/sources", "把来源绑定到命名空间，目前支持 git 仓库的分支和目录（write）", []int{401, 403, 409, 415}}.operation(sources)
	bind.DefaultStatus = http.StatusCreated
	huma.Register(secured, bind, c.BindSource)
	huma.Register(secured, route{"unbind-source", http.MethodDelete, "/sources/{id}", "解除绑定，已入库的版本保留（write）", []int{401, 403, 404}}.operation(sources), c.UnbindSource)
	huma.Register(secured, route{"sync-source", http.MethodPost, "/sources/{id}/sync", "立即拉取来源的最新内容并入库（write）", []int{401, 403, 404, 502}}.operation(sources), c.SyncSource)

	namespaces := "命名空间"
	huma.Register(secured, route{"list-grants", http.MethodGet, "/namespaces/{namespace}/grants", "前缀上、上级和下级的授权（admin）", []int{401, 403}}.operation(namespaces), c.ListGrants)
	huma.Register(secured, route{"grant", http.MethodPut, "/namespaces/{namespace}/grants/{principal}", "把前缀授给用户或团队（admin）", []int{401, 403, 415}}.operation(namespaces), c.Grant)
	huma.Register(secured, route{"remove-grant", http.MethodDelete, "/namespaces/{namespace}/grants/{principal}", "收回授权（admin）", []int{401, 403, 404}}.operation(namespaces), c.RemoveGrant)
	huma.Register(secured, route{"get-policy", http.MethodGet, "/namespaces/{namespace}/policy", "前缀生效的审核策略（write）", []int{401, 403}}.operation(namespaces), c.GetPolicy)
	huma.Register(secured, route{"set-policy", http.MethodPut, "/namespaces/{namespace}/policy", "设置 private、internal 技能的版本是否需要人工审批（admin）", []int{401, 403, 415}}.operation(namespaces), c.SetPolicy)

	rebuild := route{"rebuild", http.MethodPost, "/rebuild", "按元数据和内容层重建全部派生数据和向量（admin:*）", []int{401, 403}}.operation("运维")
	rebuild.DefaultStatus = http.StatusAccepted
	huma.Register(secured, rebuild, c.Rebuild)

	describe(public.OpenAPI())
}

func describe(oapi *huma.OpenAPI) {
	for _, item := range oapi.Paths {
		for _, op := range []*huma.Operation{item.Get, item.Post, item.Put, item.Patch, item.Delete} {
			if op == nil {
				continue
			}
			for code, response := range op.Responses {
				response.Description = descriptions[code]
			}
		}
	}
}
