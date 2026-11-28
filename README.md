# skillroute

skillroute 通过 MCP 提供 Agent Skills：从大型技能库里为每个任务挑出合适的技能交付给 Agent，并在受控的位置执行技能里的脚本。

| 目录 | 内容 |
|---|---|
| [docs/](docs/README.md) | 设计文档：总体架构、关键决策、代码结构和各层设计 |
| [apps/encoder/](apps/encoder/README.md) | 编码服务：向量的编码、存储、检索、相似度、近似重复、换模型 |

目录约定见[代码结构](docs/README.md#代码结构)。Python 项目用 [uv](https://docs.astral.sh/uv/) 管理：在根目录执行 `uv sync --all-packages` 安装依赖，各服务的运行和测试命令见各自的 README。
