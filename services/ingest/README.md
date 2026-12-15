# 入库服务

skillroute 里技能数据唯一的写入方：从 git 仓库和 zip 上传接收技能，检查与校验后写入内容层和元数据层，合并作者声明、规则推断和模型生成的领域、标签、依赖和扩展问法，经审核发布后移动通道，并维护派生层和编码服务里的向量。路由服务只读这些数据，按 `events` 增量更新。设计（技能目录、检查规则、元数据合并、审核与发布）见 [入库层.md](../../docs/layers/入库层.md)，表结构见 [数据层.md](../../docs/layers/数据层.md)。

## 依赖

| 依赖 | 用途 |
|---|---|
| Postgres | 元数据层、派生层和后台任务队列 |
| 内容存储 | 内容层：本地目录或 S3 协议的对象存储 |
| 身份提供方 | 校验 OIDC 令牌（JWT），按配置把分组映射成组织、团队、管理员和平台审核员；本地开发用测试身份提供方，见[运行](#运行) |
| 编码服务 | 送审前查近似重复，发布后写入、更新、删除向量；契约见 [encoder/docs/openapi.json](../encoder/docs/openapi.json) |
| 模型 | OpenAI 格式的 Chat Completions，一次生成领域、标签、依赖和扩展问法 |
| git | 读取 git 来源（2.29 以上，建议 2.44 以上） |

主要的库：huma（路由和 OpenAPI）、pgx、sqlc（由 SQL 生成表结构和查询）、goose（迁移）、River（后台任务）、gocloud.dev/blob（内容存储）、openai-go、goldmark（摘录）、jsonschema（scripts.yaml 校验）、go-oidc、fsnotify、cobra。和路由服务共用的代码在 [packages/go](../../packages/go)：接口约定（`rest`）、调用方与权限和身份提供方（`access`）、技能 URI、文件摘要和 frontmatter（`skill`）、内容层（`content`）、编码服务客户端（`encoder`）、数据库连接和迁移（`postgres`）、配置文件（`config`）。

## 代码结构

遵循仓库的[服务目录结构](../../AGENTS.md#服务与客户端程序)：

```
main.go                      命令行：serve、import、watch、openapi
internal/
├── api/                     登记接口和处理函数；认证和错误格式用 packages/go 的 access、rest
├── models/                  接口的请求与响应
├── services/                应用服务：浏览、入库、元数据、审核、发布、来源、命名空间、派生数据
├── domain/                  路径规则、SKILL.md 和 scripts.yaml 校验、技能包检查、zip 来源适配器、扫描、摘录、元数据合并、事件、后台任务的参数
├── schemas/                 表和查询，由 sqlc 从 migrations/ 和 queries/ 生成
├── repositories/            事务、加锁、事件和后台任务入队（含入队选项）；迁移；从内容层读出技能内容
├── clients/                 模型的客户端、git 来源适配器、webhook；import 和 watch 读取、监视的本地目录
├── tasks/                   River 队列和后台任务：生成元数据、派生数据、同步来源、垃圾回收
└── app/                     配置文件、组装、启动
migrations/                  goose 迁移
queries/                     sqlc 的查询
docs/openapi.json            接口契约，从代码生成
```

## 接口

契约见 [docs/openapi.json](docs/openapi.json)；服务运行时可在 `/docs` 在线调试。

| 接口 | 权限 | 作用 |
|---|---|---|
| `GET /health` | 无 | 数据库状态 |
| `GET /caller` | 登录 | 当前调用方：用户、组织、团队、admin 前缀和是否平台审核员；控制台据此决定显示哪些入口 |
| `POST /uploads?namespace=&channel=` | 命名空间 write | 上传 zip 入库；`namespace` 默认是调用方自己的命名空间 |
| `GET /skills` | 登录 | 浏览可见的技能：按命名空间、领域、标签、关键词筛选，按 URI 分页 |
| `GET /skills/{skill}` | read | 技能详情：通道、人工修正、改名指向、调用方的角色 |
| `PATCH /skills/{skill}` | admin | 停用、是否列出、改名指向 |
| `GET /skills/{skill}/events` | write | 变更历史，按时间倒序分页 |
| `GET /events` | 登录 | 调用方可见范围内的变更，按时间倒序分页：可见技能的变更，以及调用方能看到的命名空间上的授权、审核策略和来源绑定 |
| `PUT /skills/{skill}/visibility` | admin | 修改可见性；设为 public 由 admin 发起请求 |
| `POST /skills/{skill}/reviews` | 平台审核员 | 审批设为 public 的请求；通过时列出审核过的已发布版本，各通道指向的版本都要在里面 |
| `GET /skills/{skill}/versions` | read | 版本列表；未审核、被拒和撤回的版本只对 write 可见 |
| `GET /skills/{skill}/versions/{version}` | read | 版本详情：frontmatter、文件清单、元数据、生效值、需要复核的修正、审核记录 |
| `PATCH /skills/{skill}/versions/{version}` | write / admin | 下架（yanked，write）或撤回（revoked，admin） |
| `DELETE /skills/{skill}/versions/{version}` | write | 删除 draft 或 rejected 版本 |
| `POST /skills/{skill}/versions/{version}/reviews` | admin / 平台审核员 | 审批版本：public 技能由平台审核员，其他由命名空间 admin；public 技能还没经平台审核的已发布版本也在这里补审 |
| `PUT /skills/{skill}/channels/{channel}` | write | 把通道指向已发布的版本：发布、回滚 |
| `DELETE /skills/{skill}/channels/{channel}` | write | 删除通道 |
| `PUT /skills/{skill}/overrides/{field}` | write | 修正 domain、tags、requires 或 questions |
| `DELETE /skills/{skill}/overrides/{field}` | write | 取消修正 |
| `GET /reviews` | 登录 | 等待调用方审批的版本和 public 请求：版本号、扫描结论、提交人和提交时间 |
| `GET /sources` | 登录 | 调用方有 write 的来源绑定及最近一次同步的结果，可按命名空间前缀筛选 |
| `POST /sources` | 命名空间 write | 绑定来源：`kind` 是来源类型（git），`location` 是位置（repo、ref、path） |
| `DELETE /sources/{id}` | write | 解除绑定，已入库的版本保留 |
| `POST /sources/{id}/sync` | write | 立即同步；来源正在同步时返回 409 |
| `POST /webhooks/git` | 签名 | git push webhook |
| `GET /namespaces` | 登录 | 调用方有 write 或 admin 的命名空间：角色、技能数、授权数、生效的审核策略；平台管理员看到全部 |
| `GET /namespaces/{namespace}/grants` | admin | 前缀上、上级和下级的授权 |
| `PUT /namespaces/{namespace}/grants/{principal}` | admin | 授权 read、write 或 admin |
| `DELETE /namespaces/{namespace}/grants/{principal}` | admin | 收回授权 |
| `GET /namespaces/{namespace}/policy` | write | 生效的审核策略 |
| `PUT /namespaces/{namespace}/policy` | admin | 设置审核策略 |
| `POST /rebuild` | admin:* | 按元数据和内容层重建全部派生数据和向量 |

- 路径参数 `{skill}`、`{namespace}`、`{principal}` 都整体 URL 编码，见[接口约定](../../AGENTS.md#接口)。
- 除 `/health` 和 `/webhooks/git` 外都要带 `Authorization: Bearer <令牌>`。看不到的技能一律返回 404。
- 入参校验、错误格式和措辞见[接口约定](../../AGENTS.md#接口)，每个接口可能返回的状态码见契约：无权限 403，状态冲突 409，git 或存储等外部系统失败 502。

## 配置

配置文件默认是当前目录的 `ingest.yaml`（`--config` 指定其他文件），写错的字段名会报错。文件里有 webhook 密钥和 API key，部署时按密钥文件挂载；数据库密码可以不写进地址，改用 libpq 约定的 `PGPASSWORD`。

```yaml
listen: 0.0.0.0:8200
database: postgres://ingest@postgres:5432/skills
storage: s3://skills?endpoint=http://minio:9000&region=us-east-1&use_path_style=true
encoder: http://encoder:8100
annotate:
  url: https://dashscope.aliyuncs.com/compatible-mode/v1
  model: qwen-plus
  key: sk-…
webhook: <随机生成的密钥>
identity:
  issuer: https://login.example.com
  audience: skillroute
  roles:
    acme-staff: [org:acme]
    acme-billing: [team:acme/billing]
    acme-admins: [admin:acme]
    operators: ["admin:*"]
    platform-review: [reviewer]
git:
  repos:
    acme: [https://github.com/acme]
    "*": [https://github.com/public-skills]
```

| 字段 | 默认值 | 说明 |
|---|---|---|
| `listen` | `127.0.0.1:8200` | 监听地址 |
| `database` | 无，必填 | Postgres 地址 |
| `storage` | 无，必填 | 内容层的 [gocloud.dev 地址](https://gocloud.dev/howto/blob/)：本地目录写作 `file:///<目录>?create_dir=true&no_tmp_dir=true&metadata=skip`，或 `s3://` S3 协议的对象存储，凭据用 `AWS_ACCESS_KEY_ID` 等标准环境变量 |
| `encoder` | 空 | 编码服务地址；为空时不查重、不写向量 |
| `annotate` | 空 | 生成元数据的模型，接口和 OpenAI 的 chat completions 兼容，要支持 JSON 模式：`url` 接口地址（如 `https://api.openai.com/v1`，填 `model` 时必填），`model` 模型名，`key` API key。不填 `model` 时只用作者声明和规则推断，没有扩展问法 |
| `domains` | 见说明 | 平台维护的领域列表，默认为 `development`、`data`、`documents`、`devops`、`security`、`design`、`product`、`business`、`finance`、`research`、`education`、`productivity`、`other` |
| `identity` | 无，必填 | 身份提供方：`issuer` 必填；`user`、`groups` 是用户名和分组所在的 claim，默认 `preferred_username`、`groups`；`roles` 把分组映射成 `org:<组织>`、`team:<组织>/<团队>`、`admin:<命名空间前缀>`（`admin:*` 管理全部）或 `reviewer` |
| `webhook` | 空 | git webhook 密钥；为空时 webhook 返回 503 |
| `console` | 空 | 管理控制台构建产物的目录（`apps/web/dist`）；为空时不托管。页面和管理接口路径相同时按 `Accept` 区分，规则见[展示层.md](../../docs/layers/展示层.md#技术与部署) |
| `git` | 见说明 | `protocols` 允许的传输协议，默认 `https`、`ssh`；`timeout` 单次拉取超时，默认 `5m`；`limit` 单次拉取的数据上限，单位字节，默认 268435456（256 MiB）；`repos` 命名空间前缀（`*` 表示全部）到可绑定仓库前缀的映射，为空时不能绑定任何仓库 |
| `grace` | `168h` | 垃圾回收的宽限期，删除条件见[数据层.md](../../docs/layers/数据层.md#生命周期与运维) |

- `repos` 里 https 和 ssh 地址按同一个仓库处理；为什么要限制可绑定的仓库见[入库层.md](../../docs/layers/入库层.md#组织与权限)。
- 令牌必须是 issuer 签名的 JWT，不支持只能调 introspection 的不透明令牌。

## 运行

Go 1.26.10 以上。

```bash
cd services/ingest
go build -o ingest .
./ingest serve                      # 管理接口和后台任务
```

本地开发用测试身份提供方代替正式的身份提供方，如 [mock-oauth2-server](https://github.com/navikt/mock-oauth2-server)（7.0.2，2026-12-06 查阅并实测）：`requestMappings` 按令牌请求里的 client_id 给令牌加上用户名和分组，对 client_credentials 和授权码模式都生效。下面的配置让 client_id 为 `admin` 的令牌带 `platform` 分组，其余 client_id 是只有自己命名空间的普通用户；控制台（client_id `console`）登录时不出登录页，直接以 `admin` 登录（`interactiveLogin` 为 false）。7.x 要显式选 `NettyWrapper`，否则用的是把每个请求都留在内存里的 `MockWebServerWrapper`：

```bash
docker run -d --name skillroute-oauth -p 8080:8080 -e JSON_CONFIG='{"interactiveLogin":false,"httpServer":"NettyWrapper","tokenCallbacks":[{"issuerId":"default","requestMappings":[{"requestParam":"client_id","match":"console","claims":{"sub":"admin","preferred_username":"admin","name":"admin","groups":["platform"],"aud":["console"]}},{"requestParam":"client_id","match":"admin","claims":{"sub":"admin","preferred_username":"admin","groups":["platform"]}},{"requestParam":"client_id","match":"*","claims":{"sub":"${clientId}","preferred_username":"${clientId}"}}]}]}' ghcr.io/navikt/mock-oauth2-server:7.0.2
```

```yaml
identity:
  issuer: http://localhost:8080/default
  roles:
    platform: ["admin:*", reviewer]
```

```bash
curl -s -d grant_type=client_credentials -d client_id=alice -d client_secret=dev http://localhost:8080/default/token
```

返回的 `access_token` 就是 alice 的令牌，填进 `Authorization: Bearer <令牌>`，或作为 `import`、`watch` 的 `--token`。`issuer` 和取令牌的地址要用同一个主机名，令牌里的 `iss` 随请求的主机名变化。

本地目录用命令行上传给运行中的服务：

```bash
./ingest import ~/skills --token <令牌>   # 目录本身是技能，或者每个子目录是一个技能
./ingest watch ~/skills --token <令牌>    # 上传后持续监视，文件变化时上传新快照
```

`import` 和 `watch` 先在本机做快照（拒绝软链接、硬链接和特殊文件，跳过 `.git`），打包成 zip 上传；`--server` 指定服务地址，`--token` 带令牌（必填），`--namespace`、`--channel` 指定目标。

## 部署

- 管理接口无状态，可以开多个实例。后台任务用 River 存在 Postgres 里，各实例一起执行：新版本生成元数据，事件触发重算派生数据和向量，webhook 触发同步来源，启动时和之后每天回收一次孤儿 blob 和版本清单。失败按退避重试；内容层缺失或损坏、编码服务拒绝写入（4xx）、来源拉取失败不重试，结果记在任务和来源上；生成元数据的任务放弃后怎么重试见[写入](../../docs/layers/入库层.md#写入)。
- 同一技能的派生数据串行，同一来源同一时间只有一次同步，`events` 的 id 顺序等于提交顺序，这些保证见[生成派生数据](../../docs/layers/入库层.md#生成派生数据)和[数据层.md](../../docs/layers/数据层.md#元数据层)。同步任务碰上正在进行的同步时延后再试；同步来源在单独的队列里执行，不占生成元数据和派生数据的 worker。
- git 来源：在仓库设置里把 webhook 指向 `https://<入库服务>/webhooks/git`。GitHub、Gitea、Forgejo 选 `application/json`，按 `X-Hub-Signature-256` 校验；GitLab 把密钥填进 Secret token。拉取用 git 命令行：浅克隆时不取文件内容，列出绑定目录后一次取回其中的 blob，直接从对象库读取字节，不检出工作区；软链接和子模块在列目录时就拒绝；按显式列出的 blob 取回时大小过滤不生效，所以边拉取边检查已收到的数据量，超过 `git.limit` 就终止。
- 上传的 zip 最大 64 MiB（解压后同样不超过 64 MiB），每个技能的限制见[检查与校验](../../docs/layers/入库层.md#检查与校验)。
- 启动时自动执行 goose 和 River 的迁移，迁移期间用 advisory lock 防止并发。

## 开发

```bash
cd services/ingest
golangci-lint run ./...
sqlc generate                          # 改了迁移或查询后
go run . openapi > docs/openapi.json   # 改了接口后
```

