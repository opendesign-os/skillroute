# skillroute

skillroute 通过 MCP 提供 Agent Skills：从大型技能库里为每个任务挑出合适的技能，按 MCP Skills 扩展（SEP-2640）交付给 Agent。

本文是项目的总文档；架构每一层的详细设计在 [docs/layers/](docs/layers/) 下单独成文。

> 文中的 “jestatsio/skillroute” 是被分析的开源项目，和本项目同名但没有关系。

## 目录

- [范围](#范围)
- [总体架构](#总体架构)：组件与部署、代码结构、端到端流程、治理、安全与容错、思想来源
- [设计原则](#设计原则)
- [关键决策](#关键决策)
- [最佳实践](#最佳实践)
- [调研结论](#调研结论)：开源方案对比、SkillRouter 与 jestatsio/skillroute、MCP 规范
- [术语](#术语)
- [来源](#来源)

## 范围

- 做：技能的路由和交付（MCP Skills 扩展和 MCP 工具）；技能的入库、校验、审核、发布和版本管理；管理控制台；组织与权限，可以内嵌独立部署，也可以接入统一登录服务。
- 不做：执行技能里的脚本（见[设计原则](#设计原则)的“只选不跑”）；托管技能的源代码，git 只是创作来源（见关键决策 5）。
- 规模：容量按 1 万个技能、每个技能 10 个版本估算（见[数据层.md](docs/layers/数据层.md#容量估计)）。
- 质量目标：路由 P95 800 ms（见[路由层.md](docs/layers/路由层.md#延迟缓存与降级)）；控制台首屏 2 秒（见[展示层.md](docs/layers/展示层.md#性能与浏览器)）；目录变更几秒内到达各服务（见[组织与权限.md](docs/layers/组织与权限.md#性能与扩展)）。

## 总体架构

<img src="docs/images/总体架构.svg" alt="总体架构">

| 层 | 位置 | 职责 | 详细设计 |
|---|---|---|---|
| 宿主层 | 用户侧 | Claude Code、Codex、Cursor、Web Agent；支持 hook 的宿主可在提交 prompt 时注入路由结果 | [宿主层.md](docs/layers/宿主层.md) |
| 协议层 | 路由服务、Edge | 工具 route / load / read / feedback；标准 Skills 扩展；stdio 与 Streamable HTTP + OAuth | [协议层.md](docs/layers/协议层.md) |
| 边缘层 | 本地，可选 | 只读缓存、上下文信号、代理访问路由服务、离线降级、hook | [边缘层.md](docs/layers/边缘层.md) |
| 路由层 | 路由服务 | L0 显式与规则 → 预过滤 → L1 混合召回 → L2 正文重排 → L3 决策 | [路由层.md](docs/layers/路由层.md) |
| 检索与模型层 | 路由服务、编码服务 | lexicon、grams（路由服务本机）；编码服务（向量相关的一切）；重排模型（路由服务） | [检索与模型层.md](docs/layers/检索与模型层.md) |
| 数据层 | 共享存储 | 内容层、元数据层、派生层、运行记录；技能数据由入库服务写，路由服务只读 | [数据层.md](docs/layers/数据层.md) |
| 入库层 | 入库服务 | 技能源 → 检查与校验 → 写入 → 生成元数据 → 审核与发布 → 生成派生数据 | [入库层.md](docs/layers/入库层.md) |
| 展示层 | 浏览器，入库服务托管 | 管理控制台：浏览、技能图谱、修正、审核、权限、来源与上传、健康清单、路由调试、评测 | [展示层.md](docs/layers/展示层.md) |
| 组织与权限 | 入库服务内嵌，或接入统一登录服务；各服务本地判断 | 节点树、账号与成员、用户组、服务与密钥；授权 = 主体 × 角色 × 范围；can 和 scope；登录和令牌签发；SCIM 和令牌声明 | [组织与权限.md](docs/layers/组织与权限.md) |
| 可观测 | 各服务进程内；Collector 和后端由部署方提供 | 链路、指标、日志按 OpenTelemetry 采集，OTLP 导出；W3C 链路上下文贯穿 Edge、路由服务、编码服务和模型 API | [可观测.md](docs/layers/可观测.md) |

### 组件与部署

| 组件 | 实例 | 状态 |
|---|---|---|
| 网关 | 多实例，无状态；对外唯一的入口 | 无本地状态 |
| 路由服务 | 多实例，无会话 | 本机关键词索引，可从数据层重建，按事件增量更新 |
| 入库服务 | 多实例，管理接口无状态，后台任务由 River 在 Postgres 里协调 | 无本地状态 |
| 编码服务 | 多实例，和 Qdrant 部署在一起 | 向量存在 Qdrant |
| Edge | 每台开发机一个进程；Web Agent 没有本地环境，直连路由服务 | 本机只读缓存和登录凭据 |
| 统一登录服务（可选） | 多实例，无状态；接入后代替入库服务内嵌的组织与权限模块，和其他应用共用账号、组织和授权 | 目录的主库，见[组织与权限.md](docs/layers/组织与权限.md#部署) |

- 数据层是共享存储（Postgres + 对象存储），不属于任何一个组件：技能数据由入库服务写、路由服务只读；运行记录由路由服务写。向量不在数据层，由编码服务存在自己的 Qdrant 里。
- 路由服务和入库服务不互相调用，只通过数据层交换技能数据：入库服务写数据并记事件，路由服务读数据并拉取事件更新索引；目录和令牌的签名公钥也在数据层，路由服务校验令牌不调用入库服务。向量相关的事两者都交给编码服务，路由服务和入库服务都不接触召回模型和向量。管理控制台的路由调试、运行统计和评测例外，直接调用路由服务的接口。
- 各服务之间只靠接口和数据层协作，实现语言不限。Edge 是单独的程序，和路由服务共用一份 MCP 适配（工具、Skills 扩展、资源）和关键词索引，对宿主提供的 MCP 和路由服务的 `/mcp` 一致。

网关按路径转发（决策 39），配置在 [docker/Caddyfile](docker/Caddyfile)：

| 路径 | 转给 |
|---|---|
| `/router/*` | 路由服务，去掉 `/router`；路由服务的 `url` 写带 `/router` 的对外地址，资源元数据和 401 的 `resource_metadata` 都按它生成 |
| `/.well-known/oauth-protected-resource/router`、`/.well-known/oauth-protected-resource/router/*` | 路由服务的 `/.well-known/oauth-protected-resource`、`/.well-known/oauth-protected-resource/*`，即 RFC 9728 规定位置上的资源元数据 |
| `GET /encoder/health` | 编码服务，去掉 `/encoder`；编码服务的其他接口不经网关，请求落到入库服务，返回 404 |
| 其余 | 入库服务：控制台页面和管理接口，按 `Accept` 区分 |

- 网关也记链路：按 `OTEL_*` 环境变量导出，把 `traceparent` 传给后面的服务。它用 OpenTelemetry 的 autoexport（v0.71.0，Caddy 2.11.9 自带，2026-12-15 查阅），它不看是否设了导出地址，没设时也按 SDK 的默认发往本机 4318，所以 compose 里网关的 `OTEL_TRACES_EXPORTER` 默认是 `none`，要网关的链路时设 `OTEL_TRACES_EXPORTER=otlp`（各服务也接受这个值）。
- 单机部署用 [docker/compose.yaml](docker/compose.yaml)：网关、入库服务、路由服务、编码服务、Postgres 和 Qdrant，只有网关映射端口（8400）。镜像由各服务目录下的 Dockerfile 在仓库根目录构建，入库服务的镜像带控制台的构建产物。内容层是一个卷，按 `file://` 挂给入库服务读写、路由服务只读。配置文件含密钥，不入库，放在 `docker/` 下按密钥挂载：`ingest.yaml`、`router.yaml`、`encoder.yaml` 按各服务 README 配置一节的示例写，`postgres.password` 是数据库密码。遥测只透传 `OTEL_*` 环境变量，Collector 由部署方提供。
- 本地开发加 `--profile local`，启动测试身份提供方 mock-oauth2-server（7.0.2），issuer 是 `http://oauth.localhost:8401/default`，`ingest.yaml`、`router.yaml` 的 `identity` 照[入库服务的运行](services/ingest/README.md#运行)写这个地址：浏览器和 curl 把 `*.localhost` 解析到本机（RFC 6761），容器里靠网络别名解析，两边拿到的令牌 `iss` 相同。Edge 用 MCP Go SDK 发现授权服务器，它不把 `*.localhost` 当作回环地址，所以 Edge 不能对这套环境登录，要在本机直接运行服务和 mock（issuer 是 `http://localhost:8080/default`，见[入库服务的运行](services/ingest/README.md#运行)）。浏览器要直接访问它，所以它是网关之外唯一映射端口的服务，只绑 127.0.0.1。控制台的登录参数在构建镜像时传入：

```bash
export VITE_OIDC_ISSUER=http://oauth.localhost:8401/default VITE_OIDC_CLIENT=console
docker compose -f docker/compose.yaml --profile local up --build
```

### 代码结构

所有应用和库放在一个仓库里。

```
skillroute/
├── README.md             项目的总文档（本文）
├── AGENTS.md             规范：目录规范和编码规范
├── docs/                 各层的详细设计和插图
├── apps/
│   └── web/              管理控制台（Vue），构建产物由入库服务托管
├── services/
│   ├── router/           路由服务（Go）
│   ├── ingest/           入库服务（Go）
│   └── encoder/          编码服务（Python）
├── clients/
│   └── edge/             Edge（Go），分发到开发机
├── packages/
│   ├── typescript/       控制台用的共享包：models、queries、i18n、composables、shadcn、components
│   └── go/               Go 的共享模块：protocol（路由服务和 Edge 共用的接口数据结构）、adapter（MCP 适配）、
│                         lexicon（关键词索引）、access、problem（RFC 9457 错误，不依赖 huma）、rest（huma 的接入）、
│                         locale（可翻译的错误和语言协商）、skill、content、encoder（从契约生成的编码服务客户端）、
│                         postgres、config（两个服务共用的配置项）、disk（原子写文件）、
│                         telemetry（OpenTelemetry 的初始化和模型调用的 span）
├── docker/               单机部署的 compose 和网关配置
└── 各语言的工作区文件    pyproject.toml（uv）、go.work、pnpm-workspace.yaml
```

- 目录怎么分、应用内部的结构和依赖方向，以及共享包的分工，见 [AGENTS.md](AGENTS.md#目录规范)。
- 数据层的表结构由写入方维护：技能数据在入库服务，运行记录在路由服务。
- 路由服务在 [services/router/](services/router/README.md)，入库服务在 [services/ingest/](services/ingest/README.md)，编码服务在 [services/encoder/](services/encoder/README.md)，Edge 在 [clients/edge/](clients/edge/README.md)，管理控制台在 [apps/web/](apps/web/README.md)。

### 端到端流程

一个技能从写好到被模型用上，经过三个阶段：

| 阶段 | 何时 | 在哪 | 做什么 |
|---|---|---|---|
| [入库](docs/layers/入库层.md) | 按间隔定期拉取绑定的 git 来源，webhook 让拉取提前；审核通过后发布 | 入库服务 | 按来源绑定拉取 commit → 校验 → 文件按 sha256 写入内容层 → 合并作者声明、规则推断和模型生成的领域、标签、依赖和扩展问法 → 扫描（含夹带的密钥）后审核发布（public 每个版本经平台审核）→ 摘录写入派生层，向量交给编码服务；路由服务各实例在本机建关键词索引 |
| [路由](docs/layers/路由层.md) | 用户提交 prompt 时由 hook 推送，或模型开始非简单任务时调 `route` | 路由服务的路由层；路由服务不可用时，Edge 对已缓存技能做关键词路由 | 预过滤 → 三路召回取前 50 → 重排前 20 → 推荐 / 反问 / 不推荐，返回技能 URI |
| [加载](docs/layers/协议层.md#工具) | 拿到技能 URI 后，模型调 `load`、`read` | 路由服务提供；有 Edge 时由 Edge 转发，校验 sha256 后写进只读缓存 | `load` 返回带来源标注的 SKILL.md、版本号和文件清单；附属文件（包括脚本）用 `read` 按需取，经 Edge 时同时给出本机缓存里的路径 |

- 模型读到的是内容层里按 sha256 存放的副本，不是 git 里的文件。
- 检索不只靠向量：关键词擅长工具名和专有名词，向量擅长换说法和跨语言，三路互补，再由重排模型读正文定序。
- 模型上下文里常驻的只有几个工具定义，技能正文在 `load` 之后才进入上下文。
- 用完后的反馈（`feedback` 工具，或带 trace 的 `load`）写入运行记录，用于校准和评测。

### 治理

管理控制台给技能作者、命名空间管理员和平台审核员使用，由入库服务同源托管，调用入库服务的管理接口；路由调试、运行统计和评测调用路由服务的接口，数据来自运行记录。控制台只展示操作者可见的技能，每个操作都要求相应角色。页面、导航和接口见 [展示层.md](docs/layers/展示层.md)。

| 功能 | 内容 | 数据来源 |
|---|---|---|
| 浏览 | 按命名空间、领域、标签浏览和搜索技能，查看版本、文件和摘录 | 元数据层、派生层 |
| 修正 | 修正生成的领域、标签、依赖和扩展问法 | `overrides` |
| 健康清单 | 从未被推荐的、描述过短的、互相抢推荐的、近似重复的技能 | 运行记录、元数据层（`reviews`） |
| 路由调试 | 输入请求，查看每个候选的三路排名、重排分、概率和最终决策 | 路由层 |
| 审核 | 审批待发布的版本；public 版本由平台审核员审批 | `reviews` |
| 权限 | 管理可见性、授权和审核策略 | 授权（[组织与权限.md](docs/layers/组织与权限.md)） |
| 评测 | 分阶段指标、可靠性曲线、逐条结果和相对基线的回归、门禁结论 | 评测集（调参集和验收集）、运行记录 |
- 服务自身的链路、指标和日志见 [可观测.md](docs/layers/可观测.md)。

### 安全与容错

| 威胁 | 措施 | 详细设计 |
|---|---|---|
| 技能内容不可信：提示注入、恶意脚本、夹带的密钥 | 审核和扫描（含密钥扫描）通过才发布；来源标注；脚本只由宿主执行，批准和隔离按 SEP-2640 由宿主负责 | [入库层.md](docs/layers/入库层.md#审核与发布)、[协议层.md](docs/layers/协议层.md#脚本) |
| 内容被篡改 | 逐文件 sha256，版本不可变；Edge 的缓存文件只读、原子写入，读取和交出路径前都重新校验，缓存的清单按版本号核对 | [数据层.md](docs/layers/数据层.md#内容层)、[边缘层.md](docs/layers/边缘层.md#只读缓存) |
| 越权读取 | 节点树加授权在服务端判断；看不到和不存在返回同一个错误；只能读技能根目录下的文件 | [组织与权限.md](docs/layers/组织与权限.md#判断)、[协议层.md](docs/layers/协议层.md#工具) |
| 恶意压缩包和路径 | 在内存里解压，限制文件数和大小，拒绝链接、越界路径、Windows 保留的设备名和字符，以及 git 当作 `.git` 的写法 | [入库层.md](docs/layers/入库层.md#检查与校验) |
| 借入库服务读别人的仓库 | 只能绑定平台允许的仓库，地址不带凭据；webhook 校验签名，只作触发 | [入库层.md](docs/layers/入库层.md#技能来源) |
| 令牌和密钥泄露 | 访问令牌 10 分钟有效，各服务本地验签；refresh token 每次使用都轮换，用过的旧 token 再出现时作废整个家族，所以 Edge 的多个进程共用一份凭据、续期前加文件锁；密钥只存哈希，可以吊销 | [组织与权限.md](docs/layers/组织与权限.md#服务与密钥)、[边缘层.md](docs/layers/边缘层.md#登录) |

| 故障 | 表现 | 详细设计 |
|---|---|---|
| 编码服务超时或不可用 | 只用关键词和子串两路召回 | [路由层.md](docs/layers/路由层.md#延迟缓存与降级) |
| 重排超时或不可用 | 按召回排名决策 | 同上 |
| 路由服务不可用 | Edge 对已缓存的技能做本地关键词路由 | [边缘层.md](docs/layers/边缘层.md#离线降级) |
| 授权服务器不可用 | 访问令牌到期前（最多 10 分钟）照常处理，API key 一直可用 | [组织与权限.md](docs/layers/组织与权限.md#性能与扩展) |
| 入库服务中途崩溃 | 后台任务和数据在同一个事务里提交，重启后接着执行 | [入库层.md](docs/layers/入库层.md#崩溃一致性) |
| webhook 投递失败 | 定期拉取兜底，最多晚一个同步间隔 | [入库层.md](docs/layers/入库层.md#技能来源) |
| 派生数据或向量丢失 | 按元数据和内容层重建 | [入库层.md](docs/layers/入库层.md#生成派生数据) |
| hook 超时或出错 | 不输出结果，不阻塞提交 | [边缘层.md](docs/layers/边缘层.md#hook) |

### 思想来源

| 来源 | 借鉴内容 |
|---|---|
| SkillRouter（arXiv 2603.22455） | 正文参与召回与重排、两段式检索、文本格式与重排模型、评测指标与数据格式 |
| jestatsio/skillroute | 规范校验和摘录规则、路由记录与统计、调参、宿主接入清单 |
| MCP Skills 扩展（SEP-2640） | `skill://` URI、skills/list 与 skills/get、逐文件 digest、来源标注、缓存规则 |
| 其他论文与项目 | 扩展问法（Toollery）、多技能去冗余（DSR）、关系只用于排序（arXiv 2608.06196）、显式“不推荐”与反例评测（lparuchuru-titan、coderdoctor97）、Hook 推送与采纳率学习（hussi9） |

## 设计原则

- 选得准：技能正文参与向量召回和重排；没有合适的技能时明确返回“不推荐”；需要多个技能时选互补的一组。
- 不占上下文：宿主上下文里只放几个 MCP 工具定义，不列出全部技能。
- 符合标准且主流宿主都能用：同时提供 MCP Skills 扩展和 MCP 工具两套接口。
- 只选不跑：skillroute 负责选技能、交付内容，脚本由宿主执行，批准和隔离用宿主自己的机制。
- 内容不可变：技能文件按 sha256 寻址，版本不可修改，发布和回滚只移动指针。

## 关键决策

| # | 决策 | 原因 | 详细设计 |
|---|---|---|---|
| 1 | 协议面两套：标准 Skills 扩展 + 工具（route / load / read / feedback）；只支持 MCP 2026-07-28 | Skills 扩展只规定发现和读取，路由和反馈只能做成工具；只用无状态协议，不保留旧版握手的分支；工具是 MCP 的基础能力，每个宿主都能调用，`load`、`read` 和 Skills 扩展读到的是同一份内容 | [协议层.md](docs/layers/协议层.md) |
| 2 | 路由服务先提供一整套 HTTP 接口，MCP 是接口之上的适配层：路由服务进程内直接调用应用服务，Edge 经 HTTP 接口访问路由服务；进程常驻 | 一份契约给 Edge、控制台、评测回放和其他系统共用；MCP 只管协议本身（工具定义、MRTR、来源标注、缓存属性），给模型的工具保持精简；GitHub、Hugging Face 的 MCP 服务器都是包在自家 API 外面的一层；jestatsio/skillroute 每次调用都起新进程，延迟随规模上升 | [协议层.md](docs/layers/协议层.md) |
| 3 | 技能身份用 `skill://` URI，版本号单独记录 | URI 稳定，可直接交给支持标准扩展的宿主；ID 含内容哈希会导致每次修改身份都变 | [数据层.md](docs/layers/数据层.md#标识与版本) |
| 4 | 内容按 sha256 寻址，版本不可变，发布 = 移动通道指针；撤回是终态；依法删除按 digest，先撤回引用它的版本再删对象，这个 digest 不再接受入库 | 自动去重、瞬时回滚、批准能绑定具体内容；版本号就是内容哈希，撤回能恢复就等于能悄悄复活被判为不安全的内容，npm 撤下的版本号同样永不复用，Maven Central 发布后不改不删；OCI 仓库删除时也是先解除引用，再由垃圾回收删对象（2026-12-12 查阅） | [数据层.md](docs/layers/数据层.md#生命周期与运维) |
| 5 | git 只做创作来源：入库服务按绑定定期拉取（默认每 3 分钟，没变化时只比较远端 commit），webhook 只让拉取提前 | git 对象哈希带头部，不等于 SEP-2640 要求的原始字节 sha256；webhook 会投递失败，payload 也不可信，Flux 和 Argo CD 同样以定期拉取为主，webhook 只是加快（2026-12-12 查阅），Argo CD 默认约每 3 分钟轮询（v3.6.6，2026-12-15 查阅） | [入库层.md](docs/layers/入库层.md#技能来源) |
| 6 | 不跨所有者去重 | 防止通过“文件已存在”推断其他用户或组织的内容 | [数据层.md](docs/layers/数据层.md#内容层) |
| 7 | 不支持嵌套技能 | 嵌套会让同一个文件属于两个技能的不同版本 | [入库层.md](docs/layers/入库层.md#检查与校验) |
| 8 | 本地目录先做快照再上传 | 避免列清单和读文件之间文件被改动，digest 对不上 | [入库层.md](docs/layers/入库层.md#技能来源) |
| 9 | 三路召回（中文分词后 BM25 + trigram + 向量），用 RRF 合并 | 实测 FTS5 默认分词器对中文失效，trigram 搜不到 2 字词；各路分数尺度不同 | [检索与模型层.md](docs/layers/检索与模型层.md#分词) |
| 10 | 正文用于向量召回和重排，不进关键词索引 | 大库里正文是区分相似技能的关键信号；关键词匹配全文会让无关请求误触发 | [检索与模型层.md](docs/layers/检索与模型层.md#lexicon) |
| 11 | 按期望代价做三态决策 | 阈值有业务含义；非交互宿主自动退化为两态 | [路由层.md](docs/layers/路由层.md#代价决策) |
| 12 | 多技能用残差相似度区分互补和替代 | 避免相似技能占满名额；二选一时反问 | [路由层.md](docs/layers/路由层.md#多技能与排序) |
| 13 | 技能关系只用于排序 | 知识图谱在同等预算下召回更低；沿显式依赖补全前置技能，作者报告有提升，独立复评没有复现（见[调研结论](#调研结论)） | [路由层.md](docs/layers/路由层.md#多技能与排序) |
| 14 | 反问问题由协议层用模板生成 | 不增加延迟、文字可控；MCP 2026-07-28 已弃用 Sampling | [协议层.md](docs/layers/协议层.md#反问) |
| 15 | skillroute 不执行技能里的脚本：脚本作为技能文件交付，由宿主用自己的工具执行，批准和隔离用宿主自己的机制；经 Edge 交付时，宿主执行的是 Edge 缓存里的文件，缓存文件只读、原子写入，交出路径前再校验 | SEP-2640 只规定发现和读取，和执行有关的要求（逐技能批准、批准绑定内容、`allowed-tools` 默认忽略）都写给宿主，落盘的缓存要么只有宿主能写，要么每次访问都校验；调研过的开源路由项目都只选技能、交付内容；Claude Code、Codex 已有权限确认和沙箱，再做一套是重复 | [协议层.md](docs/layers/协议层.md#脚本)、[边缘层.md](docs/layers/边缘层.md#只读缓存) |
| 16 | 脚本的环境要求（系统、命令）声明在独立的 scripts.yaml，用于路由的预过滤 | Agent Skills 的 `metadata` 只允许字符串键值对 | [入库层.md](docs/layers/入库层.md#scriptsyaml) |
| 17 | 文档：总文档一份 + 每层一份；图片只存 SVG | 便于整体阅读；SVG 体积小、可改文字、能看 diff | [AGENTS.md](AGENTS.md#文档) |
| 18 | 组织与权限用一套通用模型：资源层级是一棵节点树，平台、组织、个人空间、部门、项目、命名空间都是节点，各产品只是叫法不同；授权只有一种，主体 × 角色（功能权限）× 范围（数据权限），可见性和使用授权也是授权；业务只调用 can 和 scope；成员和用户组来自目录，可以由 SCIM 同步或按令牌声明映射 | 和 tandem、avrix 共用一套模型和判断代码；一棵树同时表达组织结构和资源归属，部门的管理员自然就能管本部门的技能；功能权限和数据权限分开配置容易组合失控、前后不一致；可见性做成授给节点的授权后只剩一条判断路径；参照 GCP IAM、Kubernetes RBAC、GitHub、Entra ID B2B 和 tandem 的组织与权限 | [组织与权限.md](docs/layers/组织与权限.md) |
| 19 | 每个版本送审时都扫描提示注入、脚本和夹带的密钥，查到密钥不自动通过；public 技能的每个版本还要经平台审核 | 夹带的密钥会随可见性扩大而泄露，VS Code Marketplace 发布前同样扫描密钥；直接用 gitleaks 的 Go 库和默认规则（v8.30.1，2026-12-15 查阅）；public 技能进入所有用户的检索范围，逐版本审核，防止先用无害版本过审、再换成恶意版本 | [入库层.md](docs/layers/入库层.md#审核与发布) |
| 20 | 领域、标签、依赖和扩展问法由作者声明、规则推断、模型生成三者合并，人可修正 | 作者声明最可信但常常缺；规则推断确定、不花钱、不依赖模型；模型补上语义空缺，保证每个技能都有。按可信程度合并，作者的意图不被覆盖；修正按技能记录，换版本不丢 | [入库层.md](docs/layers/入库层.md#生成元数据) |
| 21 | 入库独立成服务，是技能数据唯一的写入方；路由服务只读技能数据，关键词索引在路由服务各实例本机建 | 入库和检索的负载、节奏不同，可以分别扩缩容；单一写入方让一致性简单；分词留在路由服务，技能和查询用同一份代码 | [入库层.md](docs/layers/入库层.md#边界) |
| 22 | 向量相关的一切统一在编码服务：编码、存储、检索、相似度、近似重复、换模型 | 模型、规则和向量只有一处，不散落在各服务；入库服务和路由服务不接触向量，不限语言 | [检索与模型层.md](docs/layers/检索与模型层.md#编码服务) |
| 23 | 向量用 Qdrant 存储和检索 | 过滤在 HNSW 检索内部生效、按技能分组取最高分，多实例共用一个服务不需要同步 | [检索与模型层.md](docs/layers/检索与模型层.md#存储与检索) |
| 24 | 单仓库多语言：能运行的单元按在哪运行分目录，有界面的应用放 `apps/`，服务端的服务放 `services/`，装在用户机器上的程序放 `clients/`，每个目录自带构建文件、README 和接口契约，内部用同一套目录结构；共享的库按语言放 `packages/<语言>/` | 应用各自选语言，又要和文档一起演进；契约跟着应用走，改接口、改实现、改契约在同一处完成；目录结构统一，换一个应用也知道代码在哪；库被同语言的代码直接引用，按语言分才不会撞名，也和各语言的工作区对得上 | [代码结构](#代码结构)、[AGENTS.md](AGENTS.md) |
| 25 | 召回模型用云端 embedding API，按 OpenAI 的接口格式调用 | 多语言模型对中文更好（SkillRouter-Embedding 只用英文微调）；不用运维 GPU；换服务商只改编码服务的配置。代价是技能正文和用户请求会发给服务商 | [检索与模型层.md](docs/layers/检索与模型层.md#模型选型) |
| 26 | 编码服务无状态，请求全程异步 | 检索量随用户数增长，耗时主要在等召回模型和 Qdrant；无状态才能按负载增减实例，异步让一个进程同时处理大量请求 | [检索与模型层.md](docs/layers/检索与模型层.md#多实例与并发) |
| 27 | 入库服务用 Go 实现，只用 Postgres | 单个静态二进制，部署简单；只有一种数据库，不用维护方言差异，后台任务队列也放在同一个库里 | [入库层.md](docs/layers/入库层.md#实现) |
| 28 | 入库的后台任务（生成元数据、派生数据、同步来源）用 River 和业务数据在同一个事务里提交；派生数据和向量按当前元数据对账；events 的 id 顺序等于提交顺序 | 任务不会丢，也不会在数据回滚后多出来；对账幂等，失败重试即可，`POST /rebuild` 能整体重建；路由服务按 id 增量拉取 events 不会漏掉晚提交的事件 | [入库层.md](docs/layers/入库层.md#生成派生数据) |
| 29 | 各服务的 HTTP 接口遵守同一套约定：命名、分页、错误格式和契约写法，细则只写在 AGENTS.md；代码、日志和契约只用英文，错误信息以英文原文为键，按请求的 `Accept-Language` 本地化成 en-US 或 zh-CN，译文放在写响应那一层的语言包里 | 调用方只学一套规则；入库服务解析编码服务的错误和解析自己的一样；两个服务的契约可以互相校验；控制台直接显示服务端按界面语言返回的错误，不用按状态码或文案自己翻译；Go 服务用官方的 `golang.org/x/text` 协商语言和按语言格式化，huma 的校验文案保持默认，靠它的 `ErrorFormatter` 钩子拿到格式串和参数再翻译；错误模型放在不依赖 huma 的 `problem` 包，Edge 这类客户端解析错误时不带服务端框架 | [AGENTS.md](AGENTS.md#接口) |
| 30 | 技能来源由适配器接入：每种来源把内容转成统一的技能快照（Agent Skills 目录布局的文件 + 来源类型、位置、修订号），入库流程只处理快照 | 检查、写入、审核只写一处，新增来源只加一个适配器；来源信息结构统一，追溯和展示不区分来源 | [入库层.md](docs/layers/入库层.md#技能来源) |
| 31 | 管理控制台是独立的前端应用（Vue 3、TanStack Router、shadcn-vue），放在 `apps/web`，共享包放 `packages/`；构建产物由入库服务同源托管在根路径，页面和管理接口路径相同时按 `Accept` 区分 | 前端的构建链和发布节奏和 Go 服务不同，分开维护；同源托管不跨域；按 `Accept` 区分，管理接口的路径不用改 | [展示层.md](docs/layers/展示层.md) |
| 32 | 前端调用服务的代码从契约生成：`models`、`queries` 两个包用 Orval（8.51）从各服务的 `docs/openapi.json` 生成：`models` 是 zod 模型和由它推出的类型，和服务的 `models` 是同一份数据模型；`queries` 是请求函数和 TanStack Vue Query 的代码 | 契约只有一份，接口改了重新生成，前后端的字段和类型不会对不上；数据模型和调用接口的代码分开，依赖只有 queries 到 models 一个方向；Orval 不依赖 TypeScript 编译器，能和 TypeScript 7 一起用 | [AGENTS.md](AGENTS.md#typescript-包) |
| 33 | 路由服务和 Edge 也用 Go 实现，和入库服务共用 `packages/go`：接口约定、身份与权限、技能 URI 与内容层、数据库、编码服务客户端；中文分词用 gse；MCP 用官方 Go SDK | 向量和模型都在编码服务和重排 API 后面，路由服务只剩编排、SQLite 索引和分词，不需要 Python 的模型生态；sqlc 直接引用入库服务的迁移，表结构只写一份；同一套访问规则和接口约定只实现一次；官方 SDK 实现了 2026-07-28 的无状态协议、MRTR 和自定义方法，Skills 扩展的方法直接挂上去；Edge 是单独的程序，和路由服务共用 `packages/go` 的 `protocol`（接口数据结构）、`adapter`（MCP 适配）和 `lexicon`（关键词索引），宿主看到的 MCP 和 `/mcp` 一致；服务端不带钥匙串、浏览器登录和宿主登记这些开发机功能，Edge 也不带数据库驱动和任务队列，打成单个二进制分发到开发机 | [services/router/](services/router/README.md)、[clients/edge/](clients/edge/README.md) |
| 34 | 扩展问法和标签中英文都生成：问法中英各 5 条，标签每个概念写中英两种说法；它们除了用于向量召回和浏览，也进关键词索引，权重低于作者写的字段；英文关键词去停用词、取词干 | 关键词匹配不能跨语言，要在技能一侧补上另一种语言的词，同跨语言检索里 BM25 把文档翻译成查询语言的基线（NeuCLIR）；生成问法并进文档建索引是 doc2query 的做法，工具检索里 Re-Invoke 用合成问法让 nDCG@5 相对提高 20%；生成内容可能答非所问（Doc2Query--），所以降权并折叠重复词；英文的处理同 Lucene 和 Elasticsearch 的 english 分析器 | [检索与模型层.md](docs/layers/检索与模型层.md#lexicon) |
| 35 | 组织与权限做成共享模块，同时是授权服务器（OAuth 2.1 和 OIDC）：应用内嵌它就能独立部署，自己签发令牌、自己存目录；也可以接入单独部署的同一个模块，即统一登录服务，只校验它签发的令牌、同步目录副本；两种形态的判断代码相同，切换只改部署配置。上游的身份提供方只接到授权服务器：登录页按邮箱域名转到租户的身份源，否则用平台默认的身份提供方。授权服务器嵌入成熟的 Go 库实现，候选 zitadel/oidc | skillroute 要能单独交付，也要能和 tandem、avrix 共用一套账号、组织和授权，登录一次就进全部应用；每个租户可以接自己的身份提供方，应用直接对接就得信任多个签发方、在每家身份提供方登记客户端，一份资源元数据也说不清宿主该去哪个租户登录，集中到授权服务器后应用只认一个签发方；内嵌库而不另部署 Ory Hydra 这类服务，独立部署时不多一个组件；协议按 MCP 2026-07-28 的授权规范 | [组织与权限.md](docs/layers/组织与权限.md#登录) |
| 36 | 组织与权限的令牌校验和判断都在应用进程里：令牌用本地库里的签名公钥验签，can 和 scope 用进程内缓存，scope 变成带 ltree 索引的 SQL 条件；目录变更走事务性 outbox，按提交顺序编号，每个应用一个同步任务按游标长轮询拉取、幂等写进本地库，再用 LISTEN/NOTIFY 让各实例刷新缓存；统一登录服务的实例无状态，Postgres 主库只写，只读副本承担列表、事件流和快照；审计按月分区；全部只用 Postgres | 每个请求都要鉴权，请求路径上不能有远程调用，统一登录服务暂时不可用时，已登录的请求在访问令牌到期前（最多 10 分钟）照常处理，API key 一直可用；目录变更远少于读取，复制到应用本地换来读的速度和隔离，几秒的延迟可以接受，访问令牌 10 分钟到期兜底；拉取比推送简单，应用越多只是只读副本上的读越多，主库压力不变；按提交顺序编号让读者不会越过晚提交的事件；按月分区让到期的审计整块删除；不引入 Redis、消息队列，独立部署时也只有 Postgres（同决策 27） | [组织与权限.md](docs/layers/组织与权限.md#性能与扩展) |
| 37 | 服务自身的链路、指标和日志按 OpenTelemetry 采集，OTLP 导出到部署方的 Collector 或兼容 OTLP 的后端；链路上下文按 W3C Trace Context 贯穿各服务，MCP 请求放在 `_meta`；只用标准的 `OTEL_*` 环境变量，skillroute 自己的进程（入库服务、路由服务、编码服务、Edge）按信号判断，配了通用的或这种信号专用的导出地址才导出这种信号，开发机上的 Edge 默认不导出 | 路由记录说明选了什么，链路和指标说明慢在哪、错在哪；OpenTelemetry 是开放标准，Go 和 Python 都有官方 SDK；MCP 2026-07-28 给链路上下文预留了 `_meta` 的键（SEP-414）；独立部署不多组件（同决策 36）；按信号判断让只收链路的后端也能直接接，如 Langfuse 只收 OTLP HTTP 的链路（2026-12-15 查阅）；开发机遥测默认关闭，同 Claude Code、Codex（2026-12-12 查阅） | [可观测.md](docs/layers/可观测.md) |
| 38 | 评测集拆成调参集和验收集，校准和调参只用调参集，门禁只看验收集；向量召回另按真实调用方的过滤范围测，以精确检索为对照 | 在同一份数据上拟合和验收，指标会偏乐观，semantic-router 的校准文档同样只用留出的查询，一半拟合、一半检验（v1.4.0）；用户实际经过的是带过滤的检索，Qdrant 建议用精确检索测 ANN 的召回（v1.20.3，2026-12-12 查阅） | [路由层.md](docs/layers/路由层.md#评测与门禁) |
| 39 | 部署时由网关做对外唯一的入口，用 Caddy（2.11.9，2026-12-15 查阅）：控制台和管理接口转给入库服务；路由服务挂在 `/router` 下，转发时去掉前缀，RFC 9728 位置上的资源元数据也转给它；编码服务只放行控制台读的 `GET /encoder/health`；网关自己记链路，把 `traceparent` 传下去 | 控制台同源调用三个服务，不用 CORS（同决策 31）；资源标识带 `/router` 后，RFC 9728 要求元数据在把 well-known 插到主机名之后的地址上，即 `/.well-known/oauth-protected-resource/router…`；编码服务没有鉴权，写入和检索只给入库服务、路由服务在内网调用；Caddy 是单个静态二进制，配置短，内置 OpenTelemetry，按标准 `OTEL_*` 环境变量导出，按 W3C Trace Context 传递上下文 | [组件与部署](#组件与部署)、[展示层.md](docs/layers/展示层.md#技术与部署) |
| 40 | Go 写的服务间客户端也从契约生成：编码服务客户端和 Edge 调路由服务的客户端用 oapi-codegen（v2.9.0）从对方的 `docs/openapi.json` 生成，只生成用到的操作；手写的部分只剩超时、链路和错误解析 | 契约只手写一份（同决策 32）；手抄的类型已经和契约对不上，如编码服务的 `Draft` 少了 `limit`、`model`；生成的客户端把路径里的技能 URI 编码一次（`/` 变成 `%2F`），符合接口约定 | [AGENTS.md](AGENTS.md#生成的代码) |
| 41 | Go 服务的响应用 `encoding/json/v2` 编码（Go 1.27.5 已正式提供），请求的解码和校验仍由 huma 完成 | v2 把 nil 切片编码成 `[]`，契约里“数组不为 null”由编码器保证，不用在每个响应里手工初始化空切片；请求一侧不变，校验文案和语言包不受影响；输出按键排序（`Deterministic`），生成的契约和响应可以比较 | [AGENTS.md](AGENTS.md#接口) |
| 42 | 访问令牌必须写明受众：`aud` 包含配置的 audience，或等于服务自己的受保护资源地址；不配 audience 服务不启动；挑战头按 RFC 6750，令牌无效时带 `error="invalid_token"` | 不校验受众时，同一身份提供方发给其他客户端的令牌也能通过；MCP 2026-07-28 要求资源服务器只接受发给自己的令牌；Edge 按 RFC 8707 请求令牌，身份提供方把路由服务的地址写进 `aud`，控制台的令牌带平台的 audience，两种都要接受；地址比较用 go-sdk 的 `oauthex.MatchesResource`（v1.9.0），只容忍末尾的 `/` | [组织与权限.md](docs/layers/组织与权限.md#登录) |

## 最佳实践

从开源项目对比、论文和 MCP 规范中总结出的做法。括号里是依据，见[调研结论](#调研结论)。

### 按规模选方案

| 技能规模 / 场景 | 建议 |
|---|---|
| 少于 30 个 | 用宿主原生的渐进式披露即可，把精力放在描述质量上 |
| 30–200 个，单一宿主 | 分组路由（chrishan17：21 个描述合并成 1 个），或只显示名字 + 向量检索（skill-search：每轮 7,267 → 887 tokens） |
| 200 到几千个，多宿主或团队 | 混合检索 + “不推荐”判断 + 评测门禁 |
| 上万个、技能高度相似 | 召回 + 读正文重排（SkillRouter），加离线问法扩展（Toollery）和多技能去冗余（DSR） |
| 需要强制先加载技能 | Hook 预路由，并对高风险任务分级强制（hussi9） |

本项目的路由层按后两档设计：混合检索、“不推荐”判断和评测门禁之外，还有正文重排、扩展问法和多技能去冗余。

### 编写技能

- description 写清“做什么 / 什么时候用 / 什么时候不用”。多数第三方技能缺少触发条件，装了也不会被调用（chrishan17）。
- 用户会说的任务短语写进 description 或“何时使用”触发段；description 不要堆砌关键词，否则会被当成路由投毒处理。
- 关键的适用场景、步骤和必须遵守的规则放在正文开头：重排默认只读正文前 2000 字（SkillRouter），埋在正文后半段的规则容易被跳过（skillspec）。
- 名字 = 目录名 = URI 最后一段；不要嵌套技能。
- 控制体积：不超过 512 个文件、16 MiB；模型、数据集等大文件不放进技能，由技能在用到时下载（见[数据层.md](docs/layers/数据层.md#内容层)）。
- 脚本对系统或命令有要求时写进 scripts.yaml（见[入库层.md](docs/layers/入库层.md#scriptsyaml)），路由据此排除环境不符的技能。脚本用解释器调用，不依赖可执行位和软链接（SEP-2640 无法表达）。
- 想固定领域、标签和依赖时写在 frontmatter 的 `metadata` 里：`domain`、`tags`、`requires`，列表用逗号分隔。它们优先于模型生成的内容；依赖也可以在正文里直接写 `skill://` URI。

### 治理技能库

- 先找再写：换三种说法都搜不到、内容是私有知识、而且已经重复出现两次以上，才新建技能（cangurel81）。
- 清理副本：翻译和镜像目录会把一个技能变成多个，曾有 966 个里 651 个是副本（cangurel81）。
- 定期看[健康清单](#治理)（jestatsio/skillroute 的 stats、hussi9 的采纳率）。
- 未审核的技能不参与自动推荐，只能显式点名。
- 用元数据覆盖修正第三方技能的路由信息，不改它的源文件（jestatsio/skillroute 的 overlay）；下发给宿主的 frontmatter 必须保持原样（SEP-2640）。

### 路由

- “不推荐”是正式输出，阈值由期望代价推出（lparuchuru-titan、coderdoctor97）。
- 先保召回再求精度：Recall@50 漏掉的技能，后面补不回来。
- 正文用于向量召回和重排，不进关键词索引：关键词匹配全文会误触发（lparuchuru-titan：0/10 → 3/10），而大库里正文是关键信号（SkillRouter：隐藏正文下降 37–44 个百分点）。
- 中文：词典分词（gse、jieba）预分词 + trigram 兜底 + 多语言向量；不要用按空格分词或 FTS5 默认分词器。
- 英文：转小写、去停用词、取词干（Snowball），同 Lucene 和 Elasticsearch 的 english 分析器。
- 跨语言：关键词匹配不能跨语言，扩展问法和标签中英文都生成，并进关键词索引（权重低于作者原文）。
- 多技能是选一组互补的技能：区分“两个都要”和“二选一”，不要直接取 top-k（DSR）。
- 关系图只用来排顺序，不用来召回：知识图谱在同等预算下召回更低（arXiv 2608.06196），沿依赖补全的效果在独立复评里也没有复现（arXiv 2610.41905）。
- 置信度要校准；换模型或正文片段策略后重新拟合。
- 能推送就推送：支持 hook 的宿主在提交 prompt 时注入路由结果；只能拉取时，在工具描述和服务器说明里写清“先路由”（hussi9、skills-mcp）。

### 评测

- 查询不能照着技能描述写，作者自写的查询会让 hit@5 虚高最多 44 个百分点（arXiv 2608.06196）。
- 评测集要包含：反例（不该推荐任何技能）、多技能请求、换了说法的请求、中文请求。
- 分阶段看指标：Recall@50、Hit@1、FullCoverage@3、ECE、三种决策的混淆矩阵。
- 改配置或换模型前回放历史请求，门禁不过不上线（jestatsio/skillroute 的 golden eval 与网格调参）；调参和门禁用不同的数据，否则指标偏乐观。
- 用线上反馈持续补充评测集：采纳率、推荐后被忽略、反问后的选择（hussi9）。

### 交付与执行

- 遵守 SEP-2640：技能标明来源、按不可信输入对待，逐文件给出 digest，缓存按 digest 校验，解压只在服务端做（见 [MCP 规范](#mcp-规范)）。
- 脚本交给宿主执行：保持宿主的权限确认和沙箱开启，不要对技能缓存目录里的命令一律放行。
- digest 只能发现损坏，不能证明内容可信：靠审核把关，并锁定审核过的内容，防止审核后被换掉（jestatsio/skillroute 的 toolprint；本项目的版本不可变，public 技能逐版本审核）。

## 调研结论

调研时间 2026-11。开源项目数据来自 README 和论文摘要，未复现；SkillRouter 和 jestatsio/skillroute 另做了代码级核对。

### 开源方案对比

原生做法（Anthropic Agent Skills 的渐进式披露）：name + description 常驻上下文 → 命中后读 SKILL.md → 按需读附件，路由完全由模型完成。技能变多后的问题（项目自述数据）：

| 问题 | 数据 |
|---|---|
| token 开销 | 291 个技能每次会话约 22,600 tokens（hussi9）；117 个技能每轮约 7,267 tokens（skill-search） |
| 不触发 | 装了 291 个，调用过 80 个，上个月只用了 32 个（hussi9） |
| 目录污染 | 966 个 SKILL.md 中 651 个是翻译或镜像副本（cangurel81） |
| 出错没人发现 | 路由失效两个月无人察觉（hussi9） |

架构分类：

| 类型 | 在哪决策 | 代表 |
|---|---|---|
| 元技能 | 模型上下文内 | Liber1917、devansh0703 |
| 分层聚合 | 安装期 | chrishan17、modiqo/skillspec（router 模式） |
| 检索服务（模型主动调用） | 工具调用时 | lparuchuru-titan、coderdoctor97、jestatsio/skillroute、各类向量 MCP |
| Hook 预路由（宿主推送） | 第一次工具调用前 | hussi9 |
| 学习型检索（研究） | 服务端 | SkillRouter、Toollery、DSR |

对比矩阵：

| 项目 | 匹配方式 | 索引内容 | 输出 | 能否“不推荐” | 接入方式 | 依赖 |
|---|---|---|---|---|---|---|
| Liber1917/skill-router | LLM 读规则表 | 路由规则 | 技能或流水线 | 否 | SKILL.md | 无 |
| devansh0703/skill-router | LLM 实时比对 | name + description | 前 1–3 个 | 否 | SKILL.md + shell | 无 |
| chrishan17/skill-router | 宿主原生 + 分组描述 | 合成的描述 | 组 → 子技能 | 靠“何时不用” | SKILL.md | Python |
| lparuchuru-titan/skill-router | IDF 加权关键词 | name + description + keywords | 待加载集合 | 低于阈值返回 `[]` | MCP + 可选 hook | Node 18 |
| coderdoctor97/Skill-Router | 结构化打分 | manifest | 三态 + 有序计划 | 是 | SKILL.md + CLI | Python 标准库 |
| jestatsio/skillroute | 词法 + 检索后端 + 仓库语言 + 关系 | 摘录（不含正文） | 排序 + 置信度 + 依据 | 只能标记反问 | MCP 等 6 种 | Python + Node |
| hussi9/skill-router | 选择器模型 → 词法 → 小模型裁决 | 适用场景、关键词、项目别名 | 路由卡 | 低于 0.8 静默 | Claude Code hooks | Python + 可选 API |
| sowhan/skill-search | 向量 | 完整描述 | top-k | 阈值 | MCP + 只显示名字 | fastembed |
| Jignesh-Ponamwar/skills-mcp | 向量 | 描述 + 触发词 | top-k + 分数 | 校准阈值 | 远程 MCP | Cloudflare + Qdrant |
| ptbsare/skillsearch-mcp-server | 向量 | SKILL.md 内容 | top-k + 文件清单 | 阈值 0.3 | MCP | Postgres + pgvector |
| bobmatnyc/mcp-skillset | 向量 + 知识图谱 | 技能 + 依赖图 | 推荐 | 未提供 | MCP | Python |
| K-Dense-AI/claude-skills-mcp | 向量 | 技能描述 | top-k | 未提供 | MCP（已停止维护） | PyTorch |
| SkillRouter | 召回 + 重排模型 | 全部字段，含正文 | 排序 | 否 | 无（研究发布） | PyTorch |

各项目值得借鉴的点：

- Liber1917：组合语义（pipeline / parallel / compose）；本地没有匹配时用 `npx skills find` 远程查找。
- devansh0703：要求把 SKILL.md 真正读进上下文，而不是只报个名字。
- chrishan17：分组后子技能设 `disable-model-invocation: true`，21 个描述合并成 1 个（约 400 tokens）。
- lparuchuru-titan：自带消融实验，加入正文后误触发从 0/10 升到 3/10；换说法的 12 条请求里 4 条无结果、8 条选错，是关键词匹配的上限。
- coderdoctor97：use_when / not_when 边界声明，route / ambiguous / no_route 三态。
- cangurel81：技能库健康检查，按 locale 目录和 SHA-1 识别副本，标出过短的描述。
- jestatsio/skillroute：工程骨架，包括宿主清单、路由记录、统计、规范校验、内容锁定。
- hussi9：Hook 推送、项目路由、分级强制、子代理继承路由、按采纳率自学习。
- skill-search：只显示名字 + 检索，117 个技能每轮 7,267 → 887 tokens。
- skills-mcp：远程注册中心交付，只嵌入描述和触发词；需要在项目根目录放主技能来约束模型。
- skillsearch-mcp-server：从 embedding 接口自动探测向量维度，换模型时自动重建。
- mcp-skillset：prompt 注入检测和仓库信任分级。
- K-Dense：停更原因是主流宿主已原生支持 skills，“用 MCP 转发技能”本身不再必要；大型技能库的路由仍有价值。

论文：

| 论文 | 结论 |
|---|---|
| SkillRouter（arXiv 2603.22455） | 约 8 万技能、高重叠场景下，隐藏正文使准确率下降 37–44 个百分点；1.2B 召回 + 重排 Hit@1 74.0% |
| Toollery（arXiv 2609.22218，EMNLP 2026） | 离线为每个技能生成用户问法并建索引，在线只给模型 top-K，提高召回 |
| DSR（arXiv 2609.05824） | 多技能任务应选互补集合，用 DPP 做多样性重排 |
| Comparative Approaches（arXiv 2608.06196） | 690 个技能上混合检索 hit@5 为 73.5%；知识图谱在相同预算下低 11.2 个百分点；作者自写查询会让 hit@5 虚高最多 44 个百分点 |
| Graph-of-Skills（arXiv 2604.05333 v4） | 用向量和词法取种子，沿依赖边反向扩散，把前置技能补进技能包；作者报告奖励和完整率都有提升 |
| Completeness and Cost（arXiv 2610.41905） | 对比六类检索结构在多工具请求上的完整率（所需工具全部进入前 k）：目标越多完整率越低；没在领域内训练、每次最多调用一次模型的结构，包括依赖图，在 AppWorld 上 k=16 时都不超过 10% |
| SkillOrchestra（arXiv 2602.19672） | 名字相近但问题不同：按技能能力在多个 Agent 之间路由，而不是挑选技能 |

关键取舍：

| 取舍 | 结论 |
|---|---|
| 拉取还是推送 | 拉取依赖模型记得调用；推送一定生效，但绑定宿主 |
| 是否用正文 | 关键词匹配时正文是噪声；万级高重叠库配训练过的模型时正文是关键信号 |
| 输出语义 | 成熟项目都把“不推荐”作为正式输出 |
| 多技能 | 本质是选一组互补的技能，不是取 top-k |
| 知识图谱 | 同等预算下召回更低；沿显式依赖补全前置技能，作者报告有提升，独立复评的完整率仍然很低；更适合表达依赖顺序 |
| 评测 | 查询必须换说法写，并包含反例 |
| 中文 | 按空格分词和 FTS5 默认分词器都失效，需要专门分词 + 多语言向量 |

技能是否要落到本地：

| 交付方式 | 代表 | 说明 |
|---|---|---|
| 装进宿主技能目录 | 多数项目 | 路由只决定加载哪个，加载靠宿主原生机制 |
| 放在本机但存在路由器自己的目录，经 MCP 返回 | lparuchuru-titan、mcp-skillset、K-Dense（本地后端） | 不占宿主技能列表 |
| 远程注册中心 | skills-mcp、SkillRouter 研究设定 | 本地只需要一条主技能指令；脚本执行仍需本地或远端执行环境 |

### SkillRouter 与 jestatsio/skillroute

基于 SkillRouter 2f0c69f（2026-06-25）和 jestatsio/skillroute a287deb（2026-10-13，v0.6.0）的静态阅读。行号中，jestatsio/skillroute 的文件在 `src/skillroute/` 下，SkillRouter 的在 `src/` 下。

| 维度 | SkillRouter | jestatsio/skillroute |
|---|---|---|
| 定位 | 研究：模型 + 基准 | 工程：本地路由服务 |
| 算法 | 召回模型 + 重排模型（各 0.6B） | 加权词重叠或 BM25 + 可选向量 + 仓库语言 + 关系分 |
| 是否用正文 | 用（召回读 8000 字符，重排读 2000 字符） | 不用，只用约 2.6K 字符的摘录 |
| 适用规模 | 约 8 万 | 几百到一两千 |
| 输出 | 排序列表 | 排序 + 置信度 + 理由 + 依据 + 反问 |
| 能否“不推荐” | 不能 | 只能标记反问 |
| 中文 | 只用英文微调，未验证 | 本地模式基本不可用 |
| 接入 Agent | 没有 | MCP、插件、15 个宿主 |
| 评测 | 75 条专家标注任务、12 项指标 | 3–4 条示例 + 网格调参 |
| 治理 | 没有 | 路由记录、统计、可视化界面 |

结论：SkillRouter 解决“选得准”，jestatsio/skillroute 解决“接得进、看得见”。本项目借用前者的文本格式、重排模板和评测方法（重排可选用它的模型），借用后者的规范校验、摘录规则、输出结构、调参和宿主清单，再补上中文分词和三态决策。

**SkillRouter**：论文的公开评测发布，包括评测脚本（约 660 行 Python）、基准、两个 0.6B 模型，没有训练代码。

| 项 | 内容 |
|---|---|
| 召回模型 | SkillRouter-Embedding-0.6B：基于 Qwen3-Embedding-0.6B 对比学习微调，Apache-2.0，英文 |
| 重排模型 | SkillRouter-Reranker-0.6B：基于 Qwen3-Reranker-0.6B listwise 微调，Apache-2.0，英文 |
| 基准 | 87 个任务（来自 SkillsBench），75 个计分（24 个单技能、51 个多技能）；Easy 池 78,361 个技能，Hard 池 79,141 个 |
| 指标 | nDCG@1/3/10、Hit@1、Precision@3、MRR@10、Recall@10/20/50、FullCoverage@3/5/10 |

```
query = 固定指令 + 任务描述[:2000]（common.py:44）
skill = "name | desc[:500] | body[:8000]"（run_open_model_eval.py:158）
  → 召回模型：左填充，取最后一个 token，L2 归一化（common.py:32-41, 122-140）
  → 与全部技能向量做矩阵乘法，取 top-20（:162, :182）
  → 重排：Qwen3 模板 + "name | desc[:500] | body[:2000]"，分数 = logit(yes) − logit(no)（:42-87，common.py:143-152）
```

- Hard 层干扰项的 ID 形如 `degraded/mesh-analysis_steps-removed_162`（删步骤 182 个、改约束 176 个），推断是正确技能的降级副本，只有正文不同，会放大“正文决定性”的结论。
- Hit@1 对多技能任务偏宽松，严格指标是 FullCoverage；基准里没有“不该推荐”的反例；查询是长任务说明，和交互式请求的分布不同。
- 每次运行都重新编码整个技能池，没有向量索引；加载模型时开了 `trust_remote_code`。
- 可复用：文本格式、重排模板和 yes/no 打分、`metrics.py`、评测数据格式、重排模型权重（召回改用云端 embedding API）。

**jestatsio/skillroute**：Python 核心约 7.7K 行（路由相关约 1.7K 行）、测试约 5.3K 行，另有 TS 写的 MCP 服务、React 界面、15 个宿主清单。代码重心在接入和运营，不在算法。

```
入口层   CLI(cli.py)   MCP: index.ts → bridge.ts（每次调用都 spawn）→ cli.py bridge   UI(ui_server.py)
领域层   Router(routing.py) ─ Reranker(rerankers.py)   evals.py / tuning.py   analytics.py
检索层   RetrievalBackend(backends.py)：local-token | fts5(内存) | astra | langchain
数据层   Catalog(catalog.py) + migrations.py：SQLite（WAL，schema v2）
解析层   parser.py  spec.py  overlays.py
接入层   harnesses/*.toml + harnesses.py / harness_render.py / harness_setup.py / harness_doctor.py
```

路由打分（routing.py）：总分 = 0.5×词法 + 0.25×检索后端 + 0.15×仓库语言 + 0.10×关系；词法 = Σ 字段权重 × 命中词数 / 查询词数；置信度 = min(max(总分/2.5, 检索分×0.65), 0.99)；第一名低于 0.18，或前两名相差不到 0.025 时反问。

工程亮点：

- 宿主接入数据化：每个宿主一个 TOML，声明探测方式、配置路径和 6 种接入方式；`harness doctor` 会真的启动 MCP 服务来验证配置。
- 可观测：每次路由记录调用方和每个候选的分项得分；`stats` 能回答“哪些技能从没被推荐过”“哪些描述互相抢”“哪一项在主导排序”。
- 治理：Agent Skills 规范校验可作 CI 门禁；overlay 不改源文件就能修正元数据；按内容哈希去重；toolprint 锁定技能内容。
- 存储：WAL；迁移时 `BEGIN IMMEDIATE` 加锁并先备份，遇到更新版本的库拒绝打开；路由记录最多保留 2 万条，另有按天汇总。
- 核心只用 Python 标准库。

问题清单：

| # | 位置 | 问题 |
|---|---|---|
| 1 | backends.py:51 | 默认后端和词法项用同一套词重叠打分，“混合检索”实际是关键词算了两遍 |
| 2 | text.py:7 | 分词只认英文字母；FTS5 默认分词器把不带空格的中英文粘成一个词 |
| 3 | parser.py:191 | 只存摘录，正文不参与打分 |
| 4 | routing.py:292 | 关系分是固定加减分，与请求无关 |
| 5 | routing.py:280、rerankers.py:57 | 置信度是经验公式；外部重排不更新置信度 |
| 6 | routing.py:228 | 没有独立的“不推荐”结果 |
| 7 | bridge.ts:118、backends.py:206、catalog.py:753 | 每次调用起新进程；FTS 索引每个进程重建；每个技能多查两次库 |
| 8 | index.ts:24、cli.py:1064 | 工具参数暴露数据库路径和后端选择 |
| 9 | cli.py:1069 | bridge 不记录调用来自哪个宿主 |
| 10 | catalog.py:637 | record_outcome 没有调用方 |
| 11 | harness_render.py:440 | hook 模式调用的子命令不存在 |
| 12 | parser.py:302 | 技能 ID 含内容哈希，修改后身份就变了 |
| 13 | analytics.py:245 | 重复检测是 O(N²)，而且只认英文 |
| 14 | index.ts:84 | 只返回 JSON 文本，没有结构化输出 |

可复用：

| 模块 | 处理方式 |
|---|---|
| spec.py | 规则移植到入库服务（Go），加上 SEP-2640 的限制 |
| parser.py | 摘录规则移植到入库服务（Go）；改为完整文件清单、逐文件 digest、保留正文、用 URI 作身份 |
| catalog.py | 运行记录的裁剪和按天汇总，用在路由服务 |
| routing.py | 保留输出结构（理由、依据、分项得分、反问） |
| tuning.py | 保留网格调参写法，改为调 RRF k、各路权重和多技能参数 |
| harnesses/ | 原样复用，修复 hook 模式 |
| context.py | 操作系统和可用命令的探测移植到 Edge（Go） |

许可：两个项目的代码都是 MIT，SkillRouter 的模型权重是 Apache-2.0。

### MCP 规范

**Skills 扩展（SEP-2640）**：标识 `io.modelcontextprotocol/skills`，2026-09-13 定稿，扩展处于 Beta，写于基础协议 2026-07-28 之上。只规定发现和读取，技能格式本身交给 Agent Skills 规范。

| 方法 | 要求 |
|---|---|
| `skills/list` | 声明扩展就必须实现；大型、生成式或无法枚举的技能库可以返回空列表或部分列表；支持分页 |
| `skills/get` | 按 URI 返回单个技能条目，没有列出的技能也必须能查；不存在时返回 -32602 |
| `resources/read` | 读取技能文件，没有技能专属语义 |
| `resources/directory/read` | 可选；服务器声明 `directoryRead: true` 后才能调用，返回目录的直接子项 |

- URI 为 `skill://<技能路径>/<文件路径>`。技能路径最后一段必须等于 frontmatter 的 `name`，前面的段由服务器自定；首段不做 DNS 解析。
- 条目包含原样的 frontmatter 和完整的 resources 清单：每个文件的 URI、`sha256:` digest、字节数。生成式技能可以标为 `"resources": "dynamic"`。
- 每个技能最多 512 个文件、总大小 16 MiB。
- 服务器可以在 `server/discover` 的 instructions 里直接给出技能 URI。
- 用 `resources/read` 读到 SKILL.md 不等于加载技能：只有宿主自己的加载流程（校验 digest、走批准）才算加载。
- 嵌套技能只是外层技能的普通文件，单独启用需要重新征得用户同意。
- 删掉的功能：打包分发（tar / zip）。原因是解压攻击面太大（压缩炸弹、路径穿越、软链接逃逸、大小写和 Unicode 冲突覆盖 SKILL.md、setuid 位等），而且两种分发方式并存会造成互通问题；代价是无法表达可执行位和软链接。

安全要求：

- 把 MCP 下发的技能内容当不可信输入；进入上下文时标明来源服务器，不能伪装成本地技能。
- 把 MCP 技能视为比远程工具调用风险更高的面：它能把服务器写的字节放到宿主上，并让模型去执行。
- 不允许隐式本地执行：执行技能里的脚本、frontmatter 声明的 hook，或正文要求的任何命令，都需要逐技能的用户批准。
- 资源读取限定在技能所属的服务器，跨服务器读取需要逐次批准；用宿主分配的标签识别服务器，不用服务器自报的名字。
- 按来源区分命名空间，同名技能不能互相覆盖，冲突时提示用户。
- MCP 来源技能的 `allowed-tools` 默认忽略，除非用户单独批准。
- 批准绑定内容：持久化的批准绑定到批准时的全部 URI 和 digest，任何变化都视为撤销；dynamic 技能无法绑定内容。
- digest 不是安全边界：没有签名，而且和内容来自同一个服务器。
- 缓存：要么只有宿主可写且不原地修改，要么每次读取都重算 sha256；缓存目录不能在任何本地技能扫描路径中；缓存内容永远按“来自 MCP”对待。

客户端支持（ext-skills 的实现清单，2026-12-12 查阅）：

| 实现 | 状态 |
|---|---|
| Claude Code | 公测（v2.1.331 起）；服务器的技能显示为 `/<服务器>:<技能>`，按版本批准 |
| Claude（claude.ai） | 连接器公测，Pro、Max、Ultra 默认开启 |
| VS Code（GitHub Copilot） | 1.147 起默认开启，按服务器授权 |
| MCPJam Inspector | 支持（v3.17.0 起对齐正式发布的规范） |
| fast-agent | 支持，第一个与 hf-mcp-server 端到端互通 |
| MCP Inspector | 部分支持（v2.6.0 起） |
| ChatGPT、Codex | 计划中；2026-11 撤回了提交插件时导入技能 |
| Goose | 计划中 |
| Gemini CLI、Cursor、Windsurf | 不在实现清单里 |

- SDK：TypeScript v2.4.0、C# v2.4.0（实验包）、Rust rmcp 3.9.0、Ruby v1.9.0、FastMCP v4.2.0 已发布支持；Python 已合并（#3485），还没进入发布版本（最新 v2.3.0）；Go 已在主干合并（`extensions/skills`），还没进入发布版本（最新 v1.9.1）。
- 服务器：hf-mcp-server 已支持；github-mcp-server 从 v2.2.0 起可选开启；Cloudflare、Glean、Google MCP Toolbox、n8n、Langfuse 等也已提供。
- 社区服务器大多把技能包装成普通 MCP 工具，能在 Claude Code、Cursor 里用，但彼此不互通，也不是标准协议；也有服务器在扩展之外另给一套镜像工具，照顾不支持扩展的客户端（如 FastMCP Skill Drop、Capgo）。

**基础协议 2026-07-28**：

| 变化 | 内容 |
|---|---|
| 无状态 | 取消 initialize 握手；协议版本和客户端能力随每个请求的 `_meta` 发送，clientInfo 建议带上；新增必须实现的 `server/discover` |
| MRTR | 服务器需要额外信息时返回 `resultType: "input_required"` 和 `inputRequests`，客户端重试时带上 `inputResponses`；取代服务器主动发起的 elicitation、sampling、roots 请求 |
| 扩展机制 | 能力声明新增 `extensions` 字段；tasks 成为 `io.modelcontextprotocol/tasks` 扩展，改为轮询 `tasks/get` |
| 缓存属性 | `server/discover`、`tools/list`、`resources/read` 等结果必须带 `ttlMs` 和 `cacheScope`；Skills 扩展的 `skills/list`、`skills/get`、`resources/directory/read` 同样必须带 |
| 弃用 | Roots、Sampling、Logging；HTTP+SSE 传输；OAuth 动态客户端注册 |

对本项目的影响：

| 结论 | 落在哪一层 |
|---|---|
| 两套接口；`skills/list` 只返回部分列表，大型技能库靠 `route` 给出 URI | [协议层.md](docs/layers/协议层.md) |
| 无状态：会话信息由调用方传入；反问走 MRTR | [协议层.md](docs/layers/协议层.md) |
| 逐文件 sha256 清单、frontmatter 原样、缓存属性 | [数据层.md](docs/layers/数据层.md) |
| 512 文件 / 16 MiB；只在服务端解压；不支持嵌套 | [入库层.md](docs/layers/入库层.md) |
| 缓存规则 | [边缘层.md](docs/layers/边缘层.md) |
| 禁止隐式执行、`allowed-tools` 默认无效、批准绑定内容都是对宿主的要求，skillroute 不执行脚本 | [协议层.md](docs/layers/协议层.md#脚本) |
| 不依赖 Sampling：反问问题用模板生成 | [协议层.md](docs/layers/协议层.md#反问) |

## 术语

| 术语 | 含义 |
|---|---|
| 宿主 | 运行 Agent 的程序，如 Claude Code、Codex、Cursor |
| 路由服务 | 中心服务：技能交付、路由与检索，见[组件与部署](#组件与部署) |
| 入库服务 | 中心服务：技能数据唯一的写入方，见[组件与部署](#组件与部署) |
| 编码服务 | 中心服务：向量相关的一切，见[组件与部署](#组件与部署) |
| Edge | 开发机上的本地进程：对宿主是 stdio MCP 服务，经路由服务的 HTTP 接口访问路由服务 |
| 技能 URI | `skill://<命名空间>/<名字>`，技能的稳定身份；最后一段等于 frontmatter 的 `name` |
| 节点 | 资源层级的一个节点；平台、组织、个人空间、部门、项目、命名空间都是节点，各产品叫法不同 |
| 命名空间 | 技能 URI 中名字之前的部分，如 `acme/billing`，即节点的 slug 路径；第一段是所有者，后面是下级节点；授权和来源绑定都作用在命名空间上 |
| 所有者 | 技能所属的租户：组织或个人空间（平台本身也是组织），是技能 URI 的首段，也是存储隔离的单位 |
| 可见性 | 授给节点的读者角色：public 授给 `node:*`（全部账号），internal 授给所有者（组织的全体成员），private 没有这类授权，只有被授权者能看 |
| 授权 | 在一个范围上把一个角色授给一个主体：角色给功能权限，范围给数据权限；主体是成员、用户组、服务、密钥，或一个节点（指其下的全体成员） |
| 用户组 | 租户里的一组成员，只用于授权；可以手动维护、由 SCIM 同步或按令牌声明映射 |
| 统一登录服务 | 单独部署的组织与权限模块：多个应用共用的授权服务器和目录；应用也可以内嵌这个模块独立部署 |
| 领域 / 标签 | 每个技能的分类，由作者声明、规则推断、模型生成合并：领域取平台维护的列表中的一个，标签是 3–8 个关键词；用于浏览和筛选 |
| 人工修正 | 人对生成内容（领域、标签、依赖、扩展问法）的更正，按技能记录，换版本后继续生效；和分数的“校准”不是一回事 |
| digest | 单个文件原始字节的 sha256，写作 `sha256:…` |
| 版本号 | 文件清单（路径、大小、digest）的 sha256，只由内容决定 |
| 通道 | 指向某个版本号的指针，如 stable、beta；发布和回滚只移动它 |
| listed | 技能是否出现在 `skills/list` 的部分列表里 |
| 内容层 / 元数据层 / 派生层 | 数据层里存技能数据的三块：不可变的文件字节 / 事实来源 / 可重建的派生数据（正文副本、摘录）；第四块是运行记录 |
| 运行记录 | traces（路由记录）、trace_candidates（候选明细）、outcomes（使用反馈）、evals（评测运行） |
| 链路 | OpenTelemetry 的 trace：一次请求跨服务的调用过程，用于运维，按采样保存；和路由记录（`traces`）不是一回事，见[可观测.md](docs/layers/可观测.md) |
| yanked / revoked | 下架（不进通道和路由，按版本号仍可读，可以撤销）/ 撤回（任何读取都拒绝，是终态） |
| 停用（deprecated） | 技能级标记：仍可读取，不参与自动推荐 |
| 未审核 | 还没审核通过的版本（draft、review）：只有在该命名空间上有 `skills.versions.read` 的人能用 `load` 带版本号试用，不参与自动推荐 |
| 召回 / 重排 | 先从全库快速找出候选，再逐个精细打分 |
| BM25 | 关键词相关度算法 |
| trigram | 按连续 3 个字符建索引，用于子串匹配 |
| RRF | 按排名合并多路结果：Σ w / (k + rank) |
| 扩展问法 | 入库时为每个技能生成的“用户可能会怎么问”，单独编码后参与召回 |
| 校准 | 把重排模型的原始分数转换成概率 p |
| 代价决策 | 按期望代价在推荐（route）、反问（ambiguous）、不推荐（no_route）中取最小 |
| 残差相似度 | 去掉请求方向的分量后再比较两个技能的相似度，用于判断冗余 |
| Recall@50 / FullRecall@50 | 正确技能中任意一个 / 全部进入前 50 的比例 |
| Hit@1 | 第一名就是正确技能的比例 |
| FullCoverage@k | 前 k 个覆盖全部所需技能的比例 |
| ECE | 预期校准误差：预测概率与实际命中率的差距 |
| MRTR | MCP 2026-07-28 的多轮请求模式：服务器返回 `input_required`，客户端补齐信息后重试 |

## 来源

- 开源项目：[Liber1917/skill-router](https://github.com/Liber1917/skill-router) · [devansh0703/skill-router](https://github.com/devansh0703/skill-router) · [chrishan17/skill-router](https://github.com/chrishan17/skill-router) · [modiqo/skillspec](https://github.com/modiqo/skillspec) · [lparuchuru-titan/skill-router](https://github.com/lparuchuru-titan/skill-router) · [coderdoctor97/Skill-Router](https://github.com/coderdoctor97/Skill-Router) · [cangurel81/skill-router](https://github.com/cangurel81/skill-router) · [jestatsio/skillroute](https://github.com/jestatsio/skillroute) · [hussi9/skill-router](https://github.com/hussi9/skill-router) · [K-Dense-AI/claude-skills-mcp](https://github.com/K-Dense-AI/claude-skills-mcp) · [skill-search](https://pypi.org/project/skill-search-mcp/) · [Jignesh-Ponamwar/skills-mcp](https://github.com/Jignesh-Ponamwar/skills-mcp) · [ptbsare/skillsearch-mcp-server](https://github.com/ptbsare/skillsearch-mcp-server) · [mcp-skillset](https://pypi.org/project/mcp-skillset/) · [zhengyanzhao1997/SkillRouter](https://github.com/zhengyanzhao1997/SkillRouter)
- 模型：[SkillRouter-Embedding-0.6B](https://huggingface.co/pipizhao/SkillRouter-Embedding-0.6B) · [SkillRouter-Reranker-0.6B](https://huggingface.co/pipizhao/SkillRouter-Reranker-0.6B) · [SkillRouter-Eval-Core](https://huggingface.co/datasets/pipizhao/SkillRouter-Eval-Core)
- 论文：[SkillRouter](https://arxiv.org/abs/2603.22455) · [Toollery](https://arxiv.org/abs/2609.22218) · [DSR](https://arxiv.org/abs/2609.05824) · [Comparative Approaches](https://arxiv.org/abs/2608.06196) · [SkillOrchestra](https://arxiv.org/abs/2602.19672)
- MCP：[SEP-2640 Skills Extension](https://modelcontextprotocol.io/seps/2640-skills-extension) · [modelcontextprotocol/ext-skills](https://github.com/modelcontextprotocol/ext-skills) · [Skills Over MCP 工作组](https://modelcontextprotocol.io/community/working-groups/skills-over-mcp) · [zeke/skills-over-mcp](https://github.com/zeke/skills-over-mcp) · [MCP 2026-07-28 changelog](https://modelcontextprotocol.io/specification/2026-07-28/changelog) · [Claude Code MCP 文档](https://code.claude.com/docs/en/mcp) · [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk) · [huma mcp](https://github.com/danielgtaylor/huma/tree/main/mcp)
- 云 API 与部署：[百炼 文本排序 API](https://help.aliyun.com/en/model-studio/text-rerank-api) · [百炼 向量与排序模型](https://help.aliyun.com/zh/model-studio/embedding-rerank-model/) · [硅基流动 Rerank API](https://docs.siliconflow.cn/cn/api-reference/rerank/create-rerank) · [vLLM Qwen3-Reranker 示例](https://docs.vllm.ai/en/v0.10.2/examples/offline_inference/qwen3_reranker.html)
