# AGENTS.md

本仓库的规范：[目录规范](#目录规范)说明东西放在哪，[编码规范](#编码规范)说明代码和文档怎么写。项目说明见 [README.md](README.md)。

## 目录规范

### 仓库

```
<仓库>/
├── README.md        总文档
├── AGENTS.md        规范（本文）
├── docs/            层文档（layers/）、插图（images/）和合并的对外接口文档（openapi.json）
├── apps/            有界面的应用
├── services/        服务端的服务
├── clients/         装在用户机器上的程序
├── sdks/<语言>/     对外发布的开发包
├── packages/<语言>/ 仓库内共享的库
├── plugins/         宿主插件
└── docker/          compose、网关等编排文件
```

- 能运行的单元按在哪运行分目录，一个目录一个，自带构建文件和 README；库按语言分目录，语言名用 `typescript`、`go`、`python`。没有内容就不建目录。
- 应用之间只依赖接口契约，不引用彼此的代码；两个应用收发同一份数据结构时，放进 `packages/<语言>/` 的一个包共用。
- `packages/go/` 是一个 Go 模块，子目录是包；`packages/typescript/`、`packages/python/` 下一个目录一个包。
- 包只经包根导入和导出：包里的子目录是它的内部实现，对外的名字都由包根导出，Go 的根包用类型别名、常量和转发的函数导出子包里的名字（子包放在包的 `internal/` 下，由工具链拦住外部导入），TypeScript 是包根的 `index.ts`，Python 是包的 `__init__.py`；使用方只导入包根。生成的代码按生成工具的写法引用子路径，样式这类不能经入口转出的文件按文件导入。
- 工作区：Go 模块登记在 `go.work`，`go.mod` 用 `replace` 指向 `packages/go`；TS 包和 `apps/` 下的应用登记在 `pnpm-workspace.yaml`；Python 的服务和包是根目录 `pyproject.toml` 里 uv 工作区的成员。

### 文档

- README.md 写范围、架构、关键决策、调研结论和术语；`docs/layers/` 每层一份，只写该层的设计；应用的 README.md 写职责、依赖、代码结构、配置、运行和部署。
- 除 README.md、AGENTS.md 外文件名用中文，与一级标题或图题一致，如 `docs/layers/数据层.md`、`docs/images/总体架构.svg`。
- 图只放 SVG；需要 PNG 时临时导出，不入库。

### TypeScript 包

`packages/typescript/<包>`，包名 `@<仓库>/<包>`，依赖只沿表的方向：

| 包 | 内容 | 依赖 |
|---|---|---|
| models | 从服务契约生成的类型和 zod 模型；契约之外手写的模型，如路由的 search 参数 | — |
| queries | 生成的请求函数和 TanStack Vue Query 代码；手写的 QueryClient 配置、接口错误和失效工具 | models |
| i18n | 语言包和数字、日期格式 | — |
| composables | Vue 组合式函数 | models、queries、i18n |
| shadcn | shadcn-vue 生成的基础组件和主题 | — |
| components | 业务组件：页面骨架、图表、筛选、表格、数据展示 | models、shadcn |

- 代码直接放在包目录，不建 `src/`，直接导出源码；每一级目录用 `index.ts` 集中导出，外部只从包根导入，重名的子目录用 `export * as`，如 `import { ingest } from '@skillroute/queries'`、`import { Button } from '@skillroute/shadcn'`。
- `exports` 导出 `.`；按服务生成的 `./<服务>` 和 `shadcn` 的 `./components/*` 只给生成的代码互相引用，`./theme.css` 是样式文件。
- `models/<服务>`、`queries/<服务>` 由 Orval 按 `orval.config.ts` 从各服务的 `docs/openapi.json` 生成，不放手写的文件。

### 管理控制台

`apps/web` 用 TanStack Router 的文件路由，`src/` 参照它的官方示例（2026-12-02 查阅）：

- `main.ts` 挂载应用，`router.ts` 创建路由；`routes/` 是路由，`routeTree.gen.ts` 由插件生成；`components/`、`composables/`、`utils/` 放跨路由的组件、组合式函数和辅助代码。
- 一个路由两个文件：`<路由>.ts` 声明 search 校验、`beforeLoad`、`staticData`，`<路由>.component.vue` 是页面。`__root` 放界面语言、通知、404，`_shell` 放外壳和导航，菜单在 `_shell/-components/menu.ts`。
- 只给一个路由用的组件放同级的 `-components/`，跨区域的放 `src/components/`，能复用的放 `packages/typescript/components`；目录集中导出，路由文件除外。

### 登录服务

`apps/login` 是 Nuxt 4 应用，登录页面和 Better Auth 在一起，目录按 Nuxt 的约定：

- `app/pages/` 是页面，`app/components/`、`app/composables/` 放组件和组合式函数；基础组件和主题直接用 `packages/typescript/shadcn`，不用 shadcn-nuxt 另生成一份。
- `server/` 是服务端：环境变量只在 `server/config.ts` 读取；`server/api/` 挂 Better Auth 的处理函数和自己的接口，`server/routes/` 放 `/auth/api` 之外的地址，如 `/.well-known/` 下的发现文档；Better Auth 的实例和用例放 `server/services/`，数据库连接和首方客户端的登记放 `server/repositories/`，表放 `server/schemas/`，读组织与权限模块的表和发邮件放 `server/clients/`，每个目录用 `index.ts` 集中导出；启动时的检查和读事件流的后台任务放 `server/plugins/`；`server/migrate.ts` 是迁移命令，执行根目录 `migrations/` 里的迁移，构建时由 esbuild 打包成 `.output/migrate.cjs`；首方客户端在启动时按组织与权限模块发布的注册表登记。
- 接口由 Better Auth 和 OAuth、OIDC 的规范定义，不另写契约，也没有 `openapi` 命令；表由 Better Auth 的插件定义，见[生成的代码](#生成的代码)。

### 服务与客户端程序

`services/` 下的服务按下面的结构组织，Go 和 Python 用同样的层名；`clients/` 下的程序按需取用，没有表和契约就不建对应的目录。

```
<服务>/
├── <代码>/           Go：internal/；Python：src/<服务>/
│   ├── api/          路由登记、处理函数、中间件、请求级依赖
│   ├── models/       接口的请求、响应和校验规则
│   ├── services/     应用服务
│   ├── domain/       领域类型、规则和接口，不做 I/O
│   ├── schemas/      表，一张表一个类型
│   ├── repositories/ 服务自己的数据：数据库、向量库、对象存储
│   ├── clients/      别人的系统：其他服务、模型、第三方 API、git、本地文件
│   ├── tasks/        后台任务和定时任务
│   └── app/          读配置、组装、启动和关闭
├── migrations/       表结构变更
├── queries/          Go：sqlc 的 SQL
├── docs/openapi.json 接口契约
└── README.md
```

- 入口：Go 是根目录的 `main.go`，Python 是包里的 `main.py`（登记在 `[project.scripts]`）；`serve` 启动，`migrate` 执行迁移，`openapi` 输出契约，其余按需。构建文件（`go.mod`、`sqlc.yaml`、`pyproject.toml`、`Dockerfile`）和配置文件（`config.yaml`、`.env.example`）放根目录。
- `api` 的 `routes` 文件集中登记全部路由（方法、路径、operationId、tag、摘要、错误码），处理函数按资源分文件，只取参数、调服务、写响应；`services` 一个用例一个方法，参数用结构体，负责 `models` 和 `schemas` 互相转换。
- 依赖方向：`api`、`tasks` → `services` → `repositories`、`clients`；`repositories` → `schemas`。`models` 只在 `api`、`services` 用，`schemas` 只在 `services`、`repositories` 用；`domain` 不依赖任何层和基础设施库，各层都可以引用。
- 层内按资源分文件，文件名用复数，如 `skills.go`；一层超过 15 个资源文件，或出现第二组互不相关的资源时，按功能分子目录，子目录里仍按资源分文件。不建 `utils`、`core` 这类看不出内容的目录。
- 只有工具链按语言区分：Go 一个目录一个包，层之间按包导入，服务的顶层不汇总导出；Python 每个层目录的 `__init__.py` 导出对外的名字，层之间只从层包导入，顶层包不汇总导出。用到 `packages/` 里的包时只导入包根，见[仓库](#仓库)。

## 编码规范

### 通用

- 只有文档和语言包用中文；代码、日志、错误信息、接口契约里的说明（tag、summary、description）、命令行帮助、配置文件和编排文件都用英文；界面文字放进语言包。
- 命名用行业通用的英文单词，优先一个单词，不用缩写和生造词；不用 `skillOf`、`toSkill`、`fromRow` 这类拼接介词的名字，转换和取值的函数按返回的东西取名（如 `s.skill(row)`），撞名时换一个同义的通用单词；同一个概念在代码、文案、接口和文档里用同一个词；`models`、`schemas` 里的类型名在服务内唯一。
- 不写注释，靠命名和结构表达意图；只保留编译指令和生成代码自带的标记。
- 简单：职责清晰，不重复，不过度抽象，参数通用；先做最小的完整方案。
- 优先用成熟的开源库，不自研同类功能。
- 不留冗余：不加用不到的代码、配置、环境变量、字段和文档；不为兼容旧代码或旧数据保留分支。
- 配置只由 `app` 读取，集中在应用自己的目录，照 @t3-oss/env-core 的做法：地址、端口、目录、密钥和功能开关是环境变量，在一处声明全部变量和校验规则，启动时一次校验、列出全部错误，地址类不给代码里的默认值；提交的 `config.yaml` 只写不随环境变的结构，可以没有。环境变量从应用目录的 `.env` 读取，`.env` 不入库，提交的 `.env.example` 列出本地开发要设的变量和示例值，其余变量和默认值写在应用的 README；优先级是环境变量、配置文件、代码里的默认值。一个值只写一处：代码里有默认值的、能从别的值推出来的都不再配置；嵌套的结构只写在 YAML 里，环境变量只覆盖单个值，沿用通行的名字，如 `HOST`、`PORT`、`DATABASE_URL`、`OPENAI_BASE_URL`、`OPENAI_MODEL`、`OPENAI_API_KEY`、`AWS_*`，不按层级拼名字。连接地址写完整，凭据在地址里，一个连接一个变量，如 `DATABASE_URL=postgres://<用户>:<密码>@<主机>:<端口>/<库>`、`SMTP_URL`，带凭据的地址整体当密钥写在 `.env`，不把用户名、密码拆成 `PGPASSWORD` 这类单独的变量；协议不支持把凭据放进地址时（HTTP 接口的 API key、S3）才另给密钥变量。

### 生成的代码

- 表只手写一份：Go 手写 SQL，用 `sqlc generate` 生成 `schemas`；Python 手写 SQLAlchemy 的 `schemas`，用 Alembic 生成迁移；TypeScript 用 Drizzle 定义 `schemas`，用 drizzle-kit 生成迁移，登录服务的 `schemas` 由 Better Auth 的 CLI 按插件配置生成。迁移只向前，只由服务的 `migrate` 命令执行，部署时由人运行，服务启动时和 compose 都不执行；一张表只有一个服务写，读别的服务的表时不改它的结构。
- 契约只手写一份：`openapi` 命令从 `models`、共用的数据结构和路由登记生成 `docs/openapi.json`，再在根目录运行 `pnpm generate` 生成前端的 `models`、`queries`，并按 `openapi-merge.json` 把各服务的契约按网关的路径合并成 `docs/openapi.json`；Go 调其他服务的客户端用 oapi-codegen 从对方的契约生成（`go generate`），只生成用到的操作。
- 生成的代码、迁移和契约都提交、不手改；CI 检查 `sqlc diff`、`alembic check` 和重新生成后的 `git diff --exit-code`。

### TypeScript 和 Vue

- 用 `<script setup lang="ts">`；样式只写 Tailwind 的类，主题变量在 `packages/typescript/shadcn/theme.css`。组件用 shadcn-vue（reka-ui），图标用 Lucide；控制台的路由、查询、表格、表单用 TanStack，表单的校验用 zod 模型，图表用 Unovis（经 shadcn-vue 的图表组件），按授权码 + PKCE 向登录服务取令牌、续期和退出用 oidc-client-ts。页面不手写这些库已有的东西：不画 SVG 图表，不拼 `<table>`，不用 `<ul>` 拼卡片列表，不自己做头像、进度条、弹层和表单校验。
- 登录服务的页面调用 Better Auth 用它的 Vue 客户端；国际化用 @nuxtjs/i18n 的 `no_prefix` 策略，因为 Better Auth 配置里的登录页、授权确认页、选租户页和设备码页的地址是固定的，不能带语言前缀；邮件用 Nodemailer，数据库用 Drizzle ORM 和 node-postgres，Better Auth 经它的 Drizzle 适配器读写；配置只读环境变量，在 `server/config.ts` 用 @t3-oss/env-core 加 zod 声明，沿用 `DATABASE_URL`、`BETTER_AUTH_SECRET`、`BETTER_AUTH_URL` 这些通行的名字，监听地址是 Nuxt 和 Nitro 自己读的 `HOST`、`PORT`，开发时 Nuxt 读 `.env`，运行时用 Node 的 `--env-file-if-exists=.env`。控制台的开发服务器同样在 `vite.config.ts` 用 @t3-oss/env-core 声明监听地址和转发目标，用 Vite 的 `loadEnv` 读 `.env`，不用 `VITE_` 前缀，构建时不校验。
- 依赖写在用到它的 `package.json` 里，写具体版本，工作区内的包写 `workspace:*`。TypeScript 用 7，含 `.vue` 的包用 6（vue-tsc 3.3 还不支持 7）；在根目录运行 `pnpm typecheck`。
- 请求带界面语言的 `Accept-Language`；失败时抛出带 `status` 和 `info`（错误响应体）的 Error，成功时直接返回数据；界面直接显示服务端已本地化的 `detail` 和字段的 `message`；登录服务的错误按 Better Auth 的错误码在语言包的 `auth` 作用域里取文案。
- 页面在 `staticData` 里声明页面，菜单项、面包屑和标题都按页面取；菜单链接用 `linkOptions`；没有自己内容的索引路由在 `beforeLoad` 里抛出 `redirect`。
- search 参数用 zod 模型校验，字段写成 `.default(x).catch(x)`，路由加 `stripSearchParams`；用 `getRouteApi(<路由 ID>)` 的 `useSearch()` 读取、`useNavigate()` 修改。
- 国际化用 vue-i18n 的组合式 API（登录服务经 @nuxtjs/i18n），两个应用共用 `packages/typescript/i18n` 的语言包：`zh-CN.ts` 是类型来源，`en-US.ts` 标注为同一类型；界面文字都用 `t()` 取，两个语言包同时加键；键按 `ui`、`shell`、每种枚举、每个页面分作用域；数据里只放枚举值和中性的时间，显示时再翻译和格式化，计数用复数写法，嵌进加粗的数字用 `I18nT`；可见性、角色、通道这类枚举值也翻译，语言包里没有的值（如自定义的通道名）原样显示；客户的数据和技术标识（URI、命名空间、MCP 的工具名）不翻译。

### Go

- 用 huma（humago 接标准库的 `ServeMux`）、pgx、sqlc（开 `emit_db_tags`，可选筛选写在查询里，如 `(@tag = '' OR …)`）、goose、River、cobra、`log/slog`，配置用 yaml.v3（`KnownFields`）读文件、caarlos0/env 按 `env` 标签覆盖、godotenv 的 autoload 读 `.env`；响应用 `encoding/json/v2` 编码，不手工把 nil 切片换成空切片。
- 同名的包同时导入时用固定的别名；各模块共用仓库根目录的 `.golangci.yml`，在模块目录运行 `golangci-lint run ./...` 和 `sqlc diff`。

### Python

- 用 FastAPI、Pydantic（`extra="forbid"`）、SQLAlchemy 2、Alembic、typer，配置用 pydantic-settings（环境变量优先于配置文件）、python-dotenv 读 `.env`；用 uv 管理依赖和运行，`uv run ruff format`、`uv run ruff check`。

### 接口

契约是服务自己的 `docs/openapi.json`，按 HTTP 和 OpenAPI 3.1 的通行写法：

- 请求体和响应体是 JSON 对象，字段名用 snake_case，时间用 RFC 3339、字段名以 `_at` 结尾。
- schema（即 `models` 里的类型）用名词，不加 `Request`、`Response` 后缀；同一个概念在各服务里同名同字段，如 `Visibility`、`ErrorModel`。不写 `title`，说明用英文；对象都是 `additionalProperties: false`；可空写成 `type: [..., "null"]`；数组不为 null，没有内容时返回 `[]`。
- 列表响应包一层对象，schema 名和数组字段用同一个复数名词，如 `Skills{skills}`；分页用 `after`、`limit`，响应里的 `next` 是下一页的游标。
- 路径里的技能写作 `{skill}`：去掉 `skill://` 的 URI，整体 URL 编码。operationId 用短横线连接的动词短语，如 `list-skills`；tag 和 summary 用英文。
- 入参严格按契约校验：契约外的字段、类型不对的值返回 422；`Content-Type` 缺失或不对返回 415，`detail` 是 `Unsupported request body type`。
- 每个操作有 summary 和 description：description 写清谁能调（权限和范围）、副作用、分页和筛选，以及列出的错误码各在什么时候出现；每个参数和字段都有说明：含义、格式和单位、何时为空或省略、默认值、枚举值各是什么意思。
- 按状态码列出全部响应，不写 `default`；同一个状态码在各服务用同一句说明，如 404 `Resource not found or not visible`、422 `Request validation failed`。
- 错误按 RFC 9457 返回，类型 `application/problem+json`，`ErrorModel` 的字段是 `type`、`title`、`status`、`detail`、`instance`、`errors`；`title` 是标准短语，`detail` 说明原因。校验失败 422；不存在或看不到 404，路径不存在时 `detail` 是 `Endpoint not found`；方法不对 405，`detail` 形如 `Method POST not allowed` 并带 `Allow` 头；外部系统失败 502；内部错误 500，不暴露细节。
- 校验失败时 `detail` 是 `Request validation failed`，字段问题逐条放在 `errors`（`message`、`location`、`value`）：`location` 形如 `body.filter.os`，缺少的字段指向它自己，请求体整体有问题时是 `body`；缺少字段时省略 `value`；`message` 用下表的措辞，与 huma 的默认文案一致：

| 问题 | `message` |
|---|---|
| 缺少字段或请求体 | `required` |
| 不认识的字段 | `unexpected property` |
| 类型不对 | `expected string`、`expected integer`、`expected number`、`expected boolean`、`expected array`、`expected object` |
| 不在可选值里 | `expected value to be one of "public, internal, private"` |
| 数值超出范围 | `expected number >= 1`、`expected number > 0`、`expected number <= 100`、`expected number < 100` |
| 字符串长度超出范围 | `expected length >= 1`、`expected length <= 2000` |
| 数组元素个数超出范围 | `expected array length >= 1`、`expected array length <= 10` |
| 请求体不是 JSON | `invalid JSON` |

- 错误信息按请求的 `Accept-Language` 本地化，支持 `en-US`（默认）和 `zh-CN`：`detail` 和 `errors[].message` 翻译，`title`、`type` 和契约里的说明不翻译；响应带 `Content-Language` 和 `Vary: Accept-Language`。代码里只写英文原文，作为语言包的键；格式化的参数随错误一起保存，写响应时再按语言格式化。语言包是英文原文到译文的 JSON，一种语言一个文件（英文是原文，不另建文件），放在写响应的那一层：共用的文案在 `packages/go/rest/locales/`，服务自己的在 `internal/api/locales/`（Python 在 `api/locales/`）。
- 登录服务例外：它的接口和错误格式沿用 Better Auth（`code`、`message`）和 OAuth（RFC 6749 的 `error`、`error_description`），不受本节约束，错误也不按 `Accept-Language` 本地化，由它自己的页面按错误码翻译；它自己加的接口（如健康检查）遵守本节。

### 文档内容

- 图片用 `<img src="…" alt="图题">` 引用，不用 `![图题](…)`：中文路径会被编码，有的预览器找不到文件。
- 改设计时先改 README 的关键决策，再同步层文档；只写最终的设计，不写实施计划，不保留被替换的方案。
- 要实测的地方标【需实测】，实测后改成结论；外部规范和第三方项目的结论注明版本或日期，如 MCP 2026-07-28、2026-11-30 查阅。
