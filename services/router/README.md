# 路由服务

skillroute 的中心服务：路由、技能与文件读取、使用反馈、调用记录、用量统计和变更事件。技能数据只读，由入库服务写入；路由记录、反馈、调用记录和按天汇总由它自己写。MCP 是这套接口之上的适配层（见 [协议层.md](../../docs/layers/协议层.md)）：路由服务在 `/mcp` 直接提供；开发机上的 [Edge](../../clients/edge/README.md) 是单独的程序，和路由服务共用 [packages/go](../../packages/go) 里的接口数据结构（`protocol`）、MCP 适配（`adapter`）和关键词索引（`lexicon`）。设计见 [路由层.md](../../docs/layers/路由层.md) 和 [检索与模型层.md](../../docs/layers/检索与模型层.md#本地索引)。

## 依赖

| 依赖 | 用途 |
|---|---|
| Postgres | 入库服务的数据库：读技能、版本、文件、通道、启用策略、派生层和事件，读组织与权限模块的目录表（节点、成员、用户组、密钥、授权、开关）和登录服务的签名公钥；写路由记录、反馈、调用记录和按天汇总 |
| 内容层 | 和入库服务同一个存储（本地目录或 S3 协议的对象存储），读技能文件 |
| 编码服务 | 向量召回 `/search`、残差相似度 `/similarity`；不配置时只用关键词召回 |
| 重排模型 | `/rerank` 格式的 HTTP 接口，如硅基流动、Jina、Cohere、自部署的 vLLM；不配置时按召回排名决策 |
| 登录服务 | 签发令牌的授权服务器（[apps/login](../../apps/login/README.md)，或接入的统一登录服务）：令牌用库里的签名公钥在本地验签，资源元数据指向它；不调用它 |
| OpenTelemetry 后端 | 可选：Collector 或兼容 OTLP 的后端（如 Langfuse），接收链路、指标和日志，见[可观测.md](../../docs/layers/可观测.md) |

主要的库：huma（路由和 OpenAPI）、golang.org/x/text（按 `Accept-Language` 协商语言、按语言格式化错误信息）、pgx、sqlc、goose、golang-lru（重排分、清单和启用策略的缓存）、caarlos0/env 和 godotenv（配置）、cobra、OpenTelemetry（otelhttp、otelpgx、otelslog、autoexport）。共享代码在 [packages/go](../../packages/go)：`iam`（组织与权限模块：认令牌和 API key、can 和 scope、开关、审计写入，见[组织与权限.md](../../docs/layers/组织与权限.md)）、`policy`（skillroute 的权限声明、可见性判断 `Visible` 和启用策略 `Decide`、`Filter`）、`protocol`（和 Edge 共用的接口数据结构）、`adapter`（MCP 适配，用 MCP 官方 Go SDK `github.com/modelcontextprotocol/go-sdk` v1.9.0）、`lexicon`（本地索引：modernc.org/sqlite 的 FTS5，不需要 cgo；gse 中文分词）、`rest`（huma 的接入：响应用 encoding/json/v2 确定性编码、错误本地化）、`problem`（RFC 9457 错误和其他服务错误响应的解码）、`locale`（可翻译的错误和语言协商）、`skill`、`content`、`encoder`（编码服务客户端，oapi-codegen v2.9.0 从编码服务契约生成）、`disk`（原子写文件）、`postgres`、`config`（配置文件和与入库服务共用的配置项）、`telemetry`（遥测的初始化和模型调用的 span）。

## 代码结构

遵循仓库的[服务目录结构](../../AGENTS.md#服务与客户端程序)：

```
main.go                      命令行：serve、migrate、openapi、eval、labels
internal/
├── api/                     HTTP 接口的登记和处理函数；认证用 iam 模块，宿主标识取 User-Agent；/mcp 挂 packages/go/adapter 的 MCP 适配；locales/ 是本服务错误信息的语言包，共用的文案在 packages/go/rest/locales/
├── models/                  本服务独有的请求与响应（调用记录、用量、统计、评测、请求体包装）；和 Edge 共用的在 packages/go/protocol
├── services/                应用服务：调用方的可用范围（可见性、拒绝规则、启用策略、编码服务的过滤条件）、路由（召回、重排、决策、写路由记录、同步本地索引）、技能与文件读取、调用记录（队列、按分钟合并、批量写入、查询和导出）、统计与用量、评测
├── domain/                  规范化和显式引用、RRF 融合、校准、代价决策、多技能选择、依赖排序、重排文档和依据、调用记录的合并
├── schemas/                 表和查询，由 sqlc 从组织与权限模块、入库服务和本服务的 migrations/、本服务的 queries/ 生成
├── repositories/            数据库读写；迁移和启动时的核对
├── clients/                 重排模型
├── tasks/                   按事件同步本地索引；每小时汇总运行记录并清理过期的记录
└── app/                     配置文件、组装、启动
migrations/                  goose 迁移：traces、trace_candidates、outcomes、calls、facts（视图）、usage、rivals、summaries、evals
queries/                     sqlc 的查询
docs/openapi.json            接口契约，从代码生成
```

## 接口

契约见 [docs/openapi.json](docs/openapi.json)；合并后的接口文档在控制台的 `/docs`。

| 接口 | 作用 |
|---|---|
| `GET /health` | 数据库、技能库版本、本地索引里的技能数 |
| `POST /traces` | 路由一次任务请求并写入路由记录和调用记录；`dry_run=true` 只返回结果，用于调试和回放 |
| `POST /outcomes` | 记录推荐的技能是否用了、有没有帮助；trace 不是调用方本人的、超过 `retention` 或签名不对时 404 |
| `GET /skills` | 调用方可见、对他开着、标记为 listed 的已发布技能的清单，按 URI 分页 |
| `GET /skills/{skill}` | 技能的文件清单和原样的 frontmatter；不传 `version` 时取 stable |
| `GET /files/{file}` | 按文件 URI 读取原始字节，带 ETag 和 Cache-Control |
| `GET /events` | 调用方可见的技能的变更事件（含删除和移动，移动带旧 URI），以及本租户启用策略的变化，按 id 增量读取 |
| `GET /commands` | 调用方可见的技能在 scripts.yaml 里声明的全部命令，Edge 据此探测本机有哪些命令 |
| `POST /calls` | Edge 回传用本机缓存答复的调用，调用方取自令牌 |
| `GET /calls`、`GET /calls/facets`、`GET /calls/export` | 调用记录：翻页或按编号增量拉取、各值的计数和直方图、导出 CSV 或 JSON（记审计 `skills.calls.export`），要 `skills.calls.read` |
| `GET /stats?namespace=` | 近 30 天调用方可见的技能的推荐、加载和反馈次数（要 `skills.stats.read`），以及依赖、后继、近似重复、互相抢推荐的技能对 |
| `GET /usage` | 用量统计：一段时间的合计、上一个同长周期、按天或按周的趋势，按技能、宿主、用户组或成员分组，要 `skills.stats.read` |
| `GET /evals`、`GET /evals/{id}` | 评测运行的指标、混淆矩阵、可靠性曲线、门禁结论和拟合的校准参数，要平台上的 `skills.evals.read` |
| `POST /mcp` | MCP（Streamable HTTP，无状态，JSON 响应），工具和方法见[协议层.md](../../docs/layers/协议层.md) |
| `GET /.well-known/oauth-protected-resource`、`…/mcp` | RFC 9728 资源元数据：令牌由哪个授权服务器签发；`/mcp` 是单独的受保护资源，网关上的地址按 RFC 9728 插在路径前，是 `/.well-known/oauth-protected-resource/router/mcp` |

- 除 `/health` 和资源元数据外都要 `Authorization: Bearer`：登录服务签发的令牌，或 API key（`ak_sys_`、`ak_tnt_`、`ak_usr_`）。没带或无效时返回 401，`WWW-Authenticate` 里的 `resource_metadata` 指向资源元数据，无效时另带 `error="invalid_token"`；令牌的 OAuth scope 不含所需的权限、客户端不在 `iam.clients` 里或密钥没有这项权限时返回 403，本人有这项权限时带 `error="insufficient_scope"` 和需要的 scope；`/mcp` 在进入 MCP 之前就按 `skills.skills.read` 判断，401 和 403 的 `resource_metadata` 指向 `/mcp` 自己的资源元数据。
- 令牌的 `aud` 必须写明路由服务：包含 `IDENTITY_AUDIENCE`（控制台的令牌），或等于路由服务的受保护资源地址 `<URL>`、`<URL>/mcp`（Edge 和 MCP 宿主按 RFC 8707 用 `resource` 请求令牌）。
- 看不到、被拒绝规则挡住、对调用方关着的技能和不存在的一样返回 404，撤回的版本一律 404；在 MCP 里对应 -32602。改名或移动前的旧 URI 按别名解析到同一个技能。
- 宿主标识取 `User-Agent` 的第一个产品名，MCP 请求取 `_meta` 里的 clientInfo，只记进调用记录作参考。

## 配置

配置的读法和入库服务相同（[决策 50](../../README.md#关键决策)）：地址、密钥和模型是环境变量，启动时读当前目录的 `.env`（不入库，照 `.env.example` 建，里面是本机开发的示例值），必填的变量缺了时一次列出全部，进程退出；路由参数这类不随环境变的结构写在配置文件里（默认当前目录的 `config.yaml`，`--config` 指定其他文件），没有这个文件时取默认值，写错的字段名会报错；环境变量设成空值等于没设。

| 字段 | 环境变量 | 默认值 | 说明 |
|---|---|---|---|
| — | `HOST`、`PORT` | 无，必填 | 监听地址，本机开发是 `127.0.0.1`、`8300`，compose 里是 `0.0.0.0`、`8300` |
| — | `URL` | `http://<HOST>:<PORT>` | 对外地址，写进资源元数据和 401 的 `resource_metadata`；`<URL>` 和 `<URL>/mcp` 也是令牌 `aud` 可以写的受保护资源地址。部署在网关后面时写网关上的地址，带 `/router` 前缀，和 Edge 登录时的 `resource` 一致；本机开发是 `http://localhost:5180/router` |
| — | `DATABASE_URL` | 无，必填 | 入库服务用的 Postgres 的完整地址，带用户名和密码，写法同[入库服务](../ingest/README.md#配置) |
| — | `STORAGE_URL` | 无，必填 | 内容层的 [gocloud.dev 地址](https://gocloud.dev/howto/blob/)，和入库服务的 `STORAGE_URL` 指向同一处：`file://` 本地目录，或 `s3://` S3 协议的对象存储，凭据用 `AWS_ACCESS_KEY_ID` 等标准环境变量 |
| — | `ENCODER_URL` | 空 | 编码服务地址；不填时只用关键词召回 |
| — | `IDENTITY_ISSUER`、`IDENTITY_AUDIENCE` | 见说明 | 签发令牌的授权服务器和控制台令牌的受众，和入库服务相同：签发方默认是 `URL` 的源加 `/auth`，受众默认是 `URL` 的源；令牌按[接口](#接口)里的规则校验 `aud` |
| — | `SECRET_KEY` | 无，必填 | 给 trace（路由记录的句柄）算 HMAC 的密钥，各实例相同，用足够长的随机串，如 `openssl rand -base64 32` 的输出；换掉后已发出的 trace 全部失效（[决策 62](../../README.md#关键决策)） |
| `retention` | — | `720h` | 路由记录和反馈的保留期，不少于 `24h`；调用记录的保留天数是各租户的开关 `skills.calls`，按天汇总长期保留 |
| `redact` | — | 空 | 对隐私敏感的租户（slug）：这些租户的调用方的请求只存关键词，原文换成 sha256 |
| `recall`、`rerank`、`calibration`、`cost`、`select`、`prior` | `RERANK_URL`、`RERANK_MODEL`、`RERANK_API_KEY` | 见[路由层.md](../../docs/layers/路由层.md#配置) | 路由参数、重排模型和单技能先验修正；没写的项取默认值。重排模型的接口地址、模型名和 API key 只从三个环境变量读 |

`HOST`、`PORT`、`URL`、`DATABASE_URL`、`STORAGE_URL`、`ENCODER_URL` 和 `IDENTITY_*` 与入库服务共用 `packages/go/config` 里的同一份定义、默认值和必填检查（caarlos0/env 的 `notEmpty`）。

遥测不写在配置文件里，只读 OpenTelemetry 的标准环境变量，服务名默认 `skillroute-router`，规则见[可观测.md](../../docs/layers/可观测.md#配置)。日志写到 stderr，在链路里时带 `trace_id`、`span_id`。

## 运行

Go 1.27.5 以上。先执行入库服务的 `migrate`（它同时迁移组织与权限模块的表），再执行本服务的 `migrate`：本服务的查询读这两部分的表，`facts` 视图引用本服务自己的表。照 `.env.example` 在本目录建 `.env`，填完整的 `DATABASE_URL` 和密钥；和其他服务一起启动用根目录的 `pnpm migrate`、`pnpm dev`（[决策 52](../../README.md#关键决策)）。本地开发和入库服务用同一个登录服务：示例的 `URL` 是 `http://localhost:5180/router`，签发方和受众由它推出。

```bash
cd services/router
go build -o router .
./router migrate     # 第一次运行和迁移有更新时，在入库服务的 migrate 之后
./router serve
```

评测（数据格式、指标和门禁见[路由层.md](../../docs/layers/路由层.md#评测与门禁)）：

```bash
./router eval --tasks evals/core/tasks.jsonl --relevance evals/core/relevance.json   # 评测集名称默认取目录名 core
```

结果写进运行记录并输出到 stdout；门禁不通过时退出码非 0。`./router labels --days 30 --out labels` 把线上标签导出成同样的格式（目录权限 0750，文件 0600），人工复核后补进评测集。

Web Agent 等没有本地环境的宿主直接连 `https://<url>/mcp`，按 MCP 的授权流程从资源元数据找到登录服务，或在请求头里配本人的用户级 API key；开发机上的宿主经 Edge 接入，见 [clients/edge](../../clients/edge/README.md)。

## 部署

- 本服务的表只由 `migrate` 命令迁移（[决策 51](../../README.md#关键决策)），部署时由人运行，排在入库服务的 `migrate` 之后；版本记在 `router_migrations`，和入库服务的迁移互不干扰，迁移期间用 advisory lock 防止并发。用 compose 部署时是 `docker compose run --rm --no-deps router migrate`。
- `serve` 启动时只读地核对本服务的迁移，有没执行的就退出，提示先执行 `migrate`；再加载目录（节点树常驻内存，按 `LISTEN` 收到的目录变更刷新），从派生层建本地索引，之后每 2 秒按事件增量更新。索引在临时目录里，每次启动重建，建完才开始接受请求。
- 实例之间不共享状态，可以开多个实例放在负载均衡后面；`/mcp` 是无状态的 Streamable HTTP，不需要会话粘滞。
- 路由记录异步写入，队列满时丢弃并记日志。调用记录进每个实例的有界队列（1 万条），每秒或攒满 500 行批量插入，同一分钟里同样的调用合并成一行；队列满时丢弃，计入指标 `skillroute.calls.dropped`，下一批按租户补一条 `gap` 行。退出时先写完两个队列。
- 每小时汇总一次运行记录（重算最近两天），删除超过 `retention` 的路由记录和反馈、超过各租户开关 `skills.calls` 天数的调用记录；多实例之间用 advisory lock，同一时间只有一个实例在做。
- 镜像：在仓库根目录 `docker build -f services/router/Dockerfile .`，运行镜像是 distroless 的 static，以 nonroot 运行，工作目录是 `/etc/skillroute`，有配置文件时挂到这里的 `config.yaml`。用 [docker/compose.yaml](../../docker/compose.yaml) 部署时本目录的 `.env` 是 `env_file`，`URL` 是 compose 的 `URL` 加 `/router`，`HOST`、`PORT` 和其余容器里不同的地址由 compose 覆盖，见[组件与部署](../../README.md#组件与部署)；内容层的卷只读挂载。

## 开发

```bash
cd services/router
golangci-lint run ./...
sqlc generate && sqlc diff             # 改了查询，或组织与权限模块、入库服务、本服务的迁移后
go run . openapi > docs/openapi.json   # 改了接口后，再在仓库根目录运行 pnpm generate，并在 clients/edge 运行 go generate ./...
```
