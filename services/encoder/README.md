# 编码服务

skillroute 里负责向量相关一切的服务：编码技能和扩展问法、保存向量、在调用方可见的范围内检索、残差相似度、近似重复、换模型。入库服务写入，路由服务检索。设计见 [检索与模型层.md](../../docs/layers/检索与模型层.md#编码服务)。

## 依赖

| 依赖 | 用途 |
|---|---|
| 召回模型 | 云端 embedding API，OpenAI 格式的 `/v1/embeddings`，如百炼、硅基流动、OpenAI；用 openai SDK 调用 |
| Qdrant | 保存向量和过滤字段，连 Qdrant 服务 |
| OpenTelemetry 后端 | 可选：Collector 或兼容 OTLP 的后端（如 Langfuse），接收链路、指标和日志，见[可观测.md](../../docs/layers/可观测.md) |

主要的库：FastAPI、pydantic、PyYAML、Typer、openai、qdrant-client、numpy、Werkzeug（只用来解析 `Accept-Language`）；遥测用 FastAPI 自带的 OpenTelemetry 支持（`fastapi[opentelemetry]`）和 httpx、gRPC、logging、openai-v2 的插桩，版本和原因见[可观测.md](../../docs/layers/可观测.md#各服务记什么)。

## 代码结构

遵循仓库的[服务目录结构](../../AGENTS.md#服务与客户端程序)：

```
src/encoder/
├── main.py           命令行：serve、reencode、drop、openapi
├── api/              登记接口和错误状态码、处理函数、异常映射为 problem+json 并按 Accept-Language 本地化（语言包在 locales/）、按接口约定整理契约
├── models/           请求与响应模型
├── services/         应用服务：写入、检索、查重、相似度、换模型
├── domain/           技能、访问范围、命中结果、拼接规则、残差相似度；所有者和路径前缀从 URI 推出
├── repositories/     Qdrant 存储、过滤与检索
├── clients/          召回模型的配置和客户端
└── app/              配置、组装各层、创建 FastAPI 应用、开启遥测的插桩和日志格式
docs/openapi.json     接口契约，从代码生成
```

## 接口

接口、调用方、请求示例和 `model` 参数见[检索与模型层.md](../../docs/layers/检索与模型层.md#接口)，契约见 [docs/openapi.json](docs/openapi.json)；服务运行时可在 `/docs` 在线调试。

## 配置

配置文件默认是当前目录的 `encoder.yaml`（`--config` 指定其他文件），写错的字段名会报错。文件里有 API key，部署时按密钥文件挂载。

```yaml
models:
  - name: text-embedding-v4
    url: https://dashscope.aliyuncs.com/compatible-mode/v1
    key: sk-…
qdrant:
  host: qdrant
  prefer_grpc: true
```

| 字段 | 默认值 | 说明 |
|---|---|---|
| `models` | 无，必填 | 召回模型列表，字段见下表 |
| `model` | 列表里第一个 | 默认模型 |
| `qdrant` | `{}`，即本机的 `localhost:6333` | 传给 `AsyncQdrantClient` 的参数，如 `host`、`port`、`prefer_grpc`、`api_key` |
| `collection` | 见[部署与并发](#部署与并发) | 新建集合的参数，字段同 Qdrant 的 `create_collection`，启动时校验；设置后整体替换默认值 |
| `duplicate` | `0.95` | 近似重复的相似度阈值 |
| `cache` | `10000` | 查询向量缓存条数 |

模型字段：

| 字段 | 默认值 | 说明 |
|---|---|---|
| `name` | 必填 | 模型名，即接口里的 `model`，也是 Qdrant 集合名 |
| `url` | 必填 | 接口地址，如百炼的 `https://dashscope.aliyuncs.com/compatible-mode/v1` |
| `model` | 同 `name` | 调用接口时传的模型 ID |
| `key` | 空 | API key |
| `query` | `{text}` | 查询模板：扩展问法和请求按它拼接，`{text}` 换成文本前 2000 字 |
| `timeout` | `30` | 单次调用超时（秒） |
| `retries` | `2` | 失败重试次数，限流（429）也会按服务商要求退避重试 |
| `batch` | `10` | 单次请求的文本数，不能超过服务商的上限 |
| `concurrency` | `4` | 同时发往服务商的请求数上限，超出的批次排队 |

- `query` 怎么填见[拼接规则](../../docs/layers/检索与模型层.md#拼接规则)。
- httpx 会读取系统代理和 `HTTP(S)_PROXY`。召回模型和 Qdrant 不该走代理时，把它们的地址加进 `NO_PROXY`。
- 遥测不写在配置文件里，只读 OpenTelemetry 的标准环境变量，由 FastAPI 在每个 worker 启动时配置：设了 `OTEL_EXPORTER_OTLP_ENDPOINT` 或某种信号专用的导出地址才导出这种信号，协议只支持 `http/protobuf`，服务名默认 `skillroute-encoder`，规则见[可观测.md](../../docs/layers/可观测.md#配置)。uvicorn 的启动、访问和错误日志写到 stderr，带 `trace_id`、`span_id`，配了日志的导出地址时同时按 OTLP 导出。

## 运行

在仓库根目录安装依赖，再在本目录运行：

```bash
uv sync --all-packages
cd services/encoder
uv run encoder serve --host 0.0.0.0 --port 8100 --workers 4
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
- 镜像：在仓库根目录 `docker build -f services/encoder/Dockerfile .`，按 uv 的多阶段做法把虚拟环境装好再拷进 python slim，以 nobody 运行。用 [docker/compose.yaml](../../docker/compose.yaml) 部署时，配置文件是 `docker/encoder.yaml`，按[配置](#配置)的示例写。

## 换模型

原理见[检索与模型层.md](../../docs/layers/检索与模型层.md#换模型)。

1. 把新模型加进配置的 `models`，重启服务。
2. `uv run encoder reencode <新模型>`：用保存的输入文本重新编码全部技能，与默认模型的向量并存，期间不用停止写入。
3. 检索请求带 `"model": "<新模型>"`，按[评测与门禁](../../docs/layers/路由层.md#评测与门禁)跑评测并回放历史请求。
4. 通过后把配置的 `model` 改为新模型，重启各实例。
5. `uv run encoder drop <旧模型>` 删除旧向量，再把旧模型移出 `models`。

本地模式下执行 `reencode`、`drop` 前先停掉服务，见[部署与并发](#部署与并发)。

## 开发

```bash
cd services/encoder
uv run ruff check . && uv run ruff format --check .
uv run encoder openapi > docs/openapi.json   # 改了接口后
```
