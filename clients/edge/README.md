# Edge

开发机上的本地程序：对智能体工具是 stdio MCP 服务，工具和网关上的 `/mcp` 相同，包括发布工具 `upload`、`revise`、`update`；经路由服务和入库服务的 HTTP 接口访问它们；负责只读缓存与校验、上下文信号、登录、离线路由、hook，以及回传用本机缓存答复的调用。设计见 [边缘层.md](../../docs/layers/边缘层.md)，接入的智能体工具见 [智能体工具层.md](../../docs/layers/智能体工具层.md)。

MCP 的工具、Skills 扩展和资源和网关上的 `/mcp`（路由服务）是同一份实现，在 [packages/go/adapter](../../packages/go/adapter)，收发的数据结构在 [packages/go/protocol](../../packages/go/protocol)；发布工具调用入库服务的部分在 [packages/go/ingest](../../packages/go/ingest)，和路由服务共用；离线路由用的关键词索引在 [packages/go/lexicon](../../packages/go/lexicon)。

## 依赖

| 依赖 | 用途 |
|---|---|
| 路由服务 | 路由、技能与文件读取、反馈、变更事件、命令清单、回传本机答复的调用，地址是 `<server>/api`，契约见 [services/router/docs/openapi.json](../../services/router/docs/openapi.json) |
| 入库服务 | 发布工具：`POST /uploads`、`POST /skills/{skill}/versions`、`GET` 和 `PATCH /skills/{skill}`、覆盖的 `PUT` 和 `DELETE`，地址是 `<server>`，契约见 [services/ingest/docs/openapi.json](../../services/ingest/docs/openapi.json) |
| 授权服务器 | 登录（授权码 + PKCE，或设备授权）、续期、吊销，从 MCP 的资源元数据 `<server>/.well-known/oauth-protected-resource/mcp` 找到 |
| 系统钥匙串 | 保存凭据；`credentials: file` 时改存用户配置目录下的文件 |
| OpenTelemetry 后端 | 可选，默认不导出：Collector 或兼容 OTLP 的后端，见[可观测.md](../../docs/layers/可观测.md) |

主要的库：cobra、MCP Go SDK（v1.9.0，stdio MCP 服务；用 `oauthex` 读 MCP 的资源元数据，用 `auth.GetAuthServerMetadata` 依次按 RFC 8414 和 OIDC 发现读授权服务器元数据，核对签发方和端点地址的协议）、golang.org/x/oauth2（v0.38.0，登录、设备授权、续期）、tailscale/hujson（v0.0.0-20261214173757-8cf2fc3ee7af，改智能体工具的 JSON 配置）、oapi-codegen（v2.9.0，按契约生成路由服务的客户端，运行时是 oapi-codegen/runtime v1.10.0）、go-keyring（v0.2.8，系统钥匙串）、gofrs/flock（v0.13.2，凭据和缓存的跨进程文件锁）、cli/browser（打开登录页）、OpenTelemetry（otelhttp、otelslog、autoexport）；共享代码在 [packages/go](../../packages/go)：遥测由 `telemetry` 初始化，缓存和凭据文件用 `disk` 原子写入（Windows 上改名失败时用 cenkalti/backoff v7.0.3 退避重试），路由服务的错误响应用 `problem` 解码，发布工具用 `ingest`（oapi-codegen 按入库服务的契约生成的客户端，和路由服务共用）。不依赖 huma。

授权服务器元数据的 SDK 结构体没有 `device_authorization_endpoint`：发现时在 HTTP 传输层留下 SDK 校验通过的那份文档，从中取这个字段，同样要求 HTTPS 或回环地址。

## 代码结构

遵循仓库的[服务目录结构](../../AGENTS.md#服务与客户端程序)，没有接口契约和数据库：

```
main.go                      命令行：serve（--host 是智能体工具没发 clientInfo 时用的智能体工具名）、login、logout、hook prompt、install、uninstall、doctor
internal/
├── api/                     提交 prompt 时的 hook（UserPromptSubmit、BeforeAgent）：读事件、输出附加上下文
├── services/                补上下文信号、转发路由服务、缓存读取与校验、离线路由、清理撤回的版本、攒批回传本机答复的调用；发布工具交给 packages/go/ingest；登录、退出、加锁续期
├── domain/                  项目规则、清单与版本号的核对
├── repositories/            本机缓存（只读文件、按 digest 校验）、凭据（系统钥匙串或文件）
├── clients/                 授权服务器（发现、登录、设备授权、续期、吊销）、本机系统（操作系统、命令、浏览器、项目规则文件）、智能体工具（hosts/ 清单、命令行、JSON 配置）
│   └── router/              路由服务的客户端：client.gen.go 由 oapi-codegen 按契约生成，client.go 包一层（超时、令牌、`User-Agent`、`problem` 解码错误、版本号参数）
└── app/                     配置文件、组装、启动；登记智能体工具、自检
```

## 配置

配置文件默认在用户配置目录下的 `skillroute/edge.yaml`（Linux 是 `~/.config/skillroute/edge.yaml`，`--config` 指定其他文件）：

```yaml
server: https://skills.example.com
```

| 字段 | 默认值 | 说明 |
|---|---|---|
| `server` | 无，必填 | skillroute 的地址：网关的源，不带路径，本机开发是 `http://localhost:5180`。路由服务的地址 `<server>/api`、入库服务的地址 `<server>` 和 MCP 的资源 `<server>/mcp` 都由它推出；登录时从 `<server>/.well-known/oauth-protected-resource/mcp` 找授权服务器，令牌请求的 `resource` 是 `<server>/mcp`；凭据和缓存都按它区分 |
| `client` | `skillroute-edge` | 登录用的公共客户端 ID，回调地址允许 `http://127.0.0.1` 的任意端口 |
| `scopes` | `[openid, offline_access, skills:write]` | 登录时申请的 scope；`offline_access` 换来 refresh token，令牌过期后自动续期；`skills:write` 是找技能、读技能和反馈，加上上传、生成新版本和改覆盖的权限；改 status、listed、successor 要用用户级密钥，见[组织与权限.md](../../docs/layers/组织与权限.md#skillroute-的声明) |
| `cache` | 用户缓存目录下的 `skillroute` | 技能文件的本机缓存，Linux 是 `~/.cache/skillroute` |
| `timeout` | `2s` | hook 的超时，超时就不输出 |
| `credentials` | `keychain` | 凭据存在哪：`keychain` 是系统钥匙串；`file` 是用户配置目录下的 `skillroute/credentials.json`（权限 0600），钥匙串不可用时（SSH、容器）用 |
| `interactive` | `true` | 能否反问用户；批处理、CI 里设为 `false` |

遥测默认不导出，也不写在配置文件里：智能体工具启动 Edge 时传入 OpenTelemetry 的标准环境变量（如 MCP 配置里的 `env`），服务名默认 `skillroute-edge`，退出前最多等 `timeout` 把数据发完，规则见[可观测.md](../../docs/layers/可观测.md#配置)。日志只写到 stderr，stdout 留给 MCP。

## 运行

Go 1.27.5 以上。

```bash
cd clients/edge
go build -o edge .
./edge login            # 打开浏览器登录；打不开浏览器且授权服务器支持时改用设备授权
./edge login --device   # 直接用设备授权：显示验证地址和用户码
./edge login --key      # 从标准输入读控制台里建的用户级密钥（ak_usr_ 开头），存进凭据存储；终端里按提示粘贴
./edge logout           # 先在授权服务器吊销 refresh token，再删除本地凭据；吊销失败也删除并提示；存的是密钥时只删除，密钥在控制台吊销
```

批处理和 CI 没法打开浏览器，把令牌放进环境变量 `SKILLROUTE_TOKEN`，Edge 优先用它。

每个请求的 `User-Agent` 把智能体工具放在 Edge 前面，如 `claude-code/2.1 skillroute-edge/0.1.0`：智能体工具取 MCP 请求里的 clientInfo，取不到时用 `serve --host` 或 `hook prompt --host` 的智能体工具名。用本机缓存答复的取清单、读文件和离线路由，路由服务看不到：Edge 在内存里攒着（最多 1 万条，超出丢最早的），每分钟和退出前用 `POST /calls` 回传；hook 进程用完即退，它的离线路由不回传。

凭据格式、续期时的文件锁和签发方核对见[边缘层.md](../../docs/layers/边缘层.md#登录)。

在智能体工具里登记 Edge（智能体工具清单在 `internal/clients/hosts/`）：

```bash
./edge install            # 登记到本机找得到的智能体工具：claude-code、codex、cursor、gemini；Claude Code、Codex、Gemini CLI 一并登记 hook
./edge install cursor     # 只登记到指定的智能体工具
./edge uninstall          # 从本机找得到的智能体工具移除，并删除这个服务器的缓存
./edge uninstall cursor   # 只从指定的智能体工具移除，不删缓存
./edge doctor             # 检查配置、凭据、路由服务、令牌，实际启动 Edge，并检查各智能体工具的登记
```

有官方命令行的智能体工具用它登记：Claude Code 是 `claude mcp add --scope user`，Codex 是 `codex mcp add`（`codex mcp get` 检查、`codex mcp remove` 移除，见 openai/codex issue #20195，2026-12-15 查阅），Gemini CLI 是 `gemini mcp add --scope user`；Cursor 没有命令行，改 `~/.cursor/mcp.json`。改 JSON 配置文件（Cursor 的 MCP 配置和各智能体工具的 hook）时按 RFC 6902 只增删 Edge 自己的条目，保留注释（Gemini CLI 读 settings.json 时用 strip-json-comments 去掉注释，2026-12-15 查阅）、键的顺序、数字和别人命令里的 `&&`；新加的条目写成一行，文件原本不存在时整份缩进。写入先写临时文件再原子改名，权限 0600。

手动登记时，智能体工具的 MCP 配置写 `{"command": "<edge 的路径>", "args": ["serve", "--host", "<智能体工具名>"]}`。`edge install` 给 Claude Code、Codex 和 Cursor 写上 `--host`；Gemini CLI 的 `mcp add` 没有 `--` 分隔参数，不写，智能体工具名取它发的 clientInfo。

Edge 在项目目录（Claude Code 给的 `CLAUDE_PROJECT_DIR`，否则是工作目录）及其上级目录里找 `.skills/rules.yaml`，格式见[边缘层.md](../../docs/layers/边缘层.md#上下文信号)。

提交 prompt 时推送路由结果：`edge install` 在 Claude Code 的 `~/.claude/settings.json`、Codex 的 `~/.codex/hooks.json` 里登记 `UserPromptSubmit`，在 Gemini CLI 的 `~/.gemini/settings.json` 里登记 `BeforeAgent`（超时单位是毫秒，matcher 写 `*`）。以 Claude Code 为例：

```json
{"hooks": {"UserPromptSubmit": [{"hooks": [{"type": "command", "command": "<edge 的路径> hook prompt --host claude-code", "timeout": 5}]}]}}
```

Codex 不运行没被信任的 hook，登记后在 Codex 里用 `/hooks` 信任它；Claude Code 在交互会话接受工作区信任后才运行 hook。Edge 的路径不含空格时命令不加引号，bash、PowerShell、cmd 都能执行；放在含空格的目录里时 Windows 上的 hook 可能跑不起来，见[边缘层.md](../../docs/layers/边缘层.md#hook)。

## 部署

分发到开发机，由智能体工具按需启动，不常驻。凭据存在系统钥匙串的 `skillroute` 条目下（账户名是 `server`），或用户配置目录下的 `skillroute/credentials.json`；续期用的锁文件是同目录的 `credentials.lock`。缓存在用户缓存目录下的 `skillroute/<服务器>`，旁边的 `<服务器>.lock` 是缓存的锁文件；缓存里的文件和版本目录是只读的，手动删除时先恢复写权限，或用 `edge uninstall`。

## 开发

路由服务的客户端从 [services/router/docs/openapi.json](../../services/router/docs/openapi.json) 生成，配置在 `internal/clients/router/oapi-codegen.yaml`，用 `include-operation-ids` 只生成 Edge 调用的 9 个接口；oapi-codegen 登记在 `go.mod` 的 `tool` 里。发布工具用的入库服务客户端在 `packages/go/ingest`，入库服务的契约变了就在 `packages/go` 运行 `go generate ./ingest`。生成的 `client.gen.go` 提交、不手改，契约变了就重新生成：

```bash
cd clients/edge
go generate ./...
golangci-lint run ./...
```
