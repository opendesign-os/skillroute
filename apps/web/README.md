# 管理控制台

skillroute 的管理控制台：技能作者、命名空间管理员和平台审核员在浏览器里浏览技能、修正生成结果、审核发布、管理来源和权限，并查看健康清单、路由调试和评测。页面、导航和接口见 [展示层.md](../../docs/layers/展示层.md)。

页面现在用 `src/utils/samples.ts` 里的示例数据（68 个技能），还没有接入接口。写操作统一用 TanStack Query 的 `useMutation`，`mutationFn` 取自 `src/utils/store.ts`：入参和返回值与 `packages/queries` 里生成的变更一致，会模拟延迟和服务端的校验错误，刷新页面后数据恢复原样；接入接口时换成 `packages/queries` 里生成的同一接口的变更，读数据换成生成的查询。账号菜单里可以切换示例身份（read、write、命名空间 admin、平台审核员、平台管理员、个人模式），按[展示层.md](../../docs/layers/展示层.md#导航)的角色表查看各角色能看到的页面和操作入口，身份记在浏览器的 localStorage 里。

## 依赖

| 依赖 | 用途 |
|---|---|
| 入库服务 | 管理接口，契约见 [ingest/docs/openapi.json](../ingest/docs/openapi.json)；构建产物由入库服务在根路径托管 |
| 编码服务 | 运维页的服务状态，契约见 [encoder/docs/openapi.json](../encoder/docs/openapi.json) |
| Hub | 路由调试的调试接口，见[接口缺口](../../docs/layers/展示层.md#接口缺口) |
| 身份提供方 | 团队部署用 OIDC 授权码 + PKCE 登录；个人模式不登录 |

主要的库：Vue 3、TanStack Router（按文件生成路由）、TanStack Query、TanStack Table、Tailwind CSS 4、shadcn-vue（reka-ui）、Unovis（shadcn-vue 图表的底层，技能图谱也用它的 Graph 和 Heatmap）、vue-i18n、zod、VueUse；调用服务的代码用 Orval 从两个服务的契约生成。

## 代码结构

```
vite.config.ts               构建配置
src/
├── main.ts                  创建应用：装上 i18n 和 QueryClient（变更失败统一弹出提示），挂载
├── router.ts                创建路由，注册路由和 staticData 的类型
├── styles.css               Tailwind 入口和主题
├── routeTree.gen.ts         路由树，由 TanStack Router 插件生成
├── routes/                  页面：x.ts 声明路由（查询参数、区域、页面），x.component.vue 是页面
│   ├── __root.*             根路由、提示框、404 和出错页
│   ├── _shell.*             外壳：区域栏、页面导航、顶栏、命令面板
│   └── _shell/              各页面；-components/ 放外壳和页面私有的组件，外壳的菜单在 -components/menu.ts
├── components/              控制台自有组件：技能 URI、审核记录、变更动态、表单弹窗、二次确认框、空状态、技能图谱的画布和三种图、标志
├── composables/
│   └── search.ts            useSearchParams：读写页面的查询参数
└── utils/
    ├── display.ts           显示规则：状态配色，URI 和版本号的写法，通道选项，可修正的字段
    ├── atlas.ts             技能图谱：关系、配色、球体渐变、热度色阶和星图布局
    ├── store.ts             写操作：入参和返回值与生成的变更一致，模拟延迟后修改示例数据
    ├── viewer.ts            示例身份：各角色能看到的页面和在命名空间上的角色
    └── samples.ts           示例数据
```

共享包在仓库根目录的 `packages/`（pnpm 工作区），按源码引用，不单独构建：

| 包 | 内容 |
|---|---|
| `shadcn` | 基础组件和主题（shadcn-vue），按需从 shadcn-vue 添加 |
| `components` | 页面框架（Page、Panel）、指标卡、表格、图表、标签、头像、选择（Picker、Segment）、操作菜单 |
| `composables` | 组合式函数：角色判断、复制、选项、语言、相对时间 |
| `i18n` | 简体中文和英文的文案，数字和日期格式 |
| `models` | 数据模型校验层：从入库服务和编码服务的契约生成的类型和 zod 模型；另有页面的查询参数和路由调试的模型 |
| `queries` | 查询层：从两个服务的契约生成的请求函数和 TanStack Query 的查询、变更；另有 QueryClient 的默认配置、接口错误（请求失败时抛出的 Error 带 `status` 和按 RFC 9457 的 `info`，`invalid` 取出字段级错误）和失效工具 |

## 配置

没有运行时配置。接口地址在生成时写进各服务的客户端：入库服务同源，编码服务在 `/encoder`。

## 运行

在仓库根目录：

```
pnpm install
pnpm dev          # 开发服务器：http://localhost:5180/
pnpm build        # 构建到 apps/web/dist，并做类型检查
pnpm typecheck    # 所有包的类型检查
pnpm generate     # 从两个服务的契约重新生成 models、queries
```
