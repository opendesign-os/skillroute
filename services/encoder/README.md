# 编码服务

skillroute 里负责向量相关一切的服务：编码技能和扩展问法、保存向量、在调用方可见的范围内检索、残差相似度、近似重复、换模型。入库服务写入，路由服务检索。设计见 [检索与模型层.md](../../docs/layers/检索与模型层.md#编码服务)。

## 依赖

| 依赖 | 用途 |
|---|---|
| 召回模型 | 云端 embedding API，OpenAI 格式的 `/v1/embeddings`，如百炼、硅基流动、OpenAI；用 openai SDK 调用 |
| Qdrant | 保存向量和过滤字段，连 Qdrant 服务 |
| OpenTelemetry 后端 | 可选：Collector 或兼容 OTLP 的后端（如 Langfuse），接收链路、指标和日志，见[可观测.md](../../docs/layers/可观测.md) |

主要的库：FastAPI、pydantic、PyYAML、pydantic-settings 和 python-dotenv（配置）、Typer、openai、qdrant-client、numpy、Werkzeug（只用来解析 `Accept-Language`）；遥测用 FastAPI 自带的 OpenTelemetry 支持（`fastapi[opentelemetry]`）和 httpx、gRPC、logging、openai-v2 的插桩，版本和原因见[可观测.md](../../docs/layers/可观测.md#各服务记什么)。

## 代码结构

遵循仓库的[服务目录结构](../../AGENTS.md#服务与客户端程序)：

```
src/encoder/
├── main.py           命令行：serve、reencode、drop、openapi
├── api/              登记接口和错误状态码、处理函数、异常映射为 problem+json 并按 Accept-Language 本地化（语言包在 locales/）、按接口约定整理契约
├── models/           请求与响应模型
├── services/         应用服务：写入、检索、查重、相似度、换模型
├── domain/           技能、过滤条件（access、availability、environment 三组）、命中结果、拼接规则、残差相似度；所有者、路径前缀和个人空间从 URI 推出
├── repositories/     Qdrant 存储，把三组过滤条件转成 Qdrant 的过滤，检索
├── clients/          召回模型的配置和客户端
└── app/              配置、组装各层、创建 FastAPI 应用、开启遥测的插桩和日志格式
docs/openapi.json     接口契约，从代码生成
```

## 接口

接口、调用方、请求示例和 `model` 参数见[检索与模型层.md](../../docs/layers/检索与模型层.md#接口)，契约见 [docs/openapi.json](docs/openapi.json)；合并后的接口文档在控制台的 `/docs`。

## 配置

配置的读法和 Go 服务一致（[决策 50](../../README.md#关键决策)），用 pydantic-settings：地址、密钥和默认模型是环境变量（不分大小写），启动时由 python-dotenv 读当前目录的 `.env`（不入库，照 `.env.example` 建，里面是本机开发的示例值），没有默认值的变量缺了时一次列出全部，进程退出；额外的召回模型这类不随环境变的结构写在配置文件里（默认当前目录的 `config.yaml`，`--config` 指定其他文件），没有这个文件时只用环境变量和默认值；优先级是环境变量、配置文件、代码里的默认值，写错的字段名会报错，环境变量设成空值等于没设。

| 字段 | 环境变量 | 默认值 | 说明 |
|---|---|---|---|
| `host`、`port` | `HOST`、`PORT` | 无，必填 | 监听地址，本机开发是 `127.0.0.1`、`8100`，compose 里是 `0.0.0.0`、`8100` |
| — | `OPENAI_MODEL` | 无，必填 | 默认模型，接口地址和 API key 由 openai SDK 读 `OPENAI_BASE_URL`、`OPENAI_API_KEY`；它也是接口里的 `model` 和 Qdrant 集合名 |
| `models` | — | 空 | 默认模型之外的召回模型，字段见下表；和默认模型同名的项盖过默认模型的参数 |
| `qdrant` | `QDRANT_URL`、`QDRANT_API_KEY` | `{}`，即本机的 `localhost:6333` | 传给 `AsyncQdrantClient` 的参数，如 `url`、`host`、`port`、`prefer_grpc`、`api_key`；地址和密钥用环境变量，其余写在配置文件里 |
| `collection` | — | 见[部署与并发](#部署与并发) | 新建集合的参数，字段同 Qdrant 的 `create_collection`，启动时校验；设置后整体替换默认值 |
| `duplicate` | `DUPLICATE` | `0.95` | 近似重复的相似度阈值 |
| `cache` | `CACHE` | `10000` | 查询向量缓存条数 |

模型字段：

| 字段 | 默认值 | 说明 |
|---|---|---|
| `name` | 必填 | 模型名，即接口里的 `model`，也是 Qdrant 集合名 |
| `url` | 环境变量 `OPENAI_BASE_URL`，没有时是 OpenAI 的地址 | 接口地址，如百炼的 `https://dashscope.aliyuncs.com/compatible-mode/v1` |
| `model` | 同 `name` | 调用接口时传的模型 ID |
| `key` | 环境变量 `OPENAI_API_KEY` | API key；两处都没有时启动报错，本机不要 key 的服务写任意值，如 `EMPTY` |
| `query` | `{text}` | 查询模板：扩展问法和请求按它拼接，`{text}` 换成文本前 2000 字 |
| `timeout` | `30` | 单次调用超时（秒） |
| `retries` | `2` | 失败重试次数，限流（429）也会按服务商要求退避重试 |
| `batch` | `10` | 单次请求的文本数，不能超过服务商的上限 |
| `concurrency` | `4` | 同时发往服务商的请求数上限，超出的批次排队 |

- 模型列表里的项没法用环境变量逐个覆盖：`url`、`key` 不写时由 openai SDK 读 `OPENAI_BASE_URL`、`OPENAI_API_KEY`，所以同一个服务商的模型共用 `.env` 里的一份 key；不同服务商的模型在部署自己的配置文件里写 `url` 和 `key`。
- `query` 怎么填见[拼接规则](../../docs/layers/检索与模型层.md#拼接规则)。
- httpx 会读取系统代理和 `HTTP(S)_PROXY`。召回模型和 Qdrant 不该走代理时，把它们的地址加进 `NO_PROXY`。
- 遥测不写在配置文件里，只读 OpenTelemetry 的标准环境变量，由 FastAPI 在每个 worker 启动时配置，协议只支持 `http/protobuf`，服务名默认 `skillroute-encoder`，规则见[可观测.md](../../docs/layers/可观测.md#配置)。uvicorn 的启动、访问和错误日志写到 stderr，带 `trace_id`、`span_id`，配了日志的导出地址时同时按 OTLP 导出。

## 运行

在仓库根目录安装依赖，照 `.env.example` 在本目录建 `.env` 填 `OPENAI_API_KEY`，再在本目录运行；和其他服务一起启动用根目录的 `pnpm dev`（[决策 52](../../README.md#关键决策)）。Qdrant 用镜像，只绑 127.0.0.1，数据在 `qdrant` 卷里：

```bash
docker run -d --name qdrant -p 127.0.0.1:6333:6333 -v qdrant:/qdrant/storage qdrant/qdrant:v1.20.3
uv sync --all-packages
cd services/encoder
uv run encoder serve --workers 4
```

## 部署与并发

- 编码服务无状态（见[多实例与并发](../../docs/layers/检索与模型层.md#多实例与并发)），可以开多个实例放在负载均衡后面，连同一个 Qdrant 服务；单机用 `--workers` 开多个进程，通常等于 CPU 核数。
- 连 Qdrant 用 gRPC（`prefer_grpc: true`）：高并发下比 REST 快，也更稳定。REST 默认最多 100 个连接，用 REST 时要调大 `pool_size`。
- Windows 开发机用 REST：2026-11 在 Windows 上压测时，gRPC 异步客户端在高并发写入下出现过卡住。
- `collection` 的默认值针对读多写少的检索负载，在新建集合时生效：

```yaml
collection:
  quantization_config: {scalar: {type: int8, always_ram: true}}
  hnsw_config: {full_scan_threshold: 100}
  optimizers_config: {indexing_threshold: 1000}
```

- Qdrant 集群在这里加分片数和副本数，如 `shard_number: 2`、`replication_factor: 2`，副本分摊读请求。设置时要带上上面的默认项，否则会被整体替换掉。
- 吞吐上限通常在召回模型服务商的限流和 Qdrant。
- 编码服务没有鉴权，只在内网给入库服务和路由服务调用；网关只放行控制台读的 `GET /health`。
- 镜像：在仓库根目录 `docker build -f services/encoder/Dockerfile .`，按 uv 的多阶段做法把虚拟环境装好再拷进 python slim，以 nobody 运行，工作目录是 `/etc/skillroute`，有配置文件时挂到这里的 `config.yaml`。用 [docker/compose.yaml](../../docker/compose.yaml) 部署时本目录的 `.env` 是 `env_file`，compose 覆盖 `HOST`、`PORT`，用 `QDRANT_URL` 把 Qdrant 换成容器里的地址，用 compose 内联的配置文件让它走 gRPC（`qdrant.prefer_grpc`），见[组件与部署](../../README.md#组件与部署)。

## 换模型

原理见[检索与模型层.md](../../docs/layers/检索与模型层.md#换模型)。

1. 把新模型加进配置的 `models`，重启服务。
2. `uv run encoder reencode <新模型>`：用保存的输入文本重新编码全部技能，与默认模型的向量并存，期间不用停止写入。
3. 检索请求带 `"model": "<新模型>"`，按[评测与门禁](../../docs/layers/路由层.md#评测与门禁)跑评测并回放历史请求。
4. 通过后把 `.env` 的 `OPENAI_MODEL` 改为新模型，重启各实例；新模型在 `models` 里写的参数照样生效。
5. `uv run encoder drop <旧模型>` 删除旧向量。

本地模式下执行 `reencode`、`drop` 前先停掉服务，见[部署与并发](#部署与并发)。

## 开发

```bash
cd services/encoder
uv run ruff check . && uv run ruff format --check .
uv run encoder openapi > docs/openapi.json   # 改了接口后
```
