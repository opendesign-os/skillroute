# 编码服务

skillroute 里负责向量相关一切的服务：编码技能和扩展问法、保存向量、在调用方可见的范围内检索、残差相似度、近似重复、换模型。入库服务写入，Hub 检索。设计见 [检索与模型层.md](../../docs/layers/检索与模型层.md#编码服务)。

## 依赖

| 依赖 | 用途 |
|---|---|
| 召回模型 | 云端 embedding API，兼容 OpenAI 的 `/v1/embeddings`，如百炼、硅基流动、OpenAI；用 openai SDK 调用 |
| Qdrant | 保存向量和过滤字段；检索时在 HNSW 内部过滤，按技能分组取最高分。中心部署连 Qdrant 服务，个人模式和测试用 qdrant-client 的本地模式 |

主要的库：FastAPI、pydantic-settings、Typer、openai、qdrant-client、numpy。

## 代码结构

遵循仓库的[服务目录结构](../../AGENTS.md#服务目录结构)：

```
main.py                        命令行：serve、reencode、drop、openapi，组装各层
src/
├── api/
│   ├── routes/router.py       登记接口
│   ├── controllers/           写入与删除、检索与查重、健康检查
│   ├── middlewares/errors.py  把异常映射为 HTTP 状态码
│   └── dependencies/          当前的编码服务实例、技能路径
├── domain/
│   ├── entities/skill.py      技能
│   ├── value_objects/         访问范围、命中结果；所有者和路径前缀从 URI 推出
│   └── services/              拼接规则、残差相似度
├── schemas/                   请求与响应模型
├── services/encoder.py        应用服务：写入、检索、查重、相似度、换模型
├── repositories/vectors.py    Qdrant 存储、过滤与检索
├── infrastructure/external/   召回模型客户端
└── core/                      配置、创建 FastAPI 应用
docs/openapi.json              接口契约，从代码生成
tests/                         全部测试
```

## 接口

契约见 [docs/openapi.json](docs/openapi.json)；服务运行时可在 `/docs` 在线调试。

| 接口 | 调用方 | 作用 |
|---|---|---|
| `PUT /skills/{skill}` | 入库服务 | 写入技能：编码技能和扩展问法，保存向量和过滤字段 |
| `PATCH /skills/{skill}` | 入库服务 | 更新可见性 |
| `DELETE /skills/{skill}` | 入库服务 | 删除技能 |
| `POST /duplicates` | 入库服务 | 查近似重复，只查不写 |
| `POST /search` | Hub | 在调用方可见的范围内检索技能 |
| `POST /similarity` | Hub | 候选技能两两之间的残差相似度 |
| `GET /health` | 运维 | 默认模型、有向量的模型和技能数 |

- `{skill}` 是去掉 `skill://` 的技能 URI，整体 URL 编码，如 `PUT /skills/acme%2Fbilling%2Frefunds`；所有者取 URI 首段。
- 请求可带 `model` 指定模型，默认用默认模型。
- 错误按 RFC 9457 返回 `application/problem+json`，结构与入库服务相同：请求校验失败 422（`errors` 里逐条列出问题），未配置的模型 404，召回模型或 Qdrant 调用失败 502。

## 配置

都用环境变量，前缀 `ENCODER_`：

| 变量 | 默认值 | 说明 |
|---|---|---|
| `ENCODER_MODELS` | 无，必填 | 召回模型列表（JSON），字段见下表 |
| `ENCODER_MODEL` | 列表里第一个 | 默认模型 |
| `ENCODER_QDRANT` | `{"path": "qdrant"}` | 传给 `AsyncQdrantClient` 的参数（JSON）。连服务用 `{"host": "qdrant", "prefer_grpc": true, "api_key": "…"}`，本地模式用 `{"path": "目录"}` |
| `ENCODER_COLLECTION` | int8 量化常驻内存、段超过 1MB 建 HNSW、带过滤的检索也走 HNSW | 新建集合的参数（JSON），字段同 Qdrant 的 `create_collection`，启动时校验；设置后整体替换默认值，见[部署与并发](#部署与并发) |
| `ENCODER_DUPLICATE` | `0.95` | 近似重复的相似度阈值 |
| `ENCODER_CACHE` | `10000` | 查询向量缓存条数 |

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

```bash
export ENCODER_MODELS='[{"name": "text-embedding-v4", "url": "https://dashscope.aliyuncs.com/compatible-mode/v1", "key": "sk-…"}]'
export ENCODER_QDRANT='{"host": "qdrant", "prefer_grpc": true}'
```

- `query`：模型要求查询带指令时（如 Qwen3-Embedding 系列），按服务商文档逐字填写，否则分数会偏；不需要指令的模型保持 `{text}`。
- httpx 会读取系统代理和 `HTTP(S)_PROXY`。召回模型和 Qdrant 不该走代理时，把它们的地址加进 `NO_PROXY`。

## 运行

在仓库根目录安装依赖，再在本目录运行：

```bash
uv sync --all-packages
cd apps/encoder
uv run main.py serve --host 0.0.0.0 --port 8100 --workers 4
```

## 部署与并发

- 编码服务无状态，可以开多个实例放在负载均衡后面；单机用 `--workers` 开多个进程，通常等于 CPU 核数。
- 多个实例连同一个 Qdrant 服务。本地模式只支持单进程，只用于个人模式和测试。
- 连 Qdrant 用 gRPC（`"prefer_grpc": true`）：高并发下比 REST 快，也更稳定。REST 默认最多 100 个连接，用 REST 时要调大 `pool_size`。
- Windows 上压测时，gRPC 异步客户端在高并发写入下出现过卡住，Windows 开发机用 REST。
- `ENCODER_COLLECTION` 的默认值针对读多写少的检索负载，在新建集合时生效：

```json
{"quantization_config": {"scalar": {"type": "int8", "always_ram": true}},
 "hnsw_config": {"full_scan_threshold": 100},
 "optimizers_config": {"indexing_threshold": 1000}}
```

- Qdrant 集群在这里加分片数和副本数，如 `"shard_number": 2, "replication_factor": 2`，副本分摊读请求。设置时要带上上面的默认项，否则会被整体替换掉。
- 吞吐上限通常在召回模型服务商的限流。同一文本的并发请求只调用一次；被限流时按 `retries` 退避重试。

## 换模型

1. 把新模型加进 `ENCODER_MODELS`，重启服务。
2. `uv run main.py reencode <新模型>`：用保存的输入文本重新编码全部技能，与默认模型的向量并存。此后的写入同时写两份；重新编码期间漏掉的变化会自动补齐。
3. 检索请求带 `"model": "<新模型>"` 做评测。
4. 通过后把 `ENCODER_MODEL` 改为新模型，重启各实例。
5. `uv run main.py drop <旧模型>` 删除旧向量，再把旧模型移出 `ENCODER_MODELS`。

## 开发

```bash
cd apps/encoder
uv run pytest
uv run ruff check . && uv run ruff format --check .
uv run main.py openapi > docs/openapi.json   # 改了接口后
```

测试用 Qdrant 内存模式和模拟的召回模型接口，不需要外部服务。
