# 管理控制台

skillroute 的管理控制台：成员、租户和命名空间的管理员、审计员、平台审核员和系统管理员在浏览器里浏览技能、修正生成结果、审核发布、共享和启用、审批申请、管理来源、目录和权限，并查看用量、调用记录、审计、健康清单、路由调试和评测。页面、导航和接口见 [展示层.md](../../docs/layers/展示层.md)。

页面数据都来自各服务的接口：读数据用 `packages/typescript/queries` 里生成的查询，写操作用生成的变更，成功后按查询键让相关的列表和详情重新获取。打开任何页面前先经登录服务登录（授权码 + PKCE），令牌只放在内存里，请求时带上 `Authorization: Bearer`；接口返回 401 时重新登录。能看到哪些菜单、页面和操作入口由 `GET /me` 返回的权限和范围决定（`_shell/-components/menu.ts` 的 `gates`，技能和版本页另看 `GET /skills/{skill}` 的 `permissions`），服务端仍会逐个校验。

## 依赖

| 依赖 | 用途 |
|---|---|
| 入库服务 | 管理接口和内嵌的组织与权限模块，契约见 [ingest/docs/openapi.json](../../services/ingest/docs/openapi.json)；构建产物由入库服务在根路径托管 |
| 路由服务 | 用量、调用记录、运行统计、路由调试、评测和文件预览，契约见 [router/docs/openapi.json](../../services/router/docs/openapi.json)，挂在同一个源的 `/router` 下 |
| 编码服务 | 运维页的服务状态，契约见 [encoder/docs/openapi.json](../../services/encoder/docs/openapi.json)，挂在同一个源的 `/encoder` 下 |
| 登录服务 | OIDC 授权码 + PKCE 登录、切换租户和模拟后的重新授权，用 oidc-client-ts；按入库服务的资源元数据（`/.well-known/oauth-protected-resource`，RFC 9728）找到它，账号安全页在它的 `/auth/account`，见 [apps/login](../login/README.md) |

主要的库：Vue 3、TanStack Router（按文件生成路由）、TanStack Query、TanStack Table、TanStack Form、Tailwind CSS 4、shadcn-vue（reka-ui）、Unovis（shadcn-vue 图表的底层，技能图谱也用它的 Graph 和 Heatmap）、vue-i18n、zod、VueUse、oidc-client-ts、markdown-it 和 Shiki（文件抽屉里的 Markdown 和代码高亮，组件在 `packages/typescript/components`）、Monaco Editor（VS Code 的编辑器内核，文件抽屉里查看和编辑文件，打进构建产物、打开时才加载）、Tailwind Typography（富文本排版）、swagger-ui-dist（`/docs` 的接口文档，自带 React）；调用服务的代码用 Orval 从各服务的契约生成。

## 代码结构

```
vite.config.ts               构建配置；开发服务器把接口转发给本机的各个服务
src/
├── main.ts                  创建应用：装上 i18n 和 QueryClient（401 时重新登录；变更按 meta 统一失效查询、弹出成功提示，失败时弹出服务端的 detail），给请求带上令牌和界面语言，挂载
├── router.ts                创建路由，注册路由和 staticData（页面）的类型
├── styles.css               Tailwind 入口和主题
├── routeTree.gen.ts         路由树，由 TanStack Router 插件生成
├── routes/                  页面：x.ts 声明路由（查询参数、页面），x.component.vue 是页面；有私有组件的页面是目录，组件放在它的 -components/
│   ├── __root.*             根路由、提示框、404 和出错页
│   ├── login.*              登录服务的回调；没带授权码时转去登录
│   ├── docs.*               接口文档：不用登录，用 Swagger UI 展示合并后的 docs/openapi.json
│   ├── _shell.*             外壳：没登录时跳转登录；侧栏（租户切换、分组菜单、为我开启的技能、最近访问）、顶栏（面包屑、搜索、新建、待办、账号菜单）、模拟横幅、命令面板，页面按 gates 判断有没有权限
│   └── _shell/              各页面；外壳的组件和菜单在 -components/（菜单、面包屑和权限门槛在 menu.ts）
├── components/              跨页面的组件：技能 URI、审核记录、开关（对自己的档位和开关）、申请权限、申请启用、出错和没有权限的提示、文件抽屉（按内容显示、编辑后保存为新版本）、表单弹窗、二次确认框、技能图谱的画布和三种图
├── composables/
│   ├── me.ts                useMe：GET /me，按权限和范围判断（held 任意范围、granted 本人之外的范围、covers 某个节点）
│   ├── directory.ts         useDirectory：成员和用户组，把成员 ID、账号 ID、用户组 ID 显示成名字
│   ├── rules.ts             启用规则的显示（主体、目标、定档的规则）和排序
│   ├── catalog.ts           useSkills 翻页取全部可见的技能；useCatalog 合上运行统计，算出健康清单
│   └── search.ts            useSearchParams：读写页面的查询参数
└── utils/
    ├── auth.ts              按资源元数据找到登录服务；登录、切换租户、退出、续期和令牌
    ├── cache.ts             技能相关的写操作成功后要重新获取的查询
    ├── display.ts           显示规则：URI、路径参数和版本号的写法，通道，可修正的字段，图表按本地日期分桶
    ├── atlas.ts             技能图谱：关系、配色、球体渐变、热度色阶和星图布局
    └── monaco.ts            Monaco 的 worker：JSON、CSS、HTML、TypeScript 用各自的语言服务，其余用通用的
```

共享包在仓库根目录的 `packages/`（pnpm 工作区），按源码引用，不单独构建，只从包根导入：

| 包 | 内容 |
|---|---|
| `shadcn` | 基础组件和主题（shadcn-vue），按需从 shadcn-vue 添加 |
| `components` | 页面骨架（Page、Board、Panel、Notice）、标志（Logo）、指标（Strip、Metric）、表格（useDataTable、DataTable）、图表、徽标（Badges、Enum）、头像、选择（Picker、Segments）、带限定词的查询框（Search）、操作菜单 |
| `composables` | 组合式函数：复制、选项和枚举文案、语言、主题、相对时间 |
| `i18n` | 简体中文和英文的文案，数字和日期格式 |
| `models` | 数据模型校验层：从入库服务、编码服务和路由服务的契约生成的类型和 zod 模型（`models.ingest`、`models.router`、`models.encoder`）；另有页面的查询参数和路由决策的枚举 |
| `queries` | 查询层：从各服务的契约生成的请求函数和 TanStack Query 的查询、变更（`ingest`、`router`、`encoder`）；另有发请求的 `send`（Orval 的 mutator：带上 `headers` 登记的请求头，即令牌和界面语言的 `Accept-Language`，失败时抛出带 `status` 和按 RFC 9457 的 `info` 的 Error，`violations` 按字段路径取出字段级错误，`reason` 取出 `detail`，都是服务端已本地化的文案）、QueryClient 的默认配置和变更 meta 的类型（要失效的查询、成功提示） |

`orval.config.ts` 生成前把契约里 `readOnly` 的属性从请求体去掉（服务端忽略它们），所以绑定来源、设启用规则这类请求体不带 `id`。路径参数按契约整体 URL 编码：技能用 `param(uri)`（去掉 `skill://` 后编码），命名空间用 `encodeURIComponent`。

## 配置

控制台的页面没有配置，构建时也不读环境变量。只有开发服务器读本目录的 `.env`（不入库，照 `.env.example` 建），在 `vite.config.ts` 用 @t3-oss/env-core（0.13.11）加 zod 声明，启动时一次校验，构建时不校验（[决策 50](../../README.md#关键决策)）；变量不用 `VITE_` 前缀，不会进页面的代码。`.env.local` 存在时盖过 `.env`：

| 变量 | 本机开发的值 | 说明 |
|---|---|---|
| `HOST`、`PORT` | `localhost`、`5180` | 开发服务器的监听地址，端口被占用时报错，不换端口；用 `localhost` 是为了打印出的地址和登录服务的对外地址（`BETTER_AUTH_URL`）一致，从 `127.0.0.1:5180` 打开时登录服务按来源不符拒绝请求 |
| `LOGIN_URL` | `http://127.0.0.1:5190` | 登录服务 |
| `INGEST_URL` | `http://127.0.0.1:8200` | 入库服务 |
| `ROUTER_URL` | `http://127.0.0.1:8300` | 路由服务 |
| `ENCODER_URL` | `http://127.0.0.1:8100` | 编码服务 |

登录服务从入库服务的资源元数据 `/.well-known/oauth-protected-resource` 里的 `authorization_servers` 找到，请求的 `resource` 也取自那里；client_id 固定为 `skillroute-console`，回调地址是 `<控制台地址>/login`，退出后也回到这里。接口地址在生成时写进各服务的客户端：入库服务同源，路由服务在 `/router`，编码服务在 `/encoder`。

## 运行

在仓库根目录：

```
pnpm install
pnpm dev                              # 同时启动控制台和各服务，入口 http://localhost:5180/（决策 52）
pnpm --filter @skillroute/web dev     # 只启动控制台的开发服务器
pnpm build                            # 编译全部；控制台构建到 apps/web/dist，并做类型检查
pnpm typecheck                        # 所有包的类型检查
pnpm generate                         # 从各服务的契约重新生成 models、queries，合并出 docs/openapi.json
```

开发服务器把接口转发给 `.env` 里的各服务：入库服务（技能、审核、来源、上传、启用策略和组织与权限模块的 `/me`、`/registry`、`/nodes`、`/members`、`/groups`、`/keys`、`/roles`、`/bindings`、`/requests`、`/audits`、`/checks`、`/impersonations`、`/tenants` 等），路由服务（去掉 `/router`），编码服务（去掉 `/encoder`），登录服务（`/auth`，以及 RFC 8414 和 OIDC 发现按路径插入的地址）；资源元数据 `/.well-known/oauth-protected-resource` 转给入库服务，`/.well-known/oauth-protected-resource/router` 转给路由服务。页面和管理接口路径相同时，浏览器的页面请求（`Accept` 含 `text/html`）返回 `index.html`。登录用本机的[登录服务](../login/README.md#运行)。

## 部署

`pnpm build` 的产物 `apps/web/dist` 交给入库服务托管：入库服务配置的 `console` 指向这个目录，页面和管理接口按 `Accept` 区分，规则见[展示层.md](../../docs/layers/展示层.md#技术与部署)。入库服务的镜像一并构建控制台，产物在镜像的 `/srv/console`，不需要构建参数。路由服务由网关挂在同一个源的 `/router` 下，编码服务只放行 `GET /encoder/health`，转发时都去掉前缀，浏览器调用各服务都不跨域，见总文档的[组件与部署](../../README.md#组件与部署)。
