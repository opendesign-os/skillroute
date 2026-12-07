# 路由服务

skillroute 的中心服务：路由、技能与文件读取、使用反馈、变更事件。技能数据只读，由入库服务写入；路由记录和反馈由它自己写。MCP 是这套接口之上的适配层（见 [协议层.md](../../docs/layers/协议层.md)）：路由服务在 `/mcp` 直接提供，开发机上的 Edge 是同一个二进制的另一种角色（`router edge`，见 [边缘层.md](../../docs/layers/边缘层.md)）。设计见 [路由层.md](../../docs/layers/路由层.md) 和 [检索与模型层.md](../../docs/layers/检索与模型层.md#本地索引)。

## 依赖

| 依赖 | 用途 |
|---|---|
| Postgres | 入库服务的数据库：读技能、版本、文件、通道、授权、派生层和事件；写路由记录和反馈 |
| 内容层 | 和入库服务同一个存储（本地目录或 S3 协议的对象存储），读技能文件 |
| 编码服务 | 向量召回 `/search`、残差相似度 `/similarity`；不配置时只用关键词召回 |
| 重排模型 | `/rerank` 格式的 HTTP 接口，如硅基流动、Jina、Cohere、自部署的 vLLM；不配置时按召回排名决策 |
| 身份提供方 | 校验 Bearer 令牌，把分组映射成组织、团队和角色；Edge 登录时也用它。本地开发用测试身份提供方 |

主要的库：huma（路由和 OpenAPI）、MCP 官方 Go SDK（`github.com/modelcontextprotocol/go-sdk` v1.9.0）、pgx、sqlc、goose、gse（中文分词）、modernc.org/sqlite（FTS5 本地索引，不需要 cgo）、golang-lru（重排分缓存）、cobra；Edge 另用 golang.org/x/oauth2（登录）、go-keyring（系统钥匙串）、cli/browser（打开登录页）。和入库服务共用的代码在 [libs/go](../../libs/go)。

## 代码结构

遵循仓库的[服务目录结构](../../AGENTS.md#服务目录结构)：

```
main.go                      命令行：serve、openapi、eval、labels、edge、login、logout、hook prompt、install、uninstall、doctor
internal/
├── api/                     HTTP 接口的登记和处理函数；MCP 适配层（工具、Skills 扩展、资源、斜杠命令），路由服务和 Edge 共用；Claude Code 的 hook；认证和错误格式用 libs/go 的 access、rest
├── models/                  HTTP 接口和 MCP 的请求与响应
├── services/                应用服务：路由（召回、重排、决策、写路由记录、同步本地索引）、技能与文件读取、变更事件；Edge（补上下文、缓存读取、离线降级、清理撤回的版本）
├── domain/                  规范化和显式引用、RRF 融合、校准、代价决策、多技能选择、依赖排序、重排文档和依据；目录子项、来源标注、斜杠命令名、项目规则
├── schemas/                 表和查询，由 sqlc 从入库服务和本服务的 migrations/、本服务的 queries/ 生成
├── repositories/            数据库读写；本地索引（SQLite FTS5 + gse 分词）；Edge 的本机缓存和系统钥匙串
├── clients/                 重排模型；Edge 用的路由服务客户端、身份提供方登录、本机系统（操作系统、命令、项目规则）
├── tasks/                   按事件同步本地索引
└── app/                     配置文件、组装、启动；Edge 的配置和凭据
migrations/                  goose 迁移：traces、trace_candidates、outcomes、usage、rivals、evals
queries/                     sqlc 的查询
docs/openapi.json            接口契约，从代码生成
```

## 接口

契约见 [docs/openapi.json](docs/openapi.json)；服务运行时可在 `/docs` 在线调试。

| 接口 | 作用 |
|---|---|
| `GET /health` | 数据库、技能库版本、本地索引里的技能数 |
| `POST /traces` | 路由一次任务请求并写入路由记录；`dry_run=true` 只返回结果，用于调试和回放 |
| `POST /outcomes` | 记录推荐的技能是否用了、有没有帮助 |
| `GET /skills` | 调用方可见、标记为 listed 的已发布技能，按 URI 分页 |
| `GET /skills/{skill}` | 技能的文件清单和原样的 frontmatter；不传 `version` 时取 stable |
| `GET /files/{file}` | 按文件 URI 读取原始字节，带 ETag 和 Cache-Control |
| `GET /events` | 调用方可见的技能的变更事件，按 id 增量读取 |
| `GET /commands` | 调用方可见的技能在 scripts.yaml 里声明的全部命令，Edge 据此探测本机有哪些命令 |
| `GET /evals`、`GET /evals/{id}` | 评测运行的指标、混淆矩阵、可靠性曲线、门禁结论和拟合的校准参数（admin:*） |
| `GET /stats?namespace=` | 近 30 天调用方可见的技能的推荐、加载和反馈次数，以及依赖、后继、近似重复、互相抢推荐的技能对 |
| `POST /mcp` | MCP（Streamable HTTP，无状态，JSON 响应），工具和方法见[协议层.md](../../docs/layers/协议层.md) |
| `GET /.well-known/oauth-protected-resource`、`…/mcp` | RFC 9728 资源元数据：令牌由哪个身份提供方签发 |

- 除 `/health` 和资源元数据外都需要身份提供方签发的 Bearer 令牌；没带或无效时返回 401，`WWW-Authenticate` 里的 `resource_metadata` 指向资源元数据。
- 看不到的技能和不存在的一样返回 404，撤回的版本一律 404；在 MCP 里对应 -32602。

## 配置

配置文件默认是当前目录的 `router.yaml`（`--config` 指定其他文件），写错的字段名会报错。文件里有数据库地址和 API key，部署时按密钥文件挂载。

```yaml
url: https://skills.example.com
database: postgres://router:…@postgres:5432/skillroute
storage: s3://skillroute-content?region=cn-north-1
encoder: http://encoder:8100
identity:
  issuer: https://login.example.com
  audience: skillroute
  roles:
    acme-staff: [org:acme]
rerank:
  url: https://api.siliconflow.cn/v1/rerank
  model: SkillRouter-Reranker-0.6B
  key: sk-…
```

| 字段 | 默认值 | 说明 |
|---|---|---|
| `listen` | `127.0.0.1:8300` | 监听地址 |
| `url` | `http://<listen>` | 对外地址，写进资源元数据和 401 的 `resource_metadata`；部署在网关后面时必须填 |
| `database` | 无，必填 | 入库服务用的 Postgres 地址；数据库密码可以不写进地址，改用 libpq 约定的 `PGPASSWORD` |
| `storage` | 无，必填 | 内容层的 [gocloud.dev 地址](https://gocloud.dev/howto/blob/)，和入库服务的 `storage` 指向同一处：`file://` 本地目录，或 `s3://` S3 协议的对象存储，凭据用 `AWS_ACCESS_KEY_ID` 等标准环境变量 |
| `encoder` | 空 | 编码服务地址；不填时只用关键词召回 |
| `identity` | 无，必填 | 身份提供方，字段和入库服务的 `identity` 相同 |
| `retention` | `720h` | 路由记录和反馈的保留期，不少于 `24h`；按天汇总的统计长期保留 |
| `redact` | 空 | 对隐私敏感的组织：这些组织成员的请求只存关键词，原文换成 sha256 |
| `recall`、`rerank`、`calibration`、`cost`、`select`、`prior` | 见[路由层.md](../../docs/layers/路由层.md#配置) | 路由参数、重排模型和单技能先验修正；没写的项取默认值 |

## 运行

Go 1.26.10 以上。入库服务要先启动过一次，完成数据库迁移。本地开发和入库服务用同一个测试身份提供方，`identity` 的写法和取令牌的方法见[入库服务的运行](../ingest/README.md#运行)。

```bash
cd apps/router
go build -o router .
./router serve
```

评测（数据格式、指标和门禁见[路由层.md](../../docs/layers/路由层.md#评测与门禁)）：

```bash
./router eval --tasks evals/core/tasks.jsonl --relevance evals/core/relevance.json   # 评测集名称默认取目录名 core
```

结果写进运行记录并输出到 stdout；门禁不通过时退出码非 0。`./router labels --days 30 --out labels` 把线上标签导出成同样的格式，人工复核后补进评测集。

Web Agent 等没有本地环境的宿主直接连 `https://<url>/mcp`，按 MCP 的授权流程从资源元数据找到身份提供方。

### Edge

开发机上的宿主用 stdio 连 Edge。Edge 的配置文件默认在用户配置目录下的 `skillroute/edge.yaml`（Linux 是 `~/.config/skillroute/edge.yaml`，`--config` 指定其他文件）：

```yaml
server: https://skills.example.com
client: skillroute-edge
```

| 字段 | 默认值 | 说明 |
|---|---|---|
| `server` | 无，必填 | 路由服务的地址 |
| `client` | 空，登录时必填 | 在身份提供方登记的公共客户端 ID，回调地址允许 `http://127.0.0.1` 的任意端口 |
| `scopes` | `[openid, offline_access]` | 登录时申请的 scope；`offline_access` 换来 refresh token，令牌过期后自动续期 |
| `cache` | 用户缓存目录下的 `skillroute` | 技能文件的本机缓存，Linux 是 `~/.cache/skillroute` |
| `timeout` | `2s` | hook 的超时，超时就不输出 |
| `interactive` | `true` | 能否反问用户；批处理、CI 里设为 `false` |

```bash
./router login     # 打开浏览器登录身份提供方，凭据存进系统钥匙串
./router logout    # 删除钥匙串里的凭据
```

批处理和 CI 没法打开浏览器，把令牌放进环境变量 `SKILLROUTE_TOKEN`，Edge 优先用它。

在宿主里登记 Edge（宿主清单在 `internal/clients/hosts/`）：

```bash
./router install            # 登记到本机找得到的宿主：claude-code、codex、cursor、gemini；Claude Code 一并登记 hook
./router install cursor     # 只登记到指定的宿主
./router uninstall          # 移除
./router doctor             # 检查配置、凭据、路由服务、令牌，实际启动 Edge，并检查各宿主的登记
```

手动登记时，宿主的 MCP 配置写 `{"command": "<router 的路径>", "args": ["edge"]}`。

Edge 在项目目录（Claude Code 给的 `CLAUDE_PROJECT_DIR`，否则是工作目录）及其上级目录里找 `.skills/rules.yaml`，格式见[边缘层.md](../../docs/layers/边缘层.md#上下文信号)。

Claude Code 提交 prompt 时推送路由结果，`router install` 会在 `~/.claude/settings.json` 里登记 hook：

```json
{"hooks": {"UserPromptSubmit": [{"hooks": [{"type": "command", "command": "\"<router 的路径>\" hook prompt", "timeout": 5}]}]}}
```

## 部署

- 启动时迁移路由服务自己的表（版本记在 `router_migrations`，和入库服务的迁移互不干扰，迁移期间用 advisory lock 防止并发），再从派生层建本地索引，之后每 2 秒按事件增量更新。索引在临时目录里，每次启动重建，建完才开始接受请求。
- 实例之间不共享状态，可以开多个实例放在负载均衡后面；`/mcp` 是无状态的 Streamable HTTP，不需要会话粘滞。
- 路由记录异步写入，队列满时丢弃并记日志，不影响路由响应；退出时先写完队列里的记录。
- 每小时汇总一次运行记录并清理过期的记录；多实例之间用 advisory lock，同一时间只有一个实例在做。
- Edge 是同一个二进制，分发到开发机后由宿主按需启动，不常驻。

## 开发

```bash
cd apps/router
go test ./...                          # 设置 TEST_DATABASE_URL 时连同数据库测试一起跑
golangci-lint run ./...
sqlc generate                          # 改了查询，或入库服务、本服务的迁移后
go run . openapi > docs/openapi.json   # 改了接口后，再在仓库根目录运行 pnpm generate
```

数据库测试先在 `TEST_DATABASE_URL` 指向的库上执行入库服务和路由服务的迁移，每个测试在事务里执行，结束时回滚。MCP 适配层用 SDK 的内存传输测试，Edge 用模拟的路由服务测试。
