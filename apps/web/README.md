# 管理控制台

skillroute 的管理控制台：技能作者、命名空间管理员和平台审核员在浏览器里浏览技能、修正生成结果、审核发布、管理来源和权限，并查看健康清单、路由调试和评测。页面、导航和接口见 [展示层.md](../../docs/layers/展示层.md)。

页面数据都来自各服务的接口：读数据用 `packages/typescript/queries` 里生成的查询，写操作用生成的变更，成功后按查询键让相关的列表和详情重新获取。打开任何页面前先经身份提供方登录（授权码 + PKCE），令牌只放在内存里，请求时带上 `Authorization: Bearer`；接口返回 401 时重新登录。能看到哪些页面和操作入口由 `GET /caller`（平台管理员、平台审核员）和 `GET /namespaces`（调用方有 write 或 admin 的命名空间）决定，按[展示层.md](../../docs/layers/展示层.md#导航)的角色表显示，服务端仍会逐个校验。

## 依赖

| 依赖 | 用途 |
|---|---|
| 入库服务 | 管理接口，契约见 [ingest/docs/openapi.json](../../services/ingest/docs/openapi.json)；构建产物由入库服务在根路径托管 |
| 路由服务 | 路由调试、运行统计、评测和文件预览，契约见 [router/docs/openapi.json](../../services/router/docs/openapi.json)，挂在同一个源的 `/router` 下 |
| 编码服务 | 运维页的服务状态，契约见 [encoder/docs/openapi.json](../../services/encoder/docs/openapi.json)，挂在同一个源的 `/encoder` 下 |
| 身份提供方 | OIDC 授权码 + PKCE 登录，用 oidc-client-ts |

主要的库：Vue 3、TanStack Router（按文件生成路由）、TanStack Query、TanStack Table、TanStack Form、Tailwind CSS 4、shadcn-vue（reka-ui）、Unovis（shadcn-vue 图表的底层，技能图谱也用它的 Graph 和 Heatmap）、vue-i18n、zod、VueUse、oidc-client-ts；调用服务的代码用 Orval 从各服务的契约生成。

## 代码结构

```
vite.config.ts               构建配置；开发服务器把接口转发给本机的各个服务
src/
├── main.ts                  创建应用：装上 i18n 和 QueryClient（401 时重新登录；变更按 meta 统一失效查询、弹出成功提示，失败时统一弹出错误提示），给请求带上令牌，挂载
├── router.ts                创建路由，注册路由和 staticData 的类型
├── styles.css               Tailwind 入口和主题
├── routeTree.gen.ts         路由树，由 TanStack Router 插件生成
├── routes/                  页面：x.ts 声明路由（查询参数、区域、页面），x.component.vue 是页面
│   ├── __root.*             根路由、提示框、404 和出错页
│   ├── login.*              登录和身份提供方的回调
│   ├── _shell.*             外壳：没登录时跳转登录；区域栏、页面导航、顶栏、命令面板
│   └── _shell/              各页面；-components/ 放外壳和页面私有的组件，外壳的菜单在 -components/menu.ts
├── components/              控制台自有组件：技能 URI、审核记录、变更动态、表单弹窗、二次确认框、技能图谱的画布和三种图、标志
├── composables/
│   ├── viewer.ts            useViewer：调用方、可管理的命名空间，按路由 staticData 声明的角色判断能看到的页面
│   ├── catalog.ts           useSkills 翻页取全可见的技能；useCatalog 合上运行统计，算出健康清单
│   ├── feed.ts              最近的变更和最近几天的变更
│   ├── empty.ts             列表为空时的说明：加载中、加载失败或没有记录
│   └── search.ts            useSearchParams：读写页面的查询参数
└── utils/
    ├── auth.ts              登录、退出和令牌
    ├── cache.ts             写操作成功后要重新获取的查询
    ├── display.ts           显示规则：URI、路径参数和版本号的写法，通道选项，可修正的字段
    └── atlas.ts             技能图谱：关系、配色、球体渐变、热度色阶和星图布局
```

共享包在仓库根目录的 `packages/`（pnpm 工作区），按源码引用，不单独构建：

| 包 | 内容 |
|---|---|
| `shadcn` | 基础组件和主题（shadcn-vue），按需从 shadcn-vue 添加 |
| `components` | 页面骨架（Page、Board、Panel、Notice）、指标（Strip、Metric）、表格（useDataTable、DataTable）、图表、徽标（Badges、Enum）、头像、选择（Picker、Segments）、操作菜单 |
| `composables` | 组合式函数：角色判断、复制、选项、语言、主题、相对时间 |
| `i18n` | 简体中文和英文的文案，数字和日期格式 |
| `models` | 数据模型校验层：从入库服务、编码服务和路由服务的契约生成的类型和 zod 模型；另有页面的查询参数和路由决策的枚举 |
| `queries` | 查询层：从各服务的契约生成的请求函数和 TanStack Query 的查询、变更；另有发请求的 `request`（Orval 的 mutator：带上 `headers` 登记的请求头，即令牌和界面语言的 `Accept-Language`，失败时抛出带 `status` 和按 RFC 9457 的 `info` 的 Error，`violations` 按字段路径取出字段级错误，`reason` 取出 `detail`，都是服务端已本地化的文案）、QueryClient 的默认配置和变更 meta 的类型（要失效的查询、成功提示） |

路径参数按契约整体 URL 编码：技能用 `param(uri)`（去掉 `skill://` 后编码），命名空间和授权主体用 `encodeURIComponent`。

## 配置

构建时从环境变量读入，本地开发写在 `apps/web/.env.local`（不入库）：

| 变量 | 说明 |
|---|---|
| `VITE_OIDC_ISSUER` | 身份提供方的 issuer，和各服务配置的 `identity.issuer` 相同 |
| `VITE_OIDC_CLIENT` | 控制台在身份提供方登记的 client_id；回调地址是 `<控制台地址>/login`，退出后也回到这里 |

接口地址在生成时写进各服务的客户端：入库服务同源，路由服务在 `/router`，编码服务在 `/encoder`。

## 运行

在仓库根目录：

```
pnpm install
pnpm dev          # 开发服务器：http://localhost:5180/
pnpm build        # 构建到 apps/web/dist，并做类型检查
pnpm typecheck    # 所有包的类型检查
pnpm generate     # 从各服务的契约重新生成 models、queries
```

开发服务器把接口转发给本机的服务：入库服务 `127.0.0.1:8200`，路由服务 `127.0.0.1:8300`（去掉 `/router`），编码服务 `127.0.0.1:8100`（去掉 `/encoder`）；页面和管理接口路径相同时，浏览器的页面请求（`Accept` 含 `text/html`）返回 `index.html`。身份提供方用和各服务相同的测试身份提供方（见[入库服务的运行](../../services/ingest/README.md#运行)），`.env.local` 里的 `VITE_OIDC_CLIENT` 写 `console`，打开控制台直接以平台管理员 `admin` 登录。

## 部署

`pnpm build` 的产物 `apps/web/dist` 交给入库服务托管：入库服务配置的 `console` 指向这个目录，页面和管理接口按 `Accept` 区分，规则见[展示层.md](../../docs/layers/展示层.md#技术与部署)。入库服务的镜像一并构建控制台，产物在镜像的 `/srv/console`，[配置](#配置)里的变量作为构建参数传入。路由服务由网关挂在同一个源的 `/router` 下，编码服务只放行 `GET /encoder/health`，转发时都去掉前缀，浏览器调用各服务都不跨域，见总文档的[组件与部署](../../README.md#组件与部署)。
