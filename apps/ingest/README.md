# 入库服务

skillroute 里技能数据唯一的写入方：从 git 仓库和 zip 上传接收技能，检查与校验后写入内容层和元数据层，合并作者声明、规则推断和模型生成的领域、标签、依赖和扩展问法，经审核发布后移动通道，并维护派生层和编码服务里的向量。Hub 只读这些数据，按 `events` 增量更新。设计见 [入库层.md](../../docs/layers/入库层.md)，表结构见 [数据层.md](../../docs/layers/数据层.md)。

## 依赖

| 依赖 | 用途 |
|---|---|
| Postgres | 元数据层、派生层和后台任务队列。团队部署连外部 Postgres；个人模式和测试由程序自动下载并启动内嵌的 Postgres |
| 内容存储 | 内容层：本地目录或 S3 兼容对象存储 |
| 身份提供方 | 团队模式下校验 OIDC 令牌（JWT），按配置把分组映射成组织、团队、管理员和平台审核员 |
| 编码服务 | 送审前查近似重复，发布后写入、更新、删除向量；契约见 [encoder/docs/openapi.json](../encoder/docs/openapi.json) |
| 模型 | 兼容 OpenAI 的 Chat Completions，一次生成领域、标签、依赖和扩展问法 |
| git | 读取 git 来源（2.29 以上，建议 2.44 以上） |

主要的库：huma（路由和 OpenAPI）、pgx、squirrel（拼 SQL）、goose（迁移）、River（后台任务）、embedded-postgres、gocloud.dev/blob（内容存储）、openai-go、goldmark（摘录）、jsonschema（scripts.yaml 校验）、go-oidc、fsnotify、cobra。

## 代码结构

遵循仓库的[服务目录结构](../../AGENTS.md#服务目录结构)：

```
main.go                      命令行：serve、import、watch、openapi
src/
├── api/                     接口层：routes 登记接口，controllers 调用应用服务，middlewares 做认证、本机访问限制和错误处理
├── domain/
│   ├── entities/            调用方与角色、技能和版本的状态
│   ├── value_objects/       URI、路径规则、文件清单与版本号、SKILL.md、scripts.yaml、元数据、来源、校验结果
│   ├── services/            SKILL.md 规范校验、scripts.yaml 校验（JSON Schema）、技能包检查、zip、扫描、摘录、元数据合并
│   └── events/              事件，以及哪些事件需要重算派生数据
├── models/                  表对应的结构
├── queries/                 读查询
├── schemas/                 接口的请求与响应
├── repositories/            写入、加锁、事务、事件和后台任务
├── services/                应用服务：浏览、入库、元数据、审核、发布、来源、命名空间、派生数据
├── infrastructure/
│   ├── database/            连接、迁移、内嵌 Postgres
│   ├── messaging/           River 队列和任务类型
│   ├── storage/             内容层和本地目录的快照、监视
│   └── external/            编码服务和模型的客户端
├── integrations/            git 来源、webhook、身份提供方
├── tasks/                   后台任务：生成元数据、派生数据、同步来源、垃圾回收
└── core/                    配置文件和组装
migrations/                  goose 迁移
docs/openapi.json            接口契约，从代码生成
tests/                       全部测试；testdata/conventions.json 是与 Hub、Edge 共用的路径和版本号样例
```

## 接口

契约见 [docs/openapi.json](docs/openapi.json)；服务运行时可在 `/docs` 在线调试。

| 接口 | 权限 | 作用 |
|---|---|---|
| `GET /health` | 无 | 运行模式和数据库状态 |
| `POST /uploads?namespace=&channel=` | 命名空间 write | 上传 zip 入库；`namespace` 默认是调用方自己的命名空间 |
| `GET /skills` | 登录 | 浏览可见的技能：按命名空间、领域、标签、关键词筛选，按 URI 分页 |
| `GET /skills/{skill}` | read | 技能详情：通道、人工修正、改名指向、调用方的角色 |
| `PATCH /skills/{skill}` | admin | 停用、是否列出、改名指向 |
| `GET /skills/{skill}/events` | write | 变更历史 |
| `PUT /skills/{skill}/visibility` | admin | 修改可见性；设为 public 由 admin 发起请求 |
| `POST /skills/{skill}/reviews` | 平台审核员 | 审批设为 public 的请求 |
| `GET /skills/{skill}/versions` | read | 版本列表；未审核、被拒和撤回的版本只对 write 可见 |
| `GET /skills/{skill}/versions/{version}` | read | 版本详情：frontmatter、文件清单、元数据、生效值、需要复核的修正、审核记录 |
| `PATCH /skills/{skill}/versions/{version}` | write / admin | 下架（yanked，write）或撤回（revoked，admin） |
| `DELETE /skills/{skill}/versions/{version}` | write | 删除 draft 或 rejected 版本 |
| `POST /skills/{skill}/versions/{version}/reviews` | admin / 平台审核员 | 审批版本：public 技能由平台审核员，其他由命名空间 admin |
| `PUT /skills/{skill}/channels/{channel}` | write | 把通道指向已发布的版本：发布、回滚 |
| `DELETE /skills/{skill}/channels/{channel}` | write | 删除通道 |
| `PUT /skills/{skill}/overrides/{field}` | write | 修正 domain、tags、requires 或 questions |
| `DELETE /skills/{skill}/overrides/{field}` | write | 取消修正 |
| `GET /reviews` | 登录 | 等待调用方审批的版本和 public 请求 |
| `GET /sources` | write | git 来源及最近一次同步的结果 |
| `POST /sources` | 命名空间 write | 绑定 git 仓库的分支和目录 |
| `DELETE /sources/{id}` | write | 解除绑定，已入库的版本保留 |
| `POST /sources/{id}/sync` | write | 立即同步 |
| `POST /webhooks/git` | 签名 | git push webhook |
| `GET /namespaces/{namespace}/grants` | admin | 前缀上、上级和下级的授权 |
| `PUT /namespaces/{namespace}/grants/{principal}` | admin | 授权 read、write 或 admin |
| `DELETE /namespaces/{namespace}/grants/{principal}` | admin | 收回授权 |
| `GET /namespaces/{namespace}/policy` | write | 生效的审核策略 |
| `PUT /namespaces/{namespace}/policy` | admin | 设置审核策略 |
| `POST /rebuild` | admin:* | 按元数据和内容层重建全部派生数据和向量 |

- `{skill}` 是去掉 `skill://` 的技能 URI，整体 URL 编码：`/skills/acme%2Fbilling%2Frefunds`。`{namespace}`、`{principal}` 同样整体编码。
- 除 `/health` 和 `/webhooks/git` 外都要带 `Authorization: Bearer <令牌>`；个人模式不需要。看不到的技能一律返回 404。
- 错误按 RFC 9457 返回 `application/problem+json`：校验失败 422（`errors` 里逐条列出问题），无权限 403，状态冲突 409，git 或存储等外部系统失败 502。

## 入库规则

- 技能目录：来源目录本身有 SKILL.md 就是一个技能；否则每个直接子目录是一个技能，其他文件忽略。名字 = 目录名 = URI 最后一段；zip 根目录直接是技能时，名字取 frontmatter 的 `name`。
- 检查：路径规则、512 个文件和 16 MiB、拒绝软链接、硬链接和特殊文件、不支持嵌套技能、SKILL.md 规范校验、scripts.yaml 按 JSON Schema 校验。error 阻止入库，warning 随结果返回。
- 同样的内容就是同一个版本号，重复入库直接返回已有版本；已发布的内容从另一个来源再次入库时，把那个来源的通道移到这个版本。`metadata.version` 在同一技能内唯一；同一技能的同一通道只能由一个 git 来源写入。
- 元数据：作者声明（frontmatter 的 `metadata.domain`、`metadata.tags`、`metadata.requires`，列表用逗号分隔）、规则推断（代码文件的语言、正文里的 `skill://` URI）和模型生成三者合并，作者的优先，超出上限时先丢模型生成的。
- 审核：新版本先生成元数据、查近似重复、扫描，然后进入 review。public 技能的每个版本都要平台审核员审批；private 和 internal 由命名空间 admin 审批，或按审核策略 `auto` 在扫描没有 error 时自动通过。个人模式一律自动通过。审批通过只把通道往更新的版本移，回滚用移动通道的接口。

## 配置

配置文件默认是当前目录的 `ingest.yaml`（`--config` 指定其他文件），没有时全部用默认值，即个人模式。文件里的 `${变量}` 按环境变量展开，密钥可以这样传入；写错的字段名会报错。

```yaml
listen: 0.0.0.0:8200
database: postgres://ingest:${PGPASSWORD}@postgres:5432/skills
storage: s3://skills?endpoint=http://minio:9000&region=us-east-1&use_path_style=true
encoder: http://encoder:8100
model: qwen-plus
webhook: ${INGEST_WEBHOOK_SECRET}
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
| `user` | `local` | 个人模式的用户名，即技能 URI 的首段 |
| `data` | `~/.skillroute/ingest` | 个人模式的数据目录：内嵌 Postgres 和内容层默认放在这里 |
| `database` | 空 | Postgres 地址；为空时在 `data/postgres` 启动内嵌的 Postgres（首次运行从 Maven Central 下载） |
| `storage` | `file:///<data>/content` | 内容层的 [gocloud.dev 地址](https://gocloud.dev/howto/blob/)：`file://` 本地目录，或 `s3://` S3 兼容存储，凭据用 `AWS_ACCESS_KEY_ID` 等标准环境变量 |
| `encoder` | 空 | 编码服务地址；为空时不查重、不写向量 |
| `model` | 空 | 生成元数据的模型；地址和密钥用 `OPENAI_BASE_URL`、`OPENAI_API_KEY`。为空时只用作者声明和规则推断，没有扩展问法 |
| `domains` | 见说明 | 平台维护的领域列表，默认为 `development`、`data`、`documents`、`devops`、`security`、`design`、`product`、`business`、`finance`、`research`、`education`、`productivity`、`other` |
| `identity` | 空 | 身份提供方；设置后是团队模式，否则是个人模式。`issuer` 必填；`user`、`groups` 是用户名和分组所在的 claim，默认 `preferred_username`、`groups`；`roles` 把分组映射成 `org:<组织>`、`team:<组织>/<团队>`、`admin:<命名空间前缀>`（`admin:*` 管理全部）或 `reviewer` |
| `webhook` | 空 | git webhook 密钥；为空时 webhook 返回 503 |
| `git` | 见说明 | `protocols` 允许的传输协议，默认 `https`、`ssh`；`timeout` 单次拉取超时，默认 `5m`；`limit` 单次拉取的数据上限，默认 256 MiB；`repos` 命名空间前缀（`*` 表示全部）到可绑定仓库前缀的映射，为空时不能绑定任何仓库 |
| `grace` | `168h` | 垃圾回收的宽限期：超过这么久没有文件引用的 blob 才删除 |

- 拉取用的是入库服务自己的 git 凭据，`repos` 防止有 write 的用户借这些凭据读取别人的私有仓库；https 和 ssh 地址按同一个仓库处理。
- 令牌必须是 issuer 签名的 JWT，不支持只能调 introspection 的不透明令牌。

## 运行

Go 1.26.10 以上。

```bash
cd apps/ingest
go build -o ingest .
./ingest serve                      # 管理接口和后台任务
```

个人模式的管理接口不需要令牌，所以只接受 Host 和 Origin 都是本机地址、带明确请求体类型的请求。`serve` 退出时会停掉内嵌的 Postgres；进程被强行结束后它可能还在运行，用 `<data>/postgres/bin/bin/pg_ctl stop -D <data>/postgres/data` 停掉再启动。本地目录用命令行上传给运行中的服务：

```bash
./ingest import ~/skills            # 目录本身是技能，或者每个子目录是一个技能
./ingest watch ~/skills             # 上传后持续监视，文件变化时上传新快照
```

`import` 和 `watch` 先在本机做快照（拒绝软链接、硬链接和特殊文件，跳过 `.git`），打包成 zip 上传；`--server` 指定服务地址，团队模式用 `--token` 带令牌，`--namespace`、`--channel` 指定目标。

## 部署

- 管理接口无状态，可以开多个实例。后台任务用 River 存在 Postgres 里，各实例一起执行：新版本生成元数据，事件触发重算派生数据和向量，webhook 触发同步来源，每天回收一次孤儿 blob。失败按退避重试；内容层缺失或损坏、编码服务拒绝写入（4xx）、来源拉取失败不重试，结果记在任务和来源上。
- 同一技能的派生数据、同一来源的同步各自串行；写事件的事务持有一把全局锁直到提交，保证 `events` 的 id 顺序等于提交顺序，Hub 按 id 增量拉取不会漏事件。
- git 来源：在仓库设置里把 webhook 指向 `https://<入库服务>/webhooks/git`。GitHub、Gitea、Forgejo 选 `application/json`，按 `X-Hub-Signature-256` 校验；GitLab 把密钥填进 Secret token。服务总是拉取绑定分支的最新 commit，不用 payload 里的 commit；只取绑定目录下的文件，数据超过上限就终止。
- 上传的 zip 最大 64 MiB（解压后同样不超过 64 MiB），每个技能不超过 512 个文件和 16 MiB。
- 启动时自动执行 goose 和 River 的迁移，迁移期间用 advisory lock 防止并发。

## 开发

```bash
cd apps/ingest
go test ./tests/                    # 首次运行下载内嵌 Postgres；需要本机有 git
go vet ./...
go run . openapi > docs/openapi.json   # 改了接口后
```

- 测试在 `tests/`：一次启动内嵌 Postgres，每个测试从模板复制一个独立的库；编码服务、模型和身份提供方用本地的模拟服务，git 来源用临时仓库。
- `tests/testdata/conventions.json` 由 [数据层.md](../../docs/layers/数据层.md#标识与版本) 和 [入库层.md](../../docs/layers/入库层.md#检查与校验) 里的 Python 参考实现生成，Hub、Edge 实现路径规则和版本号时用同一份样例校验。
- 测试会读取 `apps/encoder/docs/openapi.json`，核对编码服务客户端发送的字段与契约一致。
