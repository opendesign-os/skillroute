# 登录服务

skillroute 的登录服务：注册、登录、验证邮箱和重设密码的页面，加上签发令牌的 OAuth 2.1 和 OIDC 授权服务器。控制台、Edge 和直连路由服务的 MCP 宿主都按 OAuth 跳到这里登录，拿到的访问令牌交给入库服务和路由服务校验。设计见 [组织与权限.md](../../docs/layers/组织与权限.md#登录)。

页面和 Better Auth 在同一个 Nuxt 应用里，由服务端渲染，都在 `/auth` 下；Better Auth 的接口在 `/auth/api`，签发方是 `<对外的源>/auth`。

## 依赖

| 依赖 | 用途 |
|---|---|
| Postgres | 账号、身份绑定、会话、验证码、签名密钥、OAuth 的客户端和令牌、限流计数；和其他服务共用一个库，表名不重复 |
| SMTP | 发验证码邮件；本地用 Mailpit |
| Google、GitHub | 可选：第三方账号登录，配了凭据才启用 |
| 入库服务、路由服务 | 令牌的受众：控制台的令牌 `aud` 是 `<对外的源>`，Edge 和 MCP 宿主的是 `<对外的源>/router` 或 `<对外的源>/router/mcp`；它们的资源元数据（RFC 9728）指回这里 |
| OpenTelemetry 后端 | 可选：Collector 或兼容 OTLP 的后端（如 Langfuse），接收链路、指标和日志，见[可观测.md](../../docs/layers/可观测.md) |

主要的库：Nuxt（4.7.1）、Better Auth（1.7.30：邮箱和密码、第三方账号、username、email OTP、JWT 和 OAuth 2.1 授权服务器插件）、Drizzle ORM（0.45.4，node-postgres）和 drizzle-kit（0.31.11）、esbuild（0.28.2，打包迁移命令、输出预加载文件）、@t3-oss/env-core（0.13.11）和 zod（4.6.7，环境变量）、@nuxtjs/i18n、Nodemailer、VueUse、simple-icons（16.41.0，Google 和 GitHub 的图标）；遥测用 OpenTelemetry 的 Node SDK、自动插桩、console 的插桩和 import-in-the-middle，版本和原因见[可观测.md](../../docs/layers/可观测.md#各服务记什么)；基础组件和主题用 `packages/typescript/shadcn`，标志用 `packages/typescript/components`，文案用 `packages/typescript/i18n` 的 `auth` 作用域。

## 代码结构

```
nuxt.config.ts               app.baseURL 为 /auth/；语言用 no_prefix 策略和 language cookie；Nitro 从 server/telemetry.mjs 追踪遥测的依赖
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
├── logger.ts                pino 日志，写到 stderr，在链路里时带 trace_id、span_id
├── migrate.ts               迁移命令：执行迁移；构建时由 esbuild 打包成 .output/migrate.cjs
├── telemetry.mjs            遥测的预加载：按 OTEL_* 环境变量启动 OpenTelemetry 的 SDK 和插桩；构建时由 esbuild 输出成 .output/server/telemetry.mjs，用 node --import 先于服务加载
├── api/[...].ts             /auth/api/** 交给 Better Auth
├── api/providers.get.ts     /auth/api/providers：已启用的第三方账号
├── routes/.well-known/      RFC 8414 和 OIDC 的发现文档，地址是 /auth/.well-known/…
├── routes/impersonate.get.ts /auth/impersonate：控制台带着模拟许可跳到这里，交给模拟入口建会话
├── plugins/database.ts      启动时校验环境变量、检查连得上数据库，失败时退出进程
├── plugins/telemetry.ts     关闭时最多等 10 秒把遥测数据发完
├── plugins/registry.ts      启动时等组织与权限模块发布注册表，补上产品的 scope、登记首方客户端，就绪前请求挂起
├── plugins/outbox.ts        多实例里只有取到 advisory lock 的一个读模块的事件流，发邀请和申请结果的邮件，游标存在 cursor 表
├── services/auth.ts         Better Auth 的配置：登录后选租户（postLogin）、令牌的租户和模拟声明、模拟期间拦下改密码等操作；在钩子里记登录和签发令牌的指标
├── services/tenancy.ts      会话的租户和模拟者字段、cursor 表、选租户和开始、结束模拟的接口
├── services/registry.ts     读注册表、登记客户端，给出就绪信号
├── repositories/            database.ts 是 Drizzle 的连接；clients.ts 按注册表登记控制台和 Edge
├── schemas/index.ts         表，由 Better Auth 的 CLI 按插件配置生成
├── clients/directory.ts     只读组织与权限模块的表：nodes、members、impersonations、registry、outbox
└── clients/mail.ts          发邮件，记发信的指标
migrations/                  drizzle-kit 生成的迁移
```

- 注册只填邮箱和密码。用户名（username 插件）只用来显示和得出个人空间的路径，不能用来登录：注册时取邮箱 @ 前面的部分，转成小写，其他字符换成 `-`，最长 60 个字符，被占用时加 `-2`、`-3`……，之后不能修改；第三方账号第一次登录时同样处理。
- 第三方账号：配了 Google 或 GitHub 的 client id 和 secret 才显示对应的按钮；回调地址是 `<对外的源>/auth/api/callback/google` 和 `<对外的源>/auth/api/callback/github`，在两家的开发者后台登记。在 OAuth 授权中途用第三方账号登录，回来后继续原来的授权。邮箱和已有的本地账号相同时，只有本地邮箱已验证、且提供方确认了这个邮箱才绑定（Better Auth 1.7.30 的默认规则），否则提示先用邮箱和密码登录。
- 验证码（email OTP 插件）6 位，10 分钟内有效，库里只存哈希；验证邮箱后直接登录。重设密码先核对验证码（不消耗，错 3 次作废），再设新密码；设完旧会话全部失效。账号还没有密码时，重设就是设第一个密码，同时把邮箱标为已验证。
- 用已有的邮箱注册时页面照常往下走，不暴露邮箱注册过，改发“账号已存在”的邮件，指向重设密码页。
- `/auth/api/sign-in/email` 每个 IP 15 分钟内最多 5 次，超过时返回 429 和 `X-Retry-After`，登录页显示还要等多久。
- 访问令牌是 ES256 签名的 JWT，有效 10 分钟，带 `preferred_username` 和所选租户 `tenant`，模拟时另带 `act`（发起模拟的系统管理员的账号 ID）；签发前读模块的成员表，核对账号还是这个租户的在职成员，模拟的令牌还要核对模拟没结束、没超过 1 小时；refresh token 每用一次换一个新的，续期不带 `resource` 时沿用原来的 `aud`。
- 登录后选租户：授权流程在登录之后转到 `/auth/select`（oauthProvider 的 `postLogin`）。列出可进的租户和待接受的邀请、接受邀请、新建租户都调用组织与权限模块的账号级接口（同源，凭登录会话）；选定后登录服务核对模块的成员表，把租户记在会话上，再继续授权；只有一个可进的租户、没有邀请时直接选它。授权的引用（`consentReferenceId`）是这个租户，模拟时另带发起人。
- 模拟：控制台带着模块签发的一次性模拟许可转到 `/auth/impersonate`。登录服务按许可的 SHA-256 找到模块的模拟记录，在 `verification` 表里记下许可已用，为被模拟的账号建会话（带租户和发起人，最长 1 小时），把系统管理员原来的会话记在签名的 `admin_session` cookie 里，再转回控制台；结束或到期时控制台调用 `DELETE /auth/api/impersonate`，登录服务删掉模拟会话，换回系统管理员的会话。模拟的令牌在签发和续期时都核对模块里的模拟记录，模块在结束时删掉记录，续期就会失败。模拟期间改密码、两步验证、通行密钥、邮箱和绑定第三方账号的接口一律拒绝。
- 邮件：邀请成员、申请被批准或驳回时，由读模块事件流的后台任务发邮件；新申请通知审批人还没做，因为登录服务不判断谁能审批。
- 启动时按模块发布的注册表登记首方客户端，scope 是 `openid`、`profile`、`email`、`offline_access` 加注册表为它声明的产品 scope，已有的按当前的 `BETTER_AUTH_URL` 更新，都要求 PKCE、跳过授权确认：`skillroute-console`（回调和退出后的地址都是 `<对外的源>/login`）和 `skillroute-edge`（回调 `http://127.0.0.1/callback`；原生客户端的回环回调只允许端口不同，Edge 每次用随机端口也能通过，换了路径或不是回环地址时拒绝，2026-12-16 实测；`edge login` 完整的浏览器流程【需实测】）。

## 配置

只读环境变量，在 `server/config.ts` 用 @t3-oss/env-core（0.13.11）加 zod 声明（[决策 50](../../README.md#关键决策)），启动时一次校验，缺的或不对的变量全部列出后退出。开发时 Nuxt 读本目录的 `.env`，`pnpm start` 用 Node 的 `--env-file-if-exists=.env`；`.env` 不入库，照 `.env.example` 建，里面是本机开发的示例值。环境变量设成空值等于没设：

| 变量 | 默认值 | 说明 |
|---|---|---|
| `HOST`、`PORT` | Nuxt 的默认值 | 监听地址，由 Nuxt（开发）和 Nitro（运行）自己读；本机开发是 `127.0.0.1`、`5190`，镜像里由 compose 设成 `0.0.0.0`、`3000` |
| `DATABASE_URL` | 无，必填 | Postgres 的完整地址，带用户名和密码，如 `postgres://skillroute:<密码>@127.0.0.1:5432/skillroute`；密码里的特殊字符按 URL 编码 |
| `BETTER_AUTH_URL` | 无，必填 | 对外的地址，只取源（scheme、主机和端口），本机开发是控制台开发服务器的 `http://localhost:5180`：签发方是 `<源>/auth`，受保护资源是 `<源>`、`<源>/router` 和 `<源>/router/mcp`，`<源>` 上的 http 回调地址也接受；`migrate` 按它写控制台的回调地址。入库服务和路由服务默认按同一个源推出签发方和受众 |
| `BETTER_AUTH_SECRET` | 无，必填 | 加密会话 cookie 和 JWT 私钥，至少 32 个字符，如 `openssl rand -base64 32` 的输出 |
| `SMTP_URL` | 无，必填 | Nodemailer 的连接地址，如 `smtps://<用户>:<密码>@smtp.example.com`；本机开发发往 Mailpit 的 `smtp://127.0.0.1:1025`。用 compose 部署时 compose 总会设这个变量，本目录 `.env` 里的值不生效，要写在 `docker/.env` 里 |
| `SMTP_FROM` | `skillroute <noreply@skillroute.local>` | 发件人 |
| `GOOGLE_CLIENT_ID`、`GOOGLE_CLIENT_SECRET` | 空 | Google 登录的凭据，两个都填才启用 |
| `GITHUB_CLIENT_ID`、`GITHUB_CLIENT_SECRET` | 空 | GitHub 登录的凭据，两个都填才启用 |

遥测不在 `server/config.ts` 里声明，只读 OpenTelemetry 的标准环境变量，由预加载的 SDK 读，服务名默认 `skillroute-login`，规则见[可观测.md](../../docs/layers/可观测.md#配置)。

## 运行

Node 26 以上。本机的 Postgres 有 `skillroute` 库，照 `.env.example` 在本目录建 `.env`，填完整的 `DATABASE_URL` 和 `BETTER_AUTH_SECRET`。和其他服务一起启动用根目录的 `pnpm migrate`、`pnpm dev`（[决策 52](../../README.md#关键决策)）；单独运行时在仓库根目录：

```bash
pnpm install
docker run -d --name mailpit -p 127.0.0.1:1025:1025 -p 127.0.0.1:8025:8025 axllent/mailpit:v1.35.1
pnpm --filter @skillroute/login migrate     # 第一次运行、迁移有更新或改了 BETTER_AUTH_URL 时
pnpm --filter @skillroute/login dev
pnpm --filter @skillroute/login generate    # 改了 Better Auth 的插件配置后重新生成 server/schemas 和迁移
pnpm --filter @skillroute/login typecheck
```

开发服务器监听 `.env` 里的 `HOST`、`PORT`，从控制台的开发服务器打开，如 `http://localhost:5180/auth/signin`（`/auth/` 本身没有页面），它把 `/auth` 和按路径插入的发现地址转发过来，见[控制台的运行](../web/README.md#运行)。验证码邮件在 Mailpit 的网页 `http://127.0.0.1:8025` 查看。

## 部署

- 镜像：在仓库根目录 `docker build -f apps/login/Dockerfile .`。运行镜像是 node 的 slim 版，以 node 用户运行 Nitro 的产物，监听 3000；启动命令和 `pnpm start` 一样，先用 `--import` 加载 `.output/server/telemetry.mjs`，遥测的依赖由 Nitro 追踪进 `.output/server/node_modules`，镜像里不另装。
- 迁移只由 `migrate` 命令执行（[决策 51](../../README.md#关键决策)），部署时由人运行：镜像里是 `node .output/migrate.cjs`，执行迁移（记录在 `drizzle.__drizzle_migrations`），再登记两个客户端。用 compose 部署时是 `docker compose run --rm --no-deps login node .output/migrate.cjs`，顺序见[组件与部署](../../README.md#组件与部署)。
- 环境变量校验不过或连不上数据库时进程退出，由编排重启。启动时不核对迁移：没执行迁移也能启动，请求用到表时才失败。会话、验证码和限流计数都在 Postgres 里，可以开多个实例。
- 用 [docker/compose.yaml](../../docker/compose.yaml) 部署时，本目录的 `.env` 是 `env_file`；compose 覆盖 `HOST`、`PORT`（`0.0.0.0`、`3000`）、数据库地址（`docker/.env` 的 `DATABASE_URL`）、`BETTER_AUTH_URL`（`docker/.env` 的 `URL`，即网关的地址，如 `http://localhost:8400`）和 `SMTP_URL`（默认是 `local` profile 的 Mailpit，`smtp://mail:1025`，网页在 `http://127.0.0.1:8402`），透传 `docker/.env` 里的 `OTEL_*`，见总文档的[组件与部署](../../README.md#组件与部署)；入库服务和路由服务的容器按这个签发方地址取不到发现文档，也在那里说明。网关把 `/auth/*` 和根路径下按路径插入的发现地址转给它，见 [docker/Caddyfile](../../docker/Caddyfile)。
