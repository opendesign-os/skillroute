# 登录服务

skillroute 的登录服务：注册、登录、验证邮箱和重设密码的页面，加上签发令牌的 OAuth 2.1 和 OIDC 授权服务器。控制台、Edge 和直连路由服务的 智能体工具都按 OAuth 跳到这里登录，拿到的访问令牌交给入库服务和路由服务校验。设计见 [组织与权限.md](../../docs/layers/组织与权限.md#登录)。

页面和 Better Auth 在同一个 Nuxt 应用里，由服务端渲染，都在 `/auth` 下；Better Auth 的接口在 `/auth/api`，签发方是 `<对外的源>/auth`。这个应用自己的约定和例外写在 [AGENTS.md](AGENTS.md)。

## 依赖

| 依赖 | 用途 |
|---|---|
| Postgres | 账号、身份绑定、会话、验证码、签名密钥、OAuth 的客户端和令牌、限流计数；和其他服务共用一个库，表名不重复 |
| SMTP | 发验证码、“账号已存在”、邀请和审批结果的邮件；本地用 Mailpit |
| Google、GitHub | 可选：第三方账号登录，配了凭据才启用 |
| 入库服务、路由服务 | 令牌的受众：控制台的令牌 `aud` 是 `<对外的源>`，Edge 和 智能体工具的是 MCP 的资源 `<对外的源>/mcp`（两个服务都接受），也可以是路由服务的 `<对外的源>/api`；它们的资源元数据（RFC 9728）指回这里 |
| OpenTelemetry 后端 | 可选：Collector 或兼容 OTLP 的后端（如 Langfuse），接收链路、指标和日志，见[可观测.md](../../docs/layers/可观测.md) |

主要的库：Nuxt（4.7.1）、Better Auth（1.7.30：邮箱和密码、第三方账号、username、email OTP、两步验证和 JWT 插件，`@better-auth/oauth-provider` 的 OAuth 2.1 授权服务器和设备授权，`@better-auth/passkey` 的通行密钥）、Drizzle ORM（0.45.4，node-postgres）和 drizzle-kit（0.31.11）、esbuild（0.28.2，打包迁移命令、输出预加载文件）、@t3-oss/env-core（0.13.11）和 zod（4.6.7，环境变量）、@nuxtjs/i18n、Nodemailer、pino（10.4.0，日志）、VueUse、uqr（0.1.3，两步验证的二维码）、simple-icons（16.41.0，Google 和 GitHub 的图标）；遥测用 OpenTelemetry 的 Node SDK、自动插桩和 import-in-the-middle，版本和原因见[可观测.md](../../docs/layers/可观测.md#各服务记什么)；基础组件和主题用 `packages/typescript/shadcn`，标志用 `packages/typescript/components`，文案用 `packages/typescript/i18n` 的 `auth` 作用域，选租户页调用账号级接口用 `packages/typescript/queries` 生成的请求函数和 `models` 里的字段限制。

## 代码结构

```
nuxt.config.ts               app.baseURL 为 /auth/，同样作用于服务端的路由（2026-12-16 实测）；语言用 no_prefix 策略和 language cookie；Nitro 从 server/telemetry.mjs 追踪遥测的依赖
drizzle.config.ts            drizzle-kit 从 server/schemas 生成 migrations
i18n/i18n.config.ts          语言包、数字和日期格式
app/
├── app.vue                  按界面语言设 html 的 lang，固定用深色主题（dark 类）
├── pages/                   signin（先填邮箱再填密码；失败太多时显示倒计时）、signup（邮箱和密码）、verify（6 位验证码）、reset（邮箱、验证码、新密码，最后是完成页）、select（选租户：可进的租户、待接受的邀请、新建租户；平台上还没有租户时提示新建的人会成为系统管理员）、consent（授权确认）、device（输入设备码）、account（账号安全，模拟期间只读）
├── components/              Frame（卡片：顶栏是标志和帮助，正文是图标、标题和说明，底部是安全提示；卡片下方切换语言）、Help（登录遇到问题时的说明）、Action（主按钮）、Email、Password（可切换显示，可带规则提示）、Code（6 位验证码）、Social（配置了的 Google、GitHub 按钮）、Resend（重发验证码和倒计时）、Grant（授权确认和设备码页列出客户端、scope 和资源）、account/（账号页的各节）
├── composables/auth.ts      Better Auth 的 Vue 客户端；登录后继续 OAuth 授权或回到首页；按错误码取文案
└── utils/clock.ts           秒数格式化成 m:ss
server/
├── config.ts                用 @t3-oss/env-core 声明并校验全部环境变量
├── logger.ts                pino 日志，写到 stderr
├── migrate.ts               迁移命令：执行迁移；构建时由 esbuild 打包成 .output/migrate.cjs
├── telemetry.mjs            遥测的预加载：按 OTEL_* 环境变量启动 OpenTelemetry 的 SDK 和插桩；构建时由 esbuild 输出成 .output/server/telemetry.mjs，用 node --import 先于服务加载
├── api/[...].ts             /auth/api/** 交给 Better Auth
├── api/providers.get.ts     /auth/api/providers：已启用的第三方账号
├── routes/.well-known/      RFC 8414 和 OIDC 的发现文档，地址是 /auth/.well-known/…
├── routes/impersonate.get.ts /auth/impersonate：控制台带着模拟许可跳到这里，转给 GET /auth/api/impersonate
├── plugins/database.ts      启动时校验环境变量、检查连得上数据库，失败时退出进程
├── plugins/telemetry.ts     关闭时最多等 10 秒把遥测数据发完
├── plugins/registry.ts      启动时等组织与权限模块发布注册表，补上产品的 scope、登记首方客户端，就绪前请求挂起
├── plugins/mail.ts          多实例里只有取到 advisory lock 的一个读模块的审计，逐条给邀请和审批结果发邮件，按收件人的语言；交给 SMTP 之后才移游标（至少发一次），游标存在 cursor 表，第一次运行从最新的一条开始；永久拒收的跳过，暂缓的最多重试 30 分钟
├── services/auth.ts         Better Auth 的配置：插件和限流；账号的附加字段 language，建会话时按请求的 language cookie 或 Accept-Language 更新（模拟会话除外）；注册时按邮箱生成用户名；登录后选租户（postLogin）；令牌的租户和模拟声明（customAccessTokenClaims，签发和续期时核对成员和模拟记录）；模拟期间拦下改密码等操作（hooks.before）；在钩子里记登录和签发令牌的指标
├── services/tenancy.ts      自定义插件 tenancy()：会话的 tenant、actor 字段和 cursor 表；POST /auth/api/tenant 选租户；GET /auth/api/impersonate 开始模拟，在 verification 表里记下许可已用，系统管理员的会话存进签名的 admin_session cookie；DELETE /auth/api/impersonate 结束模拟
├── services/registry.ts     读注册表、登记客户端，给出就绪信号
├── services/schema.ts       pnpm generate 时给 Better Auth 的 CLI 读的配置
├── repositories/            database.ts 是 Drizzle 的连接；clients.ts 按注册表登记控制台和 Edge；users.ts 读写账号的语言
├── schemas/index.ts         表，由 Better Auth 的 CLI 按配置（插件和账号的附加字段）生成
├── clients/directory.ts     只读组织与权限模块的表：nodes、members、impersonations、registry 和 audits
└── clients/mail.ts          发邮件，记发信的指标；按 Nodemailer 错误上的 SMTP 命令和 permanent 区分永久拒收和暂缓
migrations/                  drizzle-kit 生成的迁移
```

注册、限流、验证码、令牌、选租户、首方客户端和邮件的行为见[组织与权限.md 的登录](../../docs/layers/组织与权限.md#登录)，模拟见[模拟](../../docs/layers/组织与权限.md#模拟)。

## 配置

只读环境变量，在 `server/config.ts` 用 @t3-oss/env-core（0.13.11）加 zod 声明（[决策 50](../../README.md#关键决策)），启动时一次校验，缺的或不对的变量全部列出后退出。开发时 `nuxt dev` 用 `--dotenv` 读仓库根目录和本目录的 `.env`，`pnpm start`、`pnpm migrate`、`pnpm generate` 用 Node 的 `--env-file-if-exists` 读同样两个文件：进程里已有的环境变量优先，其次是本目录的，最后是根目录的；`.env` 不入库，照根目录和本目录的 `.env.example` 建，里面是本机开发的示例值，`DATABASE_URL` 在根目录。环境变量设成空值等于没设：

| 变量 | 默认值 | 说明 |
|---|---|---|
| `HOST`、`PORT` | Nuxt 的默认值 | 监听地址，由 Nuxt（开发）和 Nitro（运行）自己读；本机开发是 `127.0.0.1`、`5190` |
| `DATABASE_URL` | 无，必填 | Postgres 的完整地址，带用户名和密码，如 `postgres://skillroute:<密码>@127.0.0.1:5432/skillroute`；密码里的特殊字符按 URL 编码 |
| `BETTER_AUTH_URL` | 无，必填 | 对外的地址，只取源（scheme、主机和端口），本机开发是控制台开发服务器的 `http://localhost:5180`：签发方是 `<源>/auth`，受保护资源是 `<源>`、`<源>/api` 和 `<源>/mcp`，`<源>` 上的 http 回调地址也接受；启动时按它写控制台的回调地址。入库服务和路由服务按同一个源推出签发方和受众 |
| `BETTER_AUTH_SECRET` | 无，必填 | 加密会话 cookie 和 JWT 私钥，至少 32 个字符，如 `openssl rand -base64 32` 的输出 |
| `SMTP_URL` | 无，必填 | Nodemailer 的连接地址，如 `smtps://<用户>:<密码>@smtp.example.com`；本机开发发往 Mailpit 的 `smtp://127.0.0.1:1025` |
| `SMTP_FROM` | `skillroute <noreply@skillroute.local>` | 发件人 |
| `GOOGLE_CLIENT_ID`、`GOOGLE_CLIENT_SECRET` | 空 | Google 登录的凭据，两个都填才启用；在 Google 的开发者后台登记回调地址 `<源>/auth/api/callback/google` |
| `GITHUB_CLIENT_ID`、`GITHUB_CLIENT_SECRET` | 空 | GitHub 登录的凭据，两个都填才启用；在 GitHub 的 OAuth App 里登记回调地址 `<源>/auth/api/callback/github` |

遥测不在 `server/config.ts` 里声明，只读 OpenTelemetry 的标准环境变量，由预加载的 SDK 读，服务名默认 `skillroute-login`，规则见[可观测.md](../../docs/layers/可观测.md#配置)。

## 运行

Node 26 以上。本机的 Postgres 有 `skillroute` 库，照根目录和本目录的 `.env.example` 建 `.env`，在根目录的填完整的 `DATABASE_URL`，在本目录的填 `BETTER_AUTH_SECRET`。和其他服务一起启动用根目录的 `pnpm migrate`、`pnpm dev`（[决策 52](../../README.md#关键决策)）；单独运行时在仓库根目录：

```bash
pnpm install
docker run -d --name mailpit -p 127.0.0.1:1025:1025 -p 127.0.0.1:8025:8025 axllent/mailpit:v1.35.1
pnpm --filter @skillroute/login migrate     # 第一次运行或迁移有更新时
pnpm --filter @skillroute/login dev
pnpm --filter @skillroute/login generate    # 改了 Better Auth 的插件或附加字段后重新生成 server/schemas 和迁移
pnpm --filter @skillroute/login typecheck
```

开发服务器监听 `.env` 里的 `HOST`、`PORT`，从控制台的开发服务器打开，如 `http://localhost:5180/auth/signin`（`/auth/` 本身没有页面），它把 `/auth` 和按路径插入的发现地址转发过来，见[控制台的运行](../web/README.md#运行)。发出的邮件在 Mailpit 的网页 `http://127.0.0.1:8025` 查看。

## 部署

- 构建：在仓库根目录 `pnpm --filter @skillroute/login build`（根目录的 `pnpm build` 也会构建它），产物在本目录的 `.output`：Nitro 的服务、打包好的迁移命令 `.output/migrate.cjs` 和遥测的预加载 `.output/server/telemetry.mjs`；遥测的依赖由 Nitro 追踪进 `.output/server/node_modules`，运行时不用再装依赖。部署时把 `.output` 和 `migrations/` 放在同一个目录，在这个目录运行，环境变量写在它的 `.env` 或进程的环境变量里。
- 运行：Node 26 以上，`node --env-file-if-exists=.env --import ./.output/server/telemetry.mjs .output/server/index.mjs`，先用 `--import` 加载遥测再启动服务。
- 迁移只由 `migrate` 命令执行（[决策 51](../../README.md#关键决策)），部署时由人运行：在同一个目录执行 `node --env-file-if-exists=.env .output/migrate.cjs`，执行迁移（记录在 `drizzle.__drizzle_migrations`）；两个客户端在服务启动时登记；顺序见[组件与部署](../../README.md#组件与部署)。
- 环境变量校验不过或连不上数据库时进程退出，由进程管理器重启。启动时不核对迁移：没执行迁移也能启动，请求用到表时才失败。会话、验证码和限流计数都在 Postgres 里，可以开多个实例。
- 网关把 `/auth/*` 和根路径下按路径插入的发现地址转给它，`BETTER_AUTH_URL` 写网关的对外地址，如 `http://<主机>:8400`，见总文档的[组件与部署](../../README.md#组件与部署)。
