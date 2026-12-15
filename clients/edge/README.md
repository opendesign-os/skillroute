# Edge

开发机上的本地程序：对宿主是 stdio MCP 服务，经路由服务的 HTTP 接口访问路由服务；负责只读缓存与校验、上下文信号、登录、离线路由和 hook。设计见 [边缘层.md](../../docs/layers/边缘层.md)，接入的宿主见 [宿主层.md](../../docs/layers/宿主层.md)。

MCP 的工具、Skills 扩展和资源和路由服务的 `/mcp` 是同一份实现，在 [packages/go/adapter](../../packages/go/adapter)，收发的数据结构在 [packages/go/protocol](../../packages/go/protocol)；离线路由用的关键词索引在 [packages/go/lexicon](../../packages/go/lexicon)。

## 依赖

| 依赖 | 用途 |
|---|---|
| 路由服务 | 路由、技能与文件读取、反馈、变更事件、命令清单，契约见 [services/router/docs/openapi.json](../../services/router/docs/openapi.json) |
| 身份提供方 | 浏览器登录（授权码 + PKCE），从路由服务的资源元数据找到 |
| 系统钥匙串 | 保存 refresh token |

主要的库：cobra、golang.org/x/oauth2（登录）、go-oidc、go-keyring（系统钥匙串）、cli/browser（打开登录页）；共享代码在 [packages/go](../../packages/go)。

## 代码结构

遵循仓库的[服务目录结构](../../AGENTS.md#服务与客户端程序)，没有接口契约和数据库：

```
main.go                      命令行：serve、login、logout、hook prompt、install、uninstall、doctor
internal/
├── api/                     Claude Code 的 hook：读事件、输出附加上下文
├── services/                补上下文信号、转发路由服务、缓存读取与校验、离线路由、清理撤回的版本
├── domain/                  项目规则
├── repositories/            本机缓存（按 digest）、系统钥匙串里的凭据
├── clients/                 路由服务、身份提供方登录、本机系统（操作系统、命令、项目规则文件）、宿主清单（hosts/）
└── app/                     配置文件、凭据、组装、启动；登录、登记宿主、自检
```

## 配置

配置文件默认在用户配置目录下的 `skillroute/edge.yaml`（Linux 是 `~/.config/skillroute/edge.yaml`，`--config` 指定其他文件）：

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

## 运行

Go 1.26.10 以上。

```bash
cd clients/edge
go build -o edge .
./edge login     # 打开浏览器登录身份提供方，凭据存进系统钥匙串
./edge logout    # 删除钥匙串里的凭据
```

批处理和 CI 没法打开浏览器，把令牌放进环境变量 `SKILLROUTE_TOKEN`，Edge 优先用它。

在宿主里登记 Edge（宿主清单在 `internal/clients/hosts/`）：

```bash
./edge install            # 登记到本机找得到的宿主：claude-code、codex、cursor、gemini；Claude Code 一并登记 hook
./edge install cursor     # 只登记到指定的宿主
./edge uninstall          # 移除
./edge doctor             # 检查配置、凭据、路由服务、令牌，实际启动 Edge，并检查各宿主的登记
```

手动登记时，宿主的 MCP 配置写 `{"command": "<edge 的路径>", "args": ["serve"]}`。

Edge 在项目目录（Claude Code 给的 `CLAUDE_PROJECT_DIR`，否则是工作目录）及其上级目录里找 `.skills/rules.yaml`，格式见[边缘层.md](../../docs/layers/边缘层.md#上下文信号)。

Claude Code 提交 prompt 时推送路由结果，`edge install` 会在 `~/.claude/settings.json` 里登记 hook：

```json
{"hooks": {"UserPromptSubmit": [{"hooks": [{"type": "command", "command": "\"<edge 的路径>\" hook prompt", "timeout": 5}]}]}}
```

## 部署

分发到开发机，由宿主按需启动，不常驻。凭据存在系统钥匙串的 `skillroute` 条目下，缓存和配置都在用户目录下的 `skillroute` 目录里。

## 开发

```bash
cd clients/edge
golangci-lint run ./...
```
