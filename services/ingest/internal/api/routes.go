package api

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/rest"
)

func register(public, secured huma.API, h *handlers) {
	huma.Register(public, rest.Operation("health", http.MethodGet, "/health", "数据库状态", "运维", 503), h.Health)
	push := rest.Operation("push", http.MethodPost, "/webhooks/git", "git push webhook：校验签名后同步绑定了该分支的来源", "来源", 401, 413, 415, 503)
	push.DefaultStatus, push.MaxBodyBytes, push.SkipValidateBody = http.StatusAccepted, 25<<20, true
	huma.Register(public, push, h.Push)

	skills := "技能"
	huma.Register(secured, rest.Operation("list-skills", http.MethodGet, "/skills", "浏览调用方可见的技能", skills, 401), h.ListSkills)
	huma.Register(secured, rest.Operation("get-skill", http.MethodGet, "/skills/{skill}", "技能详情：通道、人工修正和调用方的角色", skills, 401, 404), h.GetSkill)
	huma.Register(secured, rest.Operation("update-skill", http.MethodPatch, "/skills/{skill}", "停用、列出和改名指向（admin）", skills, 401, 403, 404, 415), h.UpdateSkill)
	huma.Register(secured, rest.Operation("list-skill-events", http.MethodGet, "/skills/{skill}/events", "技能的变更历史，按时间倒序（write）", skills, 401, 403, 404), h.ListSkillEvents)
	huma.Register(secured, rest.Operation("list-events", http.MethodGet, "/events", "调用方可见范围内的变更，按时间倒序：技能的变更，以及调用方能看到的命名空间上的授权、审核策略和来源绑定", skills, 401), h.ListEvents)
	huma.Register(secured, rest.Operation("list-versions", http.MethodGet, "/skills/{skill}/versions", "版本列表；未审核、被拒和撤回的版本只对 write 可见", skills, 401, 404), h.ListVersions)
	huma.Register(secured, rest.Operation("get-version", http.MethodGet, "/skills/{skill}/versions/{version}", "版本详情：frontmatter、文件清单、元数据、生效值和审核记录", skills, 401, 404, 502), h.GetVersion)
	huma.Register(secured, rest.Operation("set-override", http.MethodPut, "/skills/{skill}/overrides/{field}", "修正领域、标签、依赖或扩展问法，换版本后继续生效（write）", skills, 401, 403, 404, 415), h.SetOverride)
	huma.Register(secured, rest.Operation("remove-override", http.MethodDelete, "/skills/{skill}/overrides/{field}", "取消修正，恢复生成的值（write）", skills, 401, 403, 404), h.RemoveOverride)

	review := "审核"
	huma.Register(secured, rest.Operation("list-reviews", http.MethodGet, "/reviews", "等待调用方审批的版本和 public 请求", review, 401), h.ListReviews)
	huma.Register(secured, rest.Operation("review-version", http.MethodPost, "/skills/{skill}/versions/{version}/reviews", "审批待审核的版本，或给 public 技能还没经平台审核的已发布版本补做平台审核：public 技能由平台审核员，其他由命名空间 admin", review, 401, 403, 404, 409, 415), h.ReviewVersion)
	huma.Register(secured, rest.Operation("set-visibility", http.MethodPut, "/skills/{skill}/visibility", "修改可见性；设为 public 由 admin 发起、平台审核员审批（admin）", review, 401, 403, 404, 415), h.SetVisibility)
	huma.Register(secured, rest.Operation("review-visibility", http.MethodPost, "/skills/{skill}/reviews", "审批设为 public 的请求，通过时列出审核过的版本（平台审核员）", review, 401, 403, 404, 409, 415), h.DecideVisibility)

	publish := "发布"
	huma.Register(secured, rest.Operation("move-channel", http.MethodPut, "/skills/{skill}/channels/{channel}", "把通道指向已发布的版本，用于发布和回滚（write）", publish, 401, 403, 404, 409, 415), h.MoveChannel)
	huma.Register(secured, rest.Operation("remove-channel", http.MethodDelete, "/skills/{skill}/channels/{channel}", "删除通道（write）", publish, 401, 403, 404), h.RemoveChannel)
	huma.Register(secured, rest.Operation("withdraw-version", http.MethodPatch, "/skills/{skill}/versions/{version}", "下架或撤回版本", publish, 401, 403, 404, 409, 415), h.WithdrawVersion)
	huma.Register(secured, rest.Operation("delete-version", http.MethodDelete, "/skills/{skill}/versions/{version}", "删除 draft 或 rejected 版本（write）", publish, 401, 403, 404, 409), h.DeleteVersion)

	upload := rest.Operation("upload", http.MethodPost, "/uploads", "上传 zip 入库，命名空间需要 write；同样的内容返回已有版本", "入库", 401, 403, 413, 415)
	upload.MaxBodyBytes, upload.BodyReadTimeout = domain.ArchiveLimit, 2*time.Minute
	huma.Register(secured, upload, h.Upload)

	sources := "来源"
	huma.Register(secured, rest.Operation("list-sources", http.MethodGet, "/sources", "调用方有 write 的来源绑定", sources, 401), h.ListSources)
	bind := rest.Operation("bind-source", http.MethodPost, "/sources", "把 git 仓库的分支和目录绑定到命名空间（write）", sources, 401, 403, 409, 415)
	bind.DefaultStatus = http.StatusCreated
	huma.Register(secured, bind, h.BindSource)
	huma.Register(secured, rest.Operation("unbind-source", http.MethodDelete, "/sources/{id}", "解除绑定，已入库的版本保留（write）", sources, 401, 403, 404), h.UnbindSource)
	huma.Register(secured, rest.Operation("sync-source", http.MethodPost, "/sources/{id}/sync", "立即拉取来源的最新内容并入库；来源正在同步时返回 409（write）", sources, 401, 403, 404, 409, 502), h.SyncSource)

	namespaces := "命名空间"
	huma.Register(secured, rest.Operation("get-caller", http.MethodGet, "/caller", "当前调用方：用户、组织、团队、admin 前缀和是否平台审核员；控制台据此决定显示哪些入口", namespaces, 401), h.GetCaller)
	huma.Register(secured, rest.Operation("list-namespaces", http.MethodGet, "/namespaces", "调用方有 write 或 admin 的命名空间，带技能数、授权数和生效的审核策略", namespaces, 401), h.ListNamespaces)
	huma.Register(secured, rest.Operation("list-grants", http.MethodGet, "/namespaces/{namespace}/grants", "前缀上、上级和下级的授权（admin）", namespaces, 401, 403), h.ListGrants)
	huma.Register(secured, rest.Operation("grant", http.MethodPut, "/namespaces/{namespace}/grants/{principal}", "把前缀授给用户或团队（admin）", namespaces, 401, 403, 415), h.Grant)
	huma.Register(secured, rest.Operation("remove-grant", http.MethodDelete, "/namespaces/{namespace}/grants/{principal}", "收回授权（admin）", namespaces, 401, 403, 404), h.RemoveGrant)
	huma.Register(secured, rest.Operation("get-policy", http.MethodGet, "/namespaces/{namespace}/policy", "前缀生效的审核策略（write）", namespaces, 401, 403), h.GetPolicy)
	huma.Register(secured, rest.Operation("set-policy", http.MethodPut, "/namespaces/{namespace}/policy", "设置 private、internal 技能的版本是否需要人工审批（admin）", namespaces, 401, 403, 415), h.SetPolicy)

	rebuild := rest.Operation("rebuild", http.MethodPost, "/rebuild", "按元数据和内容层重建全部派生数据和向量（admin:*）", "运维", 401, 403)
	rebuild.DefaultStatus = http.StatusAccepted
	huma.Register(secured, rebuild, h.Rebuild)

	rest.Describe(public.OpenAPI())
}
