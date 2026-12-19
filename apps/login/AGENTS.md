# AGENTS.md

登录服务自己的约定和例外；其余按仓库根目录的 [AGENTS.md](../../AGENTS.md)，目录按其中[前端应用](../../AGENTS.md#前端应用)的 Nuxt 约定。

- 接口由 Better Auth 和 OAuth 2.1、OIDC 的规范定义，不另写契约，也没有 `openapi` 命令；错误沿用 Better Auth 的 `code`、`message` 和 OAuth（RFC 6749）的 `error`、`error_description`，不按 `Accept-Language` 本地化，页面按 Better Auth 的错误码在语言包的 `auth` 作用域里取文案。自己加的接口（`/auth/api/providers`）遵守根目录的[接口规范](../../AGENTS.md#接口)。
- 表由 Better Auth 的插件定义，用它的 CLI 生成 `server/schemas`，迁移由 drizzle-kit 生成；Better Auth 经它的 Drizzle 适配器读写。
- 页面调用 Better Auth 用它的 Vue 客户端；国际化用 @nuxtjs/i18n 的 `no_prefix` 策略，因为 Better Auth 配置里的登录页、授权确认页、选租户页和设备码页的地址是固定的，不能带语言前缀。
