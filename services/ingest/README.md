# 入库服务

skillroute 里技能数据唯一的写入方：从 git 仓库和 zip 上传接收技能，检查与校验后写入内容层和元数据层，合并作者声明、规则推断和模型生成的领域、标签、依赖和扩展问法，经审核发布后移动通道，并维护派生层和编码服务里的向量。路由服务只读这些数据，按 `events` 增量更新。设计（技能目录、检查规则、元数据合并、审核与发布）见 [入库层.md](../../docs/layers/入库层.md)，表结构见 [数据层.md](../../docs/layers/数据层.md)。

## 依赖

| 依赖 | 用途 |
|---|---|
| Postgres | 元数据层、派生层和后台任务队列 |
| 内容存储 | 内容层：本地目录或 S3 协议的对象存储 |
| 登录服务 | 签发令牌的授权服务器（[apps/login](../../apps/login/README.md)，或接入的统一登录服务）：和它共用一个库，用库里的签名公钥在本地校验 JWT，不调用它；资源元数据（RFC 9728）指向它 |
| 编码服务 | 送审前查近似重复，发布后写入、更新、删除向量；契约见 [encoder/docs/openapi.json](../encoder/docs/openapi.json) |
| 模型 | OpenAI 格式的 Chat Completions，一次生成领域、标签、依赖和扩展问法 |
| git | 读取 git 来源（2.29 以上，建议 2.44 以上） |
| OpenTelemetry 后端 | 可选：Collector 或兼容 OTLP 的后端（如 Langfuse），接收链路、指标和日志，见[可观测.md](../../docs/layers/可观测.md) |

主要的库：huma（路由和 OpenAPI）、pgx、sqlc（由 SQL 生成表结构和查询）、goose（迁移）、River（后台任务）、gocloud.dev/blob（内容存储）、openai-go、goldmark（摘录）、jsonschema（scripts.yaml 校验）、gitleaks（v8.30.1，2026-12-15 查阅，密钥扫描）、go-jose（JWT）、fsnotify、caarlos0/env 和 godotenv（配置）、cobra、OpenTelemetry（otelhttp、otelpgx、otelriver、otelslog、autoexport）。和路由服务共用的代码在 [packages/go](../../packages/go)：huma 的接入和错误信息的语言包（`rest`，响应用 encoding/json/v2 确定性编码）、RFC 9457 错误和其他服务错误响应的解码（`problem`）、可翻译的错误和语言协商（`locale`）、组织与权限模块（`iam`：目录、授权、判断、审计、开关、申请和它的管理接口）、skillroute 的权限声明、启用策略和可见性判断（`policy`）、技能 URI、路径规则、文件摘要和 frontmatter（`skill`）、内容层（`content`）、编码服务客户端（`encoder`，oapi-codegen v2.9.0 从编码服务契约生成）、数据库连接、迁移和启动时的核对（`postgres`，错误码用 pgerrcode）、配置文件和与路由服务共用的配置项（`config`）、遥测的初始化和模型调用的 span（`telemetry`）。

## 代码结构

遵循仓库的[服务目录结构](../../AGENTS.md#服务与客户端程序)：

```
main.go                      命令行：serve、migrate、admin、import、watch、openapi
internal/
├── api/                     登记接口和处理函数；认证、组织与权限的管理接口由 packages/go 的 iam 挂上，服务器和错误格式用 rest、problem；发布工具的 MCP 服务器来自 packages/go 的 adapter；locales/ 是本服务错误信息的中文译文
├── models/                  接口的请求与响应
├── services/                应用服务：浏览、入库、元数据、审核、发布、依法删除、来源、命名空间、启用策略、派生数据
├── domain/                  SKILL.md 和 scripts.yaml 校验、技能包检查、文件数和体积上限、跳过的文件、zip 来源适配器、扫描（提示注入、隐藏字符、脚本；密钥检测器、模型标注器和 webhook 的接口）、摘录、元数据合并、事件、后台任务的参数
├── schemas/                 表和查询，由 sqlc 从 migrations/ 和 queries/ 生成
├── repositories/            事务、加锁、事件、审计和后台任务入队（含入队选项）；个人空间节点的创建；迁移和启动时的核对；从内容层读出技能内容
├── clients/                 模型的客户端、git 来源适配器和 webhook 校验、gitleaks 密钥扫描；import 和 watch 读取、监视的本地目录
├── tasks/                   River 队列、定时任务和后台任务：定期拉取、同步来源、生成元数据、派生数据、垃圾回收
└── app/                     配置文件、组装、启动
migrations/                  goose 迁移；组织与权限的表由 packages/go/iam 的迁移建，在本服务的迁移之前执行
queries/                     sqlc 的查询
docs/openapi.json            接口契约，从代码生成
```

## 接口

契约见 [docs/openapi.json](docs/openapi.json)；合并后的接口文档在控制台的 `/docs`。权限名见[skillroute 的声明](../../docs/layers/组织与权限.md#skillroute-的声明)，判断时按技能所在的节点和技能本身（个人空间只认本人）；看不到的技能一律返回 404。

| 接口 | 权限 | 作用 |
|---|---|---|
| `GET /health` | 无 | 数据库状态 |
| `POST /uploads?namespace=&channel=` | 命名空间上 `skills.versions.write` | 上传 zip 入库；`namespace` 默认是调用方的个人空间，第一次上传时建立 |
| `GET /skills` | 登录 | 浏览可见的技能：按命名空间、领域、标签、关键词筛选，按 URI 分页；每项带对调用方的启用档位和定档的规则 |
| `GET /skills/{skill}` | 可见 | 技能详情：通道、人工修正、改名指向、调用方在这个技能上的权限、启用档位 |
| `PATCH /skills/{skill}` | `skills.skills.manage` | 弃用、是否列出、改名指向 |
| `DELETE /skills/{skill}` | `skills.skills.manage` | 删除技能和它的全部版本、技能上的授权和启用规则 |
| `GET /skills/{skill}/audits` | `skills.versions.write` | 这个技能和它各版本的审计记录，按时间倒序分页 |
| `PUT /skills/{skill}/visibility` | `skills.skills.manage` | 修改可见性；设为 public 是发起请求，个人技能只能是 private |
| `POST /skills/{skill}/reviews` | 平台上 `skills.public.review` | 审批设为 public 的请求；通过时列出审核过的已发布版本，各通道指向的版本都要在里面；发起请求的人和上传这些版本的人不能审批 |
| `GET /skills/{skill}/versions` | 可见 | 版本列表；未审核、被拒和撤回的版本要 `skills.versions.read` |
| `GET /skills/{skill}/versions/{version}` | 同上 | 版本详情：frontmatter、文件清单、元数据、生效值、需要复核的修正、审核记录；撤回的版本只有记录 |
| `PATCH /skills/{skill}/versions/{version}` | `skills.versions.write` / `skills.skills.manage` | 下架（yanked）或撤回（revoked）；撤回的版本号在所有者下不再接受入库 |
| `DELETE /skills/{skill}/versions/{version}` | `skills.versions.write` | 删除 draft 或 rejected 版本 |
| `POST /skills/{skill}/versions/{version}/reviews` | `skills.versions.review` / 平台上 `skills.public.review` | 审批版本：public 技能由平台审核员，其他由有审批权限的人；上传者不能批准自己的版本（按账号比较，个人空间除外）；public 技能还没经平台审核的已发布版本也在这里补审 |
| `PUT /skills/{skill}/channels/{channel}` | `skills.versions.write` | 把通道指向已发布的版本：发布、回滚 |
| `DELETE /skills/{skill}/channels/{channel}` | `skills.versions.write` | 删除通道 |
| `PUT /skills/{skill}/overrides/{field}` | `skills.versions.write` | 修正 domain、tags、requires 或 questions |
| `DELETE /skills/{skill}/overrides/{field}` | `skills.versions.write` | 取消修正 |
| `DELETE /blobs/{digest}?owner=` | 平台上 `skills.skills.manage` | 依法删除：撤回所有者下含这份内容的全部版本，删除对象，这个 digest 不再接受入库 |
| `GET /reviews` | 登录 | 等待调用方审批的版本和 public 请求：版本号、扫描结论、提交人和提交时间 |
| `GET /sources` | 登录 | 调用方有 `skills.sources.write` 的命名空间上的来源绑定及最近一次同步的结果，可按命名空间筛选 |
| `POST /sources` | 命名空间上 `skills.sources.write` | 绑定来源：`kind` 是来源类型（git），`location` 是位置（repo、ref、path） |
| `DELETE /sources/{id}` | 同上 | 解除绑定，已入库的版本保留 |
| `POST /sources/{id}/sync` | 同上 | 立即同步；来源正在同步时返回 409 |
| `POST /webhooks/{kind}` | 签名 | 来源类型的 push webhook，目前只有 git：校验签名后同步受影响的来源；不接受 webhook 的类型返回 404 |
| `GET /namespaces` | 登录 | 调用方有 `skills.versions.write` 的命名空间（含自己的个人空间）：技能数、生效的审核开关 |
| `GET /availability` | 登录 | 本租户的启用规则和调用方自己的选择 |
| `PUT /availability` | 租户上或本人范围上 `skills.availability.write` | 设一条规则（主体 `node:<租户 ID>` 或 `group:<用户组 ID>`）或本人的选择（`member:<自己的成员 ID>`，只能 enabled 或 blocked） |
| `DELETE /availability/{id}` | 同上 | 删除规则或本人的选择 |
| `POST /rebuild` | 平台上 `skills.derived.rebuild` | 按元数据和内容层重建全部派生数据和向量 |
| `POST /mcp` | `skills.versions.write` | 发布工具的 MCP（Streamable HTTP，无状态，JSON 响应，请求体最多 24 MiB）：`upload`、`update` 把文件打成 zip 走 `POST /uploads` 的同一条路径，见[协议层.md](../../docs/layers/协议层.md#发布工具) |
| `GET /.well-known/oauth-protected-resource/mcp` | 无 | `/mcp` 的 RFC 9728 资源元数据；`/mcp` 是单独的受保护资源，令牌的 scope 不含 `skills.versions.write` 时进入 MCP 之前就返回 403 和 `insufficient_scope`，宿主申请 `skills:write` 重新授权 |

- 组织与权限模块的管理接口（目录、授权、开关、申请、审计、排查、模拟）也由本服务提供，同一份契约，设计见[组织与权限.md](../../docs/layers/组织与权限.md)。
- 每个改变状态的接口在同一个事务里写审计，被拒绝的请求另起事务写一条 denied；技能的变化另写 `events` 给路由服务和 Edge。
- 路径参数 `{skill}` 整体 URL 编码，见[接口约定](../../AGENTS.md#接口)。
- 除 `/health`、`/webhooks/{kind}` 和资源元数据外都要带 `Authorization: Bearer <令牌或 API key>`。
- 入参校验、错误格式和措辞见[接口约定](../../AGENTS.md#接口)，每个接口可能返回的状态码见契约：无权限 403（令牌的 scope 不够时带 `WWW-Authenticate: Bearer error="insufficient_scope"`），状态冲突 409，git 或存储等外部系统失败 502。
- 错误信息按 `Accept-Language` 返回 en-US（默认）或 zh-CN：本服务的译文在 `internal/api/locales/zh-CN.json`，共用的（含 `skill` 包的路径、URI 和 frontmatter 错误）在 `packages/go/rest/locales/zh-CN.json`。

## 配置

配置集中在本目录（[决策 50](../../README.md#关键决策)）：地址、目录、密钥和模型是环境变量，启动时读当前目录的 `.env`（不入库，照 `.env.example` 建，里面是本机开发的示例值），进程里已有的环境变量优先；必填的变量缺了时一次列出全部，进程退出。环境变量设成空值等于没设。

可绑定的仓库这类不随环境变的结构写在配置文件里（默认当前目录的 `config.yaml`，`--config` 指定其他文件），没有这个文件时只用环境变量和默认值；文件里写错的字段名会报错：

```yaml
git:
  repos:
    acme: [https://github.com/acme]
    "*": [https://github.com/public-skills]
```

| 字段 | 环境变量 | 默认值 | 说明 |
|---|---|---|---|
| — | `HOST`、`PORT` | 无，必填 | 监听地址，本机开发是 `127.0.0.1`、`8200`，compose 里是 `0.0.0.0`、`8200` |
| — | `URL` | `http://<HOST>:<PORT>` | 对外地址，末尾的 `/` 去掉，本机开发是控制台开发服务器的 `http://localhost:5180`；资源元数据 `/.well-known/oauth-protected-resource` 里的 `resource` 和 401 挑战头里的 `resource_metadata` 由它得出，`aud` 是它或 `<URL>/mcp` 的令牌也接受 |
| — | `DATABASE_URL` | 无，必填 | Postgres 的完整地址，带用户名和密码，如 `postgres://skillroute:<密码>@127.0.0.1:5432/skillroute`；密码里的特殊字符按 URL 编码 |
| — | `STORAGE_URL` | 无，必填 | 内容层的 [gocloud.dev 地址](https://gocloud.dev/howto/blob/)：本地目录写作 `file:///<目录>?create_dir=true&no_tmp_dir=true&metadata=skip`（Windows 上写盘符，如 `file:///E:/skillroute/content`），本机开发的示例是相对当前目录的 `file://./../../.data/content`，即仓库根目录下的 `.data/content`；或 `s3://` S3 协议的对象存储，凭据用 `AWS_ACCESS_KEY_ID` 等标准环境变量；和路由服务指向同一处 |
| — | `ENCODER_URL` | 空 | 编码服务地址；为空时不查重、不写向量 |
| — | `OPENAI_BASE_URL`、`OPENAI_MODEL`、`OPENAI_API_KEY` | 空 | 生成元数据的模型，是对话模型（如 `qwen-plus`），不是编码服务的向量模型；接口和 OpenAI 的 chat completions 兼容，要支持 JSON 模式。填成向量模型时服务商返回 400，版本停在 draft，任务按退避重试，错误里带着服务商的说明。三个变量依次是接口地址（如 `https://api.openai.com/v1`，填模型名时必填）、模型名和 API key。不填模型名时只用作者声明和规则推断，没有扩展问法 |
| `domains` | — | 见说明 | 平台维护的领域列表，默认为 `development`、`data`、`documents`、`devops`、`security`、`design`、`product`、`business`、`finance`、`research`、`education`、`productivity`、`other` |
| `identity` | `IDENTITY_ISSUER`、`IDENTITY_AUDIENCE` | 见说明 | 签发令牌的授权服务器：`issuer` 是资源元数据里的 `authorization_servers`，默认是 `url` 的源加 `/auth`，即同源部署的登录服务；令牌的 `iss` 要等于它，`aud` 要含 `audience` 或 `url`，`audience` 默认是 `url` 的源，即控制台和登录服务所在的地址；租户和用户名来自令牌的声明，用户组来自库里的目录，没有映射配置 |
| — | `WEBHOOK_SECRET` | 空 | git webhook 密钥；为空时 webhook 返回 503 |
| — | `CONSOLE` | 空，镜像里是 `/srv/console` | 管理控制台构建产物的目录（`apps/web/dist`）；为空时不托管。页面和管理接口路径相同时按 `Accept` 区分，规则见[展示层.md](../../docs/layers/展示层.md#技术与部署) |
| `git` | — | 见说明 | `protocols` 允许的传输协议，默认 `https`、`ssh`；`timeout` 单次拉取超时，默认 `5m`；`limit` 单次拉取传输的数据上限，单位字节，默认 268435456（256 MiB）；读出的文件和 zip 一样不超过 4096 个、64 MiB；`interval` 定期拉取的间隔，默认 `3m`（同 Argo CD），不小于 `1s`，每个来源在间隔的三分之一内随机延迟，做法见[技能来源](../../docs/layers/入库层.md#技能来源)；`repos` 命名空间前缀（`*` 表示全部）到可绑定仓库前缀的映射，为空时不能绑定任何仓库 |
| `grace` | — | `168h` | 垃圾回收的宽限期，删除条件见[数据层.md](../../docs/layers/数据层.md#生命周期与运维) |

`HOST`、`PORT`、`URL`、`DATABASE_URL`、`STORAGE_URL`、`ENCODER_URL` 和 `identity` 与路由服务共用 `packages/go/config` 里的同一份定义、默认值和必填检查（caarlos0/env 的 `notEmpty`）。

- `repos` 里 https 和 ssh 地址按同一个仓库处理；为什么要限制可绑定的仓库见[入库层.md](../../docs/layers/入库层.md#组织与权限)。
- 令牌必须是 issuer 签名的 JWT，不支持只能调 introspection 的不透明令牌。
- 遥测不写在配置文件里，只读 OpenTelemetry 的标准环境变量，服务名默认 `skillroute-ingest`，规则见[可观测.md](../../docs/layers/可观测.md#配置)。日志写到 stderr，在链路里时带 `trace_id`、`span_id`。

## 运行

Go 1.27.5 以上。照 `.env.example` 在本目录建 `.env`，填完整的 `DATABASE_URL` 和密钥，示例值已经指向本机的编码服务和控制台开发服务器。和其他服务一起启动用根目录的 `pnpm migrate`、`pnpm dev`（[决策 52](../../README.md#关键决策)）；单独运行时：

```bash
cd services/ingest
go build -o ingest .
./ingest migrate                    # 第一次运行和迁移有更新时：组织与权限的表、本服务的表和 River 的任务表
./ingest serve                      # 管理接口和后台任务
```

本地开发的登录用[登录服务](../../apps/login/README.md#运行)：`URL` 是控制台开发服务器的地址 `http://localhost:5180`，签发方由它推出为 `http://localhost:5180/auth`。

- 库里还没有租户时，第一个在登录页新建租户的账号成为系统管理员，这个租户成为系统租户；`serve` 启动时在日志里提示这一点，见[系统租户](../../docs/layers/组织与权限.md#系统租户)。
- 系统管理员都登录不了时，在服务器上运行 `./ingest admin <邮箱>`，把系统管理员授给这个邮箱的账号。
- 命令行和脚本用 API key：在控制台的密钥页建一把用户级密钥（`ak_usr_` 开头），作为 `Authorization: Bearer <密钥>`，或作为 `import`、`watch` 读取的环境变量 `SKILLROUTE_TOKEN`。

本地目录用命令行上传给运行中的服务：

```bash
export SKILLROUTE_TOKEN=<密钥或令牌>
./ingest import ~/skills   # 目录本身是技能，或者每个子目录是一个技能
./ingest watch ~/skills    # 上传后持续监视，文件变化时上传新快照
```

`import` 和 `watch` 先在本机做快照（拒绝软链接、硬链接和特殊文件，跳过 `.git`、`__MACOSX`、`.DS_Store`、`Thumbs.db`、`desktop.ini`），按服务端同样的上限（4096 个文件、64 MiB）打包成 zip 上传，单次请求超时 5 分钟；密钥或令牌从环境变量 `SKILLROUTE_TOKEN` 读取（必填），`--server` 指定服务地址，`--namespace`、`--channel` 指定目标，不给 `--namespace` 时传到自己的个人空间。

## 部署

- 管理接口无状态，可以开多个实例。后台任务用 River 存在 Postgres 里，各实例一起执行：新版本生成元数据，事件触发重算派生数据和向量，启动时和之后每隔 `git.interval` 定期拉取来源（webhook 让拉取提前），启动时和之后每天回收一次孤儿 blob 和版本清单，每小时执行一次组织与权限模块的维护（删除到期的授权、让过期的邀请和申请失效、建下个月的审计分区并删除超过 2 年的分区、清理事件流）。失败按退避重试；内容层缺失或损坏、编码服务拒绝写入（4xx）、来源拉取失败不重试，结果记在任务和来源上；生成元数据的任务放弃后怎么重试见[写入](../../docs/layers/入库层.md#写入)。
- 同一技能的派生数据串行，同一来源同一时间只有一次同步，`events` 的 id 顺序等于提交顺序，这些保证见[生成派生数据](../../docs/layers/入库层.md#生成派生数据)和[数据层.md](../../docs/layers/数据层.md#元数据层)。同步任务碰上正在进行的同步时延后再试；同步来源在单独的队列里执行，不占生成元数据和派生数据的 worker。
- git 来源：不配 webhook 也会定期拉取；要更快生效时在仓库设置里把 webhook 指向 `https://<入库服务>/webhooks/git`。GitHub、Gitea、Forgejo 选 `application/json`，按 `X-Hub-Signature-256` 校验；GitLab 把密钥填进 Secret token。拉取用 git 命令行：浅克隆时不取文件内容，列出绑定目录后一次取回其中的 blob，直接从对象库读取字节，不检出工作区；软链接和子模块在列目录时就拒绝；按显式列出的 blob 取回时大小过滤不生效，所以边拉取边检查已收到的数据量，超过 `git.limit` 就终止。
- 上传的 zip 最大 64 MiB，解压后和 git 绑定目录读出的文件一样不超过 4096 个、64 MiB；zip、git 和命令行跳过同一组文件（路径里任一段是 `.git`、`__MACOSX`、`.DS_Store`、`Thumbs.db` 或 `desktop.ini`）。每个技能的限制见[检查与校验](../../docs/layers/入库层.md#检查与校验)。
- 跳过的文件统一后，绑定目录里带这些文件的 git 来源在下一次完整拉取时（分支有新提交或手动同步）文件清单改变，会入库一个新版本，只发生一次；超过 4096 个文件的绑定目录同步失败，错误记在来源上。
- 迁移只由 `migrate` 命令执行（[决策 51](../../README.md#关键决策)），部署时由人运行：goose 的迁移（版本记在 `ingest_migrations`，组织与权限模块的记在 `iam_migrations`，迁移期间用 advisory lock 防止并发）和 River 的任务表。`serve` 启动时只读地核对两者，有没执行的迁移就退出，提示先执行 `migrate`。用 compose 部署时是 `docker compose run --rm --no-deps ingest migrate`，顺序见[组件与部署](../../README.md#组件与部署)。
- 镜像：在仓库根目录 `docker build -f services/ingest/Dockerfile .`。运行镜像是带 git 的 Alpine，以 nobody 运行；控制台的构建产物在 `/srv/console`。镜像的工作目录是 `/etc/skillroute`，有配置文件时挂到这里的 `config.yaml`；控制台目录已由镜像的环境变量设好。用 [docker/compose.yaml](../../docker/compose.yaml) 部署时本目录的 `.env` 是 `env_file`，容器里不同的 `HOST`、`PORT` 和地址由 compose 覆盖，见[组件与部署](../../README.md#组件与部署)；内容层是和路由服务共用的卷，挂在 `/var/lib/skillroute/content`。

## 开发

```bash
cd services/ingest
golangci-lint run ./...
sqlc generate                          # 改了迁移或查询后
go run . openapi > docs/openapi.json   # 改了接口后
```

