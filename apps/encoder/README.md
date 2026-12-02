# 编码服务

skillroute 里负责向量相关一切的服务：编码技能和扩展问法、保存向量、在调用方可见的范围内检索、残差相似度、近似重复、换模型。入库服务写入，Hub 检索。设计见 [检索与模型层.md](../../docs/layers/检索与模型层.md#编码服务)。

## 依赖

| 依赖 | 用途 |
|---|---|
| 召回模型 | 云端 embedding API，兼容 OpenAI 的 `/v1/embeddings`，如百炼、硅基流动、OpenAI；用 openai SDK 调用 |
| Qdrant | 保存向量和过滤字段。中心部署连 Qdrant 服务，个人模式用 qdrant-client 的本地模式 |

主要的库：FastAPI、pydantic、PyYAML、Typer、openai、qdrant-client、numpy。

## 代码结构

遵循仓库的[服务目录结构](../../AGENTS.md#服务目录结构)：

```
src/encoder/
├── main.py           命令行：serve、reencode、drop、openapi
├── api/              登记接口和错误状态码、处理函数、异常映射为 problem+json、按接口约定整理契约
├── models/           请求与响应模型
├── services/         应用服务：写入、检索、查重、相似度、换模型
├── domain/           技能、访问范围、命中结果、拼接规则、残差相似度；所有者和路径前缀从 URI 推出
├── repositories/     Qdrant 存储、过滤与检索
├── clients/          召回模型的配置和客户端
└── app/              配置、组装各层、创建 FastAPI 应用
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
| `qdrant` | `{path: qdrant}` | 传给 `AsyncQdrantClient` 的参数。连服务用 `host`、`prefer_grpc`、`api_key`，本地模式用 `path` |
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

- `query` 怎么填见[拼接规则](../../docs/layers/检索与模型层.md#拼接规则)。
- httpx 会读取系统代理和 `HTTP(S)_PROXY`。召回模型和 Qdrant 不该走代理时，把它们的地址加进 `NO_PROXY`。

## 运行

在仓库根目录安装依赖，再在本目录运行：

```bash
uv sync --all-packages
cd apps/encoder
uv run encoder serve --host 0.0.0.0 --port 8100 --workers 4
```

## 部署与并发

- 编码服务无状态（见[多实例与并发](../../docs/layers/检索与模型层.md#多实例与并发)），可以开多个实例放在负载均衡后面，连同一个 Qdrant 服务；单机用 `--workers` 开多个进程，通常等于 CPU 核数。
- 本地模式（`qdrant` 用 `path`）同一时间只允许一个进程打开数据目录，只用于个人模式。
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
cd apps/encoder
uv run ruff check . && uv run ruff format --check .
uv run encoder openapi > docs/openapi.json   # 改了接口后
```
