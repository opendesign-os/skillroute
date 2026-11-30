# AGENTS.md

本仓库的约定，写代码前先读。设计文档见 [docs/README.md](docs/README.md)。

## 服务目录结构

`apps/` 下每个服务都按下面的结构组织，新增服务同样遵守：

```
<服务>/
│
├── src/
│   │
│   ├── api/                    # 接口层
│   │   ├── routes/             # 路由注册
│   │   ├── controllers/        # 控制器
│   │   ├── middlewares/        # 中间件
│   │   └── dependencies/       # 接口依赖
│   │
│   ├── domain/                 # 领域层
│   │   ├── entities/           # 领域实体
│   │   ├── value_objects/      # 值对象
│   │   ├── services/           # 领域服务
│   │   ├── events/             # 领域事件
│   │   └── interfaces/         # 领域接口
│   │
│   ├── models/                 # 数据模型
│   ├── schemas/                # DTO / 数据校验
│   │
│   ├── repositories/           # 数据仓储
│   ├── queries/                # 数据查询
│   │
│   ├── services/               # 应用服务
│   │
│   ├── infrastructure/         # 基础设施
│   │   ├── database/           # 数据库实现
│   │   ├── cache/              # 缓存
│   │   ├── messaging/          # 消息队列
│   │   ├── storage/            # 文件存储
│   │   └── external/           # 外部服务
│   │
│   ├── integrations/           # 第三方集成
│   ├── events/                 # 事件处理
│   ├── tasks/                  # 后台任务
│   ├── core/                   # 核心配置
│   └── utils/                  # 工具函数
│
├── tests/
├── migrations/
├── scripts/
├── docs/
└── main
```

- 按需创建：某一层没有代码就不建这个目录，不留空目录和占位文件。
- 依赖方向：`api`、`tasks` → `services` → `domain`。`services` 可以使用 `repositories`、`queries`、`models`、`schemas`、`infrastructure`、`integrations`；`domain` 只依赖语言标准库和纯计算的库，不做 I/O；`core` 读配置、组装各层，只被 `main` 和测试引用。
- 各层放什么：
  - `api`：`routes` 登记路径、方法和说明；`controllers` 从请求里取参数、调用应用服务、包装响应；`middlewares` 放认证、本机访问限制、错误处理；`dependencies` 提供当前调用方等请求级依赖。
  - `domain`：`entities` 有身份的对象（如调用方），`value_objects` 由属性决定的对象（如 URI、路径、文件清单、校验结果），`services` 跨对象的规则（如解析、检查、扫描、合并），`events` 领域事件，`interfaces` 领域需要、由基础设施实现的能力。
  - `models` 数据表对应的结构；`schemas` 接口的请求、响应和校验规则；`repositories` 事务、加锁和写入；`queries` 查询语句。
  - `services`：应用服务，一个用例一个方法，参数用结构体或 DTO，不堆位置参数。
  - `infrastructure`：数据库连接与迁移、消息队列、文件与对象存储、调用其他服务和模型的客户端；`integrations`：第三方平台，如 git、webhook、身份提供方。
  - `events` 处理领域事件；`tasks` 后台任务，只调用应用服务；`core` 配置与组装；`utils` 与业务无关的小工具，能归到具体层的不放这里。
- `tests/` 放全部测试，只通过公开的包和接口测试；`migrations/` 放数据库迁移；`docs/` 放接口契约（`openapi.json`，从代码生成后提交）等文档；`main` 是入口和命令行。

## 语言约定

- Go：`src/` 下一个目录一个包，包名与目录名相同（包括 `value_objects`）。同名的包同时导入时用固定别名，领域服务导入为 `domain`。数据访问用 pgx，SQL 用 squirrel 拼：读查询在 `src/queries`，写入、加锁和事务在 `src/repositories`，表对应的结构在 `src/models`；迁移由 goose 执行。入口是服务根目录的 `main.go`。
- Python：`src` 是包，导入写 `from src.domain...`；项目不打包，用 `uv run main.py <命令>` 运行，测试用 `uv run pytest`。入口是服务根目录的 `main.py`。

## 接口约定

各服务的 HTTP 接口遵守同一套约定，契约是服务自己的 `docs/openapi.json`。

- 请求体和响应体都是 JSON 对象，字段名用 snake_case，时间用 RFC 3339 且字段名以 `_at` 结尾。
- schema 用名词命名，不加 `Request`、`Response` 之类的后缀；同一个概念在各服务里用同一个名字和字段，如 `Visibility`、`ErrorModel`。
- 列表响应包一层对象，schema 名和数组字段用同一个复数名词，如 `Skills{skills}`、`Results{results}`；分页用查询参数 `after`、`limit`，响应里的 `next` 是下一页的游标。
- 路径里的技能写作 `{skill}`：去掉 `skill://` 的 URI，整体 URL 编码。
- 错误一律按 RFC 9457 返回 `application/problem+json`，schema 是 `ErrorModel`：`title` 是状态码的标准短语，`detail` 说明原因，字段级问题逐条放在 `errors`（`message`、`location`、`value`），`location` 形如 `body.filter.os`。请求校验失败 422，资源不存在或看不到 404，外部系统失败 502，内部错误 500 且不暴露细节。
- operationId 是短横线连接的动词短语，如 `list-skills`、`set-skill`；tag 和 summary 用中文。

## 代码风格

- 用户可见的文字统一用中文；代码标识符、接口、参数、命令用英文。
- 命名用行业通用的英文单词，优先一个单词，语义清晰；避免缩写和生造词。
- 不写注释，靠命名和结构表达意图；只保留编译指令和生成代码自带的标记。
- 保持简单：职责清晰，不重复，不过度抽象；优先用成熟的开源库，不自研同类功能；不为兼容旧代码或旧数据保留分支。
- 每个服务的配置集中在一处：配置文件或带服务前缀的环境变量，二选一；再加各库自己约定的环境变量（如 `OPENAI_API_KEY`、`AWS_*`），不另造同义的变量。
