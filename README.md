# skillroute

skillroute 通过 MCP 提供 Agent Skills：从大型技能库里为每个任务挑出合适的技能，按 MCP Skills 扩展（SEP-2640）交付给 Agent，并在受控的位置执行技能里的脚本。

本文是项目的总文档；架构每一层的详细设计在 [layers/](layers/) 下单独成文。

> 文中的 “jestatsio/skillroute” 是被分析的开源项目，和本项目同名但没有关系。

## 目录

- [总体架构](#总体架构)
- [设计原则](#设计原则)
- [关键决策](#关键决策)
- [最佳实践](#最佳实践)
- [调研结论](#调研结论)：开源方案对比、SkillRouter 与 jestatsio/skillroute、MCP 规范
- [实施路线](#实施路线)
- [术语](#术语)
- [文档约定](#文档约定)
- [来源](#来源)

## 总体架构

![总体架构](images/总体架构.svg)

| 层 | 位置 | 职责 | 详细设计 |
|---|---|---|---|
| 宿主层 | 用户侧 | Claude Code、Codex、Cursor、Web Agent；支持 hook 的宿主可在提交 prompt 时注入路由结果 | [宿主层.md](layers/宿主层.md) |
| 协议层 | MCP | 兼容工具 route / load / read / run / feedback；标准 Skills 扩展；stdio 与 Streamable HTTP + OAuth | [协议层.md](layers/协议层.md) |
| 边缘层 | 本地，可选 | 只读缓存、上下文信号、批准存储、代理访问 Hub、离线降级 | [边缘层.md](layers/边缘层.md) |
| 路由层 | Hub | L0 显式 → 预过滤 → L1 混合召回 → L2 正文重排 → L3 决策 | [路由层.md](layers/路由层.md) |
| 检索与模型层 | Hub | lexicon、grams、向量索引、召回模型、重排模型 | [检索与模型层.md](layers/检索与模型层.md) |
| 执行层 | Edge + Hub | 位置决策；本地沙箱、远端沙箱、宿主 shell、外部服务 | [执行层.md](layers/执行层.md) |
| 数据层 | Hub | 内容层、元数据层、派生层、运行记录 | [数据层.md](layers/数据层.md) |
| 入库层 | 离线 | 技能源 → 检查与校验 → 写入 → 审核与发布 → 构建派生索引 | [入库层.md](layers/入库层.md) |

贯穿各层：

- 治理与可观测：路由记录、使用反馈、分阶段评测、调参、校准、技能库健康统计、宿主接入清单。
- 安全：来源标注、内容绑定批准、禁止隐式本地执行、`allowed-tools` 默认无效、缓存校验与隔离、读取限定在技能目录、签名与审核、依赖锁定。

### 组件与部署

| 组件 | 部署 | 职责 |
|---|---|---|
| Hub | 中心服务 | 入库、存储、路由、远端执行、路由记录；对外提供 Streamable HTTP MCP |
| Edge | 开发机本地进程 | 对宿主是 stdio MCP 服务，对 Hub 是 MCP 客户端；缓存、上下文信号、批准、本地执行、离线降级 |

Edge 和 Hub 是同一份代码的两种角色。

| 部署形态 | 组成 | 可用执行位置 |
|---|---|---|
| 个人本地 | 只有 Edge，Hub 的各层内嵌在 Edge 中 | 宿主 shell、本地沙箱 |
| 团队 / 企业（推荐） | Hub + 每台开发机一个 Edge | 全部 |
| 无本地环境（Web Agent） | 直连 Hub | 远端沙箱、外部服务 |

两条主路径：

- 请求路径：宿主 → MCP → Edge → Hub 路由 → 检索 → 数据，返回推荐、反问或不推荐。
- 执行路径：`run` → 位置决策 → 本地沙箱 / 远端沙箱 / 宿主 shell / 外部服务。

### 思想来源

| 来源 | 借鉴内容 |
|---|---|
| SkillRouter（arXiv 2603.22455） | 正文参与召回与重排、两段式检索、0.6B 模型与文本格式、评测指标与数据格式 |
| jestatsio/skillroute | 存储与迁移框架、规范校验、摘录抽取、路由记录与统计、调参、宿主接入清单 |
| MCP Skills 扩展（SEP-2640） | `skill://` URI、skills/list 与 skills/get、内容绑定批准、禁止隐式执行、缓存规则 |
| sandbox-runtime | 本地沙箱（bubblewrap / Seatbelt + 域名白名单代理） |
| 其他论文与项目 | 扩展问法（Toollery）、多技能去冗余（DSR）、关系只用于排序（arXiv 2608.06196）、显式“不推荐”与反例评测（lparuchuru-titan、coderdoctor97）、Hook 推送与采纳率学习（hussi9） |

## 设计原则

- 选得准：技能正文参与向量召回和重排；没有合适的技能时明确返回“不推荐”；需要多个技能时选互补的一组。
- 不占上下文：宿主上下文里只放几个 MCP 工具定义，不再列出全部技能。
- 符合标准且今天可用：同时提供 MCP Skills 扩展和普通工具两套接口。
- 执行可控：脚本在哪执行由策略决定，默认最小权限，全程审计。
- 内容不可变：技能文件按 sha256 寻址，版本不可修改，发布和回滚只移动指针。

## 关键决策

推翻某条决策时先改这里，再同步对应的层文档。

| # | 决策 | 原因 | 放弃的方案 | 详细设计 |
|---|---|---|---|---|
| 1 | 协议面两套：标准 Skills 扩展 + 兼容工具 | 扩展已定稿，但主流宿主还没实现 | 只做其中一套 | [协议层.md](layers/协议层.md) |
| 2 | MCP 服务进程内常驻（Python SDK） | jestatsio/skillroute 每次调用都起新进程，延迟随规模上升 | TS 包装 + 子进程桥接 | [协议层.md](layers/协议层.md#实现) |
| 3 | 技能身份用 `skill://` URI，版本号单独记录 | URI 稳定，以后可直接交给宿主；ID 含内容哈希会导致每次修改身份都变 | ID 含内容哈希 | [数据层.md](layers/数据层.md#标识与版本) |
| 4 | 内容按 sha256 寻址，版本不可变，发布 = 移动通道指针 | 自动去重、瞬时回滚、批准能绑定具体内容 | 原地覆盖文件 | [数据层.md](layers/数据层.md#内容层) |
| 5 | git 只做创作来源 | git 对象哈希带头部，不等于 SEP-2640 要求的原始字节 sha256 | 直接从 git 分发 | [入库层.md](layers/入库层.md#技能来源) |
| 6 | 不跨租户去重 | 防止通过“文件已存在”推断其他租户的内容 | 全局去重 | [数据层.md](layers/数据层.md#内容层) |
| 7 | 不支持嵌套技能 | 嵌套会让同一个文件属于两个技能的不同版本 | 按规范支持嵌套 | [入库层.md](layers/入库层.md#检查与校验) |
| 8 | 个人模式先做快照再索引 | 避免列清单和读文件之间文件被改动；回滚瞬时 | 直接索引原目录 | [入库层.md](layers/入库层.md#个人模式) |
| 9 | 三路召回（jieba BM25 + trigram + 向量），用 RRF 合并 | 实测 FTS5 默认分词器对中文失效，trigram 搜不到 2 字词；各路分数尺度不同 | 单一通道；分数直接相加 | [检索与模型层.md](layers/检索与模型层.md#中文分词) |
| 10 | 正文用于向量召回和重排，不进关键词索引 | 大库里正文是区分相似技能的关键信号；关键词匹配全文会让无关请求误触发 | 不用正文；正文进关键词索引 | [检索与模型层.md](layers/检索与模型层.md#lexicon) |
| 11 | 按期望代价做三态决策 | 阈值有业务含义；非交互宿主自动退化为两态 | 固定经验阈值 | [路由层.md](layers/路由层.md#代价决策) |
| 12 | 多技能用残差相似度区分互补和替代 | 避免相似技能占满名额；二选一时反问 | 直接取 top-k | [路由层.md](layers/路由层.md#多技能与排序) |
| 13 | 技能关系只用于排序 | 研究表明关系图扩大不了召回范围 | 用关系图做召回 | [路由层.md](layers/路由层.md#多技能与排序) |
| 14 | 反问问题用模板生成 | 不增加延迟、文字可控；基础协议已弃用 Sampling | 让 LLM 生成 | [路由层.md](layers/路由层.md#多技能与排序) |
| 15 | 脚本执行位置由策略决定，优先沙箱，宿主 shell 只做兜底；未审核技能和没有 Edge 的调用方只在远端执行 | SEP-2640 禁止未经批准的本地执行；宿主 shell 和本地沙箱都依赖 Edge 的缓存与批准 | 一律在宿主本地执行 | [执行层.md](layers/执行层.md#位置决策) |
| 16 | 脚本声明放在独立的 scripts.yaml | Agent Skills 的 `metadata` 只允许字符串键值对 | 写进 frontmatter | [执行层.md](layers/执行层.md#scriptsyaml) |
| 17 | 本地沙箱复用 sandbox-runtime | 覆盖 Linux 和 macOS，自带域名白名单代理 | 自研沙箱 | [执行层.md](layers/执行层.md#沙箱) |
| 18 | 文档：总文档一份 + 每层一份；图片只存 SVG | 便于整体阅读；SVG 体积小、可改文字、能看 diff | 按主题拆成多份；SVG 和 PNG 都存 | [文档约定](#文档约定) |

## 最佳实践

从开源项目对比、论文和 MCP 规范中总结出的做法。括号里是依据，见[调研结论](#调研结论)。

### 按规模选方案

| 技能规模 / 场景 | 建议 |
|---|---|
| 少于 30 个 | 用宿主原生的渐进式披露即可，把精力放在描述质量上 |
| 30–200 个，单一宿主 | 分组路由（chrishan17：21 个描述合并成 1 个），或只显示名字 + 向量检索（skill-search：每轮 7,267 → 887 tokens） |
| 200 到几千个，多宿主或团队 | 混合检索 + “不推荐”判断 + 评测门禁，即本项目的路由层 |
| 上万个、技能高度相似 | 召回 + 读正文重排（SkillRouter），加离线问法扩展（Toollery）和多技能去冗余（DSR） |
| 需要强制先加载技能 | Hook 预路由，并对高风险任务分级强制（hussi9） |

### 编写技能

- description 写清“做什么 / 什么时候用 / 什么时候不用”。多数第三方技能缺少触发条件，装了也不会被调用（chrishan17）。
- 用户会说的任务短语写进触发段或 keywords；description 不要堆砌关键词，否则会被当成路由投毒处理。
- 关键的适用场景、步骤和必须遵守的规则放在正文开头：重排默认只读正文前 2000 字（SkillRouter），埋在正文后半段的规则容易被跳过（skillspec）。
- 名字 = 目录名 = URI 最后一段；不要嵌套技能。
- 控制体积：不超过 512 个文件、16 MiB；模型、数据集等大文件改为外部地址 + sha256。
- 有脚本就写 scripts.yaml：运行时、参数、工作区权限、网络白名单、密钥、超时。脚本用解释器调用，不依赖可执行位和软链接（SEP-2640 无法表达）。

### 治理技能库

- 先找再写：换三种说法都搜不到、内容是私有知识、而且已经重复出现两次以上，才新建技能（cangurel81）。
- 清理副本：翻译和镜像目录会把一个技能变成多个，曾有 966 个里 651 个是副本（cangurel81）。
- 定期看三张清单：描述过短无法路由的、从未被推荐的、描述互相抢的（jestatsio/skillroute 的 stats、hussi9 的采纳率）。
- 未审核的技能不参与自动推荐，只能显式点名。
- 用元数据覆盖修正第三方技能的路由信息，不改它的源文件（jestatsio/skillroute 的 overlay）；下发给宿主的 frontmatter 必须保持原样（SEP-2640）。

### 路由

- “不推荐”是正式输出，阈值由期望代价推出（lparuchuru-titan、coderdoctor97）。
- 先保召回再求精度：Recall@50 漏掉的技能，后面补不回来。
- 正文用于向量召回和重排，不进关键词索引：关键词匹配全文会误触发（lparuchuru-titan：0/10 → 3/10），而大库里正文是关键信号（SkillRouter：隐藏正文下降 37–44 个百分点）。
- 中文：jieba 预分词 + trigram 兜底 + 多语言向量；不要用按空格分词或 FTS5 默认分词器。
- 多技能是选一组互补的技能：区分“两个都要”和“二选一”，不要直接取 top-k（DSR）。
- 关系图只用来排顺序，不用来召回（arXiv 2608.06196）。
- 置信度要校准；换模型或正文片段策略后重新拟合。
- 能推送就推送：支持 hook 的宿主在提交 prompt 时注入路由结果；只能拉取时，在工具描述和服务器说明里写清“先路由”（hussi9、skills-mcp）。

### 评测

- 查询不能照着技能描述写，作者自写的查询会让 hit@5 虚高最多 44 个百分点（arXiv 2608.06196）。
- 评测集要包含：反例（不该推荐任何技能）、多技能请求、换了说法的请求、中文请求。
- 分阶段看指标：Recall@50、Hit@1、FullCoverage@3、ECE、三种决策的混淆矩阵。
- 改配置或换模型前回放历史请求，门禁不过不上线（jestatsio/skillroute 的 golden eval 与网格调参）。
- 用线上反馈持续补充评测集：采纳率、推荐后被忽略、反问后的选择（hussi9）。

### 交付与执行

- MCP 下发的技能一律当不可信输入，并标明来源服务器（SEP-2640）。
- 批准绑定具体内容（全部 URI + digest）和执行位置，内容一变就重新批准（SEP-2640）。
- 脚本默认在沙箱里执行；未审核的技能只在远端沙箱执行；密钥由执行器注入，不进模型上下文。
- 缓存按 digest 寻址、每次读取都校验，缓存目录不放在技能扫描路径里（SEP-2640）。
- digest 不是安全保证，要对版本签名；锁定已审核的技能内容，防止审核后被改（jestatsio/skillroute 的 toolprint）。
- 解压只在服务端做，宿主只拿单个文件（SEP-2640 删掉打包分发的原因）。

## 调研结论

调研时间 2026-11。开源项目数据来自 README 和论文摘要，未复现；SkillRouter 和 jestatsio/skillroute 另做了代码级核对。

### 开源方案对比

原生做法（Anthropic Agent Skills 的渐进式披露）：name + description 常驻上下文 → 命中后读 SKILL.md → 按需读附件，路由完全由模型完成。技能变多后的问题（项目自述数据）：

| 问题 | 数据 |
|---|---|
| token 开销 | 291 个技能每次会话约 22,600 tokens（hussi9）；117 个技能每轮约 7,267 tokens（skill-search） |
| 不触发 | 装了 291 个，调用过 80 个，上个月只用了 32 个（hussi9） |
| 目录污染 | 966 个 SKILL.md 中 651 个是翻译或镜像副本（cangurel81） |
| 出错没人发现 | 路由失效两个月无人察觉（hussi9） |

架构分类：

| 类型 | 在哪决策 | 代表 |
|---|---|---|
| 元技能 | 模型上下文内 | Liber1917、devansh0703 |
| 分层聚合 | 安装期 | chrishan17、modiqo/skillspec（router 模式） |
| 检索服务（模型主动调用） | 工具调用时 | lparuchuru-titan、coderdoctor97、jestatsio/skillroute、各类向量 MCP |
| Hook 预路由（宿主推送） | 第一次工具调用前 | hussi9 |
| 学习型检索（研究） | 服务端 | SkillRouter、Toollery、DSR |

对比矩阵：

| 项目 | 匹配方式 | 索引内容 | 输出 | 能否“不推荐” | 接入方式 | 依赖 |
|---|---|---|---|---|---|---|
| Liber1917/skill-router | LLM 读规则表 | 路由规则 | 技能或流水线 | 否 | SKILL.md | 无 |
| devansh0703/skill-router | LLM 实时比对 | name + description | 前 1–3 个 | 否 | SKILL.md + shell | 无 |
| chrishan17/skill-router | 宿主原生 + 分组描述 | 合成的描述 | 组 → 子技能 | 靠“何时不用” | SKILL.md | Python |
| lparuchuru-titan/skill-router | IDF 加权关键词 | name + description + keywords | 待加载集合 | 低于阈值返回 `[]` | MCP + 可选 hook | Node 18 |
| coderdoctor97/Skill-Router | 结构化打分 | manifest | 三态 + 有序计划 | 是 | SKILL.md + CLI | Python 标准库 |
| jestatsio/skillroute | 词法 + 检索后端 + 仓库语言 + 关系 | 摘录（不含正文） | 排序 + 置信度 + 依据 | 只能标记反问 | MCP 等 6 种 | Python + Node |
| hussi9/skill-router | 选择器模型 → 词法 → 小模型裁决 | 适用场景、关键词、项目别名 | 路由卡 | 低于 0.8 静默 | Claude Code hooks | Python + 可选 API |
| sowhan/skill-search | 向量 | 完整描述 | top-k | 阈值 | MCP + 只显示名字 | fastembed |
| Jignesh-Ponamwar/skills-mcp | 向量 | 描述 + 触发词 | top-k + 分数 | 校准阈值 | 远程 MCP | Cloudflare + Qdrant |
| ptbsare/skillsearch-mcp-server | 向量 | SKILL.md 内容 | top-k + 文件清单 | 阈值 0.3 | MCP | Postgres + pgvector |
| bobmatnyc/mcp-skillset | 向量 + 知识图谱 | 技能 + 依赖图 | 推荐 | 未提供 | MCP | Python |
| K-Dense-AI/claude-skills-mcp | 向量 | 技能描述 | top-k | 未提供 | MCP（已停止维护） | PyTorch |
| SkillRouter | 召回 + 重排模型 | 全部字段，含正文 | 排序 | 否 | 无（研究发布） | PyTorch |

各项目值得借鉴的点：

- Liber1917：组合语义（pipeline / parallel / compose）；本地没有匹配时用 `npx skills find` 远程查找。
- devansh0703：要求把 SKILL.md 真正读进上下文，而不是只报个名字。
- chrishan17：分组后子技能设 `disable-model-invocation: true`，21 个描述合并成 1 个（约 400 tokens）。
- lparuchuru-titan：自带消融实验，加入正文后误触发从 0/10 升到 3/10；换说法的 12 条请求里 4 条无结果、8 条选错，是关键词匹配的上限。
- coderdoctor97：use_when / not_when 边界声明，route / ambiguous / no_route 三态。
- cangurel81：技能库健康检查，按 locale 目录和 SHA-1 识别副本，标出过短的描述。
- jestatsio/skillroute：工程骨架，包括宿主清单、路由记录、统计、规范校验、内容锁定。
- hussi9：Hook 推送、项目路由、分级强制、子代理继承路由、按采纳率自学习。
- skill-search：只显示名字 + 检索，117 个技能每轮 7,267 → 887 tokens。
- skills-mcp：远程注册中心交付，只嵌入描述和触发词；需要在项目根目录放主技能来约束模型。
- skillsearch-mcp-server：从 embedding 接口自动探测向量维度，换模型时自动重建。
- mcp-skillset：prompt 注入检测和仓库信任分级。
- K-Dense：停更原因是主流宿主已原生支持 skills，“用 MCP 转发技能”本身不再必要；大型技能库的路由仍有价值。

论文：

| 论文 | 结论 |
|---|---|
| SkillRouter（arXiv 2603.22455） | 约 8 万技能、高重叠场景下，隐藏正文使准确率下降 37–44 个百分点；1.2B 召回 + 重排 Hit@1 74.0% |
| Toollery（arXiv 2609.22218，EMNLP 2026） | 离线为每个技能生成用户问法并建索引，在线只给模型 top-K，提高召回 |
| DSR（arXiv 2609.05824） | 多技能任务应选互补集合，用 DPP 做多样性重排 |
| Comparative Approaches（arXiv 2608.06196） | 690 个技能上混合检索 hit@5 为 73.5%；知识图谱在相同预算下低 11.2 个百分点；作者自写查询会让 hit@5 虚高最多 44 个百分点 |
| SkillOrchestra（arXiv 2602.19672） | 名字相近但问题不同：按技能能力在多个 Agent 之间路由，而不是挑选技能 |

关键取舍：

| 取舍 | 结论 |
|---|---|
| 拉取还是推送 | 拉取依赖模型记得调用；推送一定生效，但绑定宿主 |
| 是否用正文 | 关键词匹配时正文是噪声；万级高重叠库配训练过的模型时正文是关键信号 |
| 输出语义 | 成熟项目都把“不推荐”作为正式输出 |
| 多技能 | 本质是选一组互补的技能，不是取 top-k |
| 知识图谱 | 扩大不了召回范围，更适合表达依赖顺序 |
| 评测 | 查询必须换说法写，并包含反例 |
| 中文 | 按空格分词和 FTS5 默认分词器都失效，需要专门分词 + 多语言向量 |

技能是否要落到本地：

| 交付方式 | 代表 | 说明 |
|---|---|---|
| 装进宿主技能目录 | 多数项目 | 路由只决定加载哪个，加载靠宿主原生机制 |
| 放在本机但存在路由器自己的目录，经 MCP 返回 | lparuchuru-titan、mcp-skillset、K-Dense（本地后端） | 不占宿主技能列表 |
| 远程注册中心 | skills-mcp、SkillRouter 研究设定 | 本地只需要一条主技能指令；脚本执行仍需本地或远端执行环境 |

### SkillRouter 与 jestatsio/skillroute

基于 SkillRouter 2f0c69f（2026-06-25）和 jestatsio/skillroute a287deb（2026-10-13，v0.6.0）的静态阅读。行号中，jestatsio/skillroute 的文件在 `src/skillroute/` 下，SkillRouter 的在 `src/` 下。

| 维度 | SkillRouter | jestatsio/skillroute |
|---|---|---|
| 定位 | 研究：模型 + 基准 | 工程：本地路由服务 |
| 算法 | 召回模型 + 重排模型（各 0.6B） | 加权词重叠或 BM25 + 可选向量 + 仓库语言 + 关系分 |
| 是否用正文 | 用（召回读 8000 字符，重排读 2000 字符） | 不用，只用约 2.6K 字符的摘录 |
| 适用规模 | 约 8 万 | 几百到一两千 |
| 输出 | 排序列表 | 排序 + 置信度 + 理由 + 依据 + 反问 |
| 能否“不推荐” | 不能 | 只能标记反问 |
| 中文 | 只用英文微调，未验证 | 本地模式基本不可用 |
| 接入 Agent | 没有 | MCP、插件、15 个宿主 |
| 评测 | 75 条专家标注任务、12 项指标 | 3–4 条示例 + 网格调参 |
| 可观测 | 没有 | 路由记录、统计、可视化界面 |

结论：SkillRouter 解决“选得准”，jestatsio/skillroute 解决“接得进、看得见”。本项目用前者的算法和模型、后者的工程骨架，再补上中文分词、三态决策和执行层。

**SkillRouter**：论文的公开评测发布，包括评测脚本（约 660 行 Python）、基准、两个 0.6B 模型，没有训练代码。

| 项 | 内容 |
|---|---|
| 召回模型 | SkillRouter-Embedding-0.6B：基于 Qwen3-Embedding-0.6B 对比学习微调，Apache-2.0，英文 |
| 重排模型 | SkillRouter-Reranker-0.6B：基于 Qwen3-Reranker-0.6B listwise 微调，Apache-2.0，英文 |
| 基准 | 87 个任务（来自 SkillsBench），75 个计分（24 个单技能、51 个多技能）；Easy 池 78,361 个技能，Hard 池 79,141 个 |
| 指标 | nDCG@1/3/10、Hit@1、Precision@3、MRR@10、Recall@10/20/50、FullCoverage@3/5/10 |

```
query = 固定指令 + 任务描述[:2000]（common.py:44）
skill = "name | desc[:500] | body[:8000]"（run_open_model_eval.py:158）
  → 召回模型：左填充，取最后一个 token，L2 归一化（common.py:32-41, 122-140）
  → 与全部技能向量做矩阵乘法，取 top-20（:162, :182）
  → 重排：Qwen3 模板 + "name | desc[:500] | body[:2000]"，分数 = logit(yes) − logit(no)（:42-87，common.py:143-152）
```

- Hard 层干扰项的 ID 形如 `degraded/mesh-analysis_steps-removed_162`（删步骤 182 个、改约束 176 个），推断是正确技能的降级副本，只有正文不同，会放大“正文决定性”的结论。
- Hit@1 对多技能任务偏宽松，严格指标是 FullCoverage；基准里没有“不该推荐”的反例；查询是长任务说明，和交互式请求的分布不同。
- 每次运行都重新编码整个技能池，没有向量索引；加载模型时开了 `trust_remote_code`。
- 可复用：文本格式、重排模板和 yes/no 打分、`metrics.py`、评测数据格式、两个模型权重。

**jestatsio/skillroute**：Python 核心约 7.7K 行（路由相关约 1.7K 行）、测试约 5.3K 行，另有 TS 写的 MCP 服务、React 界面、15 个宿主清单。代码重心在接入和运营，不在算法。

```
入口层   CLI(cli.py)   MCP: index.ts → bridge.ts（每次调用都 spawn）→ cli.py bridge   UI(ui_server.py)
领域层   Router(routing.py) ─ Reranker(rerankers.py)   evals.py / tuning.py   analytics.py
检索层   RetrievalBackend(backends.py)：local-token | fts5(内存) | astra | langchain
数据层   Catalog(catalog.py) + migrations.py：SQLite（WAL，schema v2）
解析层   parser.py  spec.py  overlays.py
接入层   harnesses/*.toml + harnesses.py / harness_render.py / harness_setup.py / harness_doctor.py
```

路由打分（routing.py）：总分 = 0.5×词法 + 0.25×检索后端 + 0.15×仓库语言 + 0.10×关系；词法 = Σ 字段权重 × 命中词数 / 查询词数；置信度 = min(max(总分/2.5, 检索分×0.65), 0.99)；第一名低于 0.18，或前两名相差不到 0.025 时反问。

工程亮点：

- 宿主接入数据化：每个宿主一个 TOML，声明探测方式、配置路径和 6 种接入方式；`harness doctor` 会真的启动 MCP 服务来验证配置。
- 可观测：每次路由记录调用方和每个候选的分项得分；`stats` 能回答“哪些技能从没被推荐过”“哪些描述互相抢”“哪一项在主导排序”。
- 治理：Agent Skills 规范校验可作 CI 门禁；overlay 不改源文件就能修正元数据；按内容哈希去重；toolprint 锁定技能内容。
- 存储：WAL；迁移时 `BEGIN IMMEDIATE` 加锁并先备份，遇到更新版本的库拒绝打开；路由记录最多保留 2 万条，另有按天汇总。
- 核心只用 Python 标准库。

问题清单：

| # | 位置 | 问题 |
|---|---|---|
| 1 | backends.py:51 | 默认后端和词法项用同一套词重叠打分，“混合检索”实际是关键词算了两遍 |
| 2 | text.py:7 | 分词只认英文字母；FTS5 默认分词器把不带空格的中英文粘成一个词 |
| 3 | parser.py:191 | 只存摘录，正文不参与打分 |
| 4 | routing.py:292 | 关系分是固定加减分，与请求无关 |
| 5 | routing.py:280、rerankers.py:57 | 置信度是经验公式；外部重排不更新置信度 |
| 6 | routing.py:228 | 没有独立的“不推荐”结果 |
| 7 | bridge.ts:118、backends.py:206、catalog.py:753 | 每次调用起新进程；FTS 索引每个进程重建；每个技能多查两次库 |
| 8 | index.ts:24、cli.py:1064 | 工具参数暴露数据库路径和后端选择 |
| 9 | cli.py:1069 | bridge 不记录调用来自哪个宿主 |
| 10 | catalog.py:637 | record_outcome 没有调用方 |
| 11 | harness_render.py:440 | hook 模式调用的子命令不存在 |
| 12 | parser.py:302 | 技能 ID 含内容哈希，修改后身份就变了 |
| 13 | analytics.py:245 | 重复检测是 O(N²)，而且只认英文 |
| 14 | index.ts:84 | 只返回 JSON 文本，没有结构化输出 |

可复用：

| 模块 | 处理方式 |
|---|---|
| spec.py | 原样复用，加上 SEP-2640 的限制 |
| parser.py | 保留摘录抽取；改为完整文件清单、逐文件 digest、保留正文、用 URI 作身份 |
| catalog.py + migrations.py | 保留迁移框架、WAL、记录裁剪和按天汇总 |
| routing.py | 保留输出结构（理由、依据、分项得分、反问） |
| tuning.py | 保留网格调参写法，改为调 RRF k 和阈值 |
| harnesses/ | 原样复用，修复 hook 模式 |
| context.py | 原样复用，用在 Edge |

许可：两个项目的代码都是 MIT，SkillRouter 的模型权重是 Apache-2.0。

### MCP 规范

**Skills 扩展（SEP-2640）**：标识 `io.modelcontextprotocol/skills`，2026-09-13 定稿，扩展处于 Beta，写于基础协议 2026-07-28 之上。只规定发现和读取，技能格式本身交给 Agent Skills 规范。

| 方法 | 要求 |
|---|---|
| `skills/list` | 声明扩展就必须实现；大型、生成式或无法枚举的技能库可以返回空列表或部分列表；支持分页 |
| `skills/get` | 按 URI 返回单个技能条目，没有列出的技能也必须能查；不存在时返回 -32602 |
| `resources/read` | 读取技能文件，没有技能专属语义 |
| `resources/directory/read` | 可选；服务器声明 `directoryRead: true` 后才能调用，返回目录的直接子项 |

- URI 为 `skill://<技能路径>/<文件路径>`。技能路径最后一段必须等于 frontmatter 的 `name`，前面的段由服务器自定；首段不做 DNS 解析。
- 条目包含原样的 frontmatter 和完整的 resources 清单：每个文件的 URI、`sha256:` digest、字节数。生成式技能可以标为 `"resources": "dynamic"`。
- 每个技能最多 512 个文件、总大小 16 MiB。
- 服务器可以在 `server/discover` 的 instructions 里直接给出技能 URI。
- 用 `resources/read` 读到 SKILL.md 不等于加载技能：只有宿主自己的加载流程（校验 digest、走批准）才算加载。
- 嵌套技能只是外层技能的普通文件，单独启用需要重新征得用户同意。
- 删掉的功能：打包分发（tar / zip）。原因是解压攻击面太大（压缩炸弹、路径穿越、软链接逃逸、大小写和 Unicode 冲突覆盖 SKILL.md、setuid 位等），而且两种分发方式会造成兼容问题；代价是无法表达可执行位和软链接。

安全要求：

- 把 MCP 下发的技能内容当不可信输入；进入上下文时标明来源服务器，不能伪装成本地技能。
- 把 MCP 技能视为比远程工具调用风险更高的面：它能把服务器写的字节放到宿主上，并让模型去执行。
- 不允许隐式本地执行：执行技能里的脚本、frontmatter 声明的 hook，或正文要求的任何命令，都需要逐技能的用户批准。
- 资源读取限定在技能所属的服务器，跨服务器读取需要逐次批准；用宿主分配的标签识别服务器，不用服务器自报的名字。
- 按来源区分命名空间，同名技能不能互相覆盖，冲突时提示用户。
- MCP 来源技能的 `allowed-tools` 默认忽略，除非用户单独批准。
- 批准绑定内容：持久化的批准绑定到批准时的全部 URI 和 digest，任何变化都视为撤销；dynamic 技能无法绑定内容。
- digest 不是安全边界：没有签名，而且和内容来自同一个服务器。
- 缓存：要么只有宿主可写且不原地修改，要么每次读取都重算 sha256；缓存目录不能在任何本地技能扫描路径中；缓存内容永远按“来自 MCP”对待。

客户端支持（截至 2026-09）：

| 实现 | 状态 |
|---|---|
| MCP Inspector | 部分支持（v2.6.0 起） |
| fast-agent | 部分支持，第一个与 hf-mcp-server 端到端互通 |
| MCPJam Inspector | 部分支持 |
| ChatGPT 插件 | 部分支持，只在提交插件时导入静态快照 |
| Goose | 计划中 |
| Gemini CLI、Codex | 社区原型分支 |
| Claude Code | Anthropic 内部原型，未公开 |
| Cursor、VS Code Copilot、Windsurf | 未实现 |

- SDK：Python、TypeScript、Go、C# 官方 SDK 的支持都还在 PR 中（Python 为 python-sdk#3485）。
- 服务器：Hugging Face hf-mcp-server 已支持；GitHub 官方 github-mcp-server 只有演示分支。
- 社区服务器大多把技能包装成普通 MCP 工具，今天能在 Claude Code、Cursor 里用，但彼此不互通，也不是标准协议。

**基础协议 2026-07-28**：

| 变化 | 内容 |
|---|---|
| 无状态 | 取消 initialize 握手；协议版本、客户端能力、clientInfo 随每个请求的 `_meta` 发送；新增必须实现的 `server/discover` |
| MRTR | 服务器需要额外信息时返回 `resultType: "input_required"` 和 `inputRequests`，客户端重试时带上 `inputResponses`；取代服务器主动发起的 elicitation、sampling、roots 请求 |
| 扩展机制 | 能力声明新增 `extensions` 字段；tasks 成为 `io.modelcontextprotocol/tasks` 扩展，改为轮询 `tasks/get` |
| 缓存属性 | `server/discover`、`tools/list`、`resources/read` 等结果必须带 `ttlMs` 和 `cacheScope` |
| 弃用 | Roots、Sampling、Logging；HTTP+SSE 传输；OAuth 动态客户端注册 |

对本项目的影响：

| 结论 | 落在哪一层 |
|---|---|
| 两套接口；`skills/list` 只返回部分列表，大型技能库靠 `route` 给出 URI | [协议层.md](layers/协议层.md) |
| 无状态：会话信息由调用方传入；反问和批准走 MRTR | [协议层.md](layers/协议层.md#会话与状态) |
| 逐文件 sha256 清单、frontmatter 原样、缓存属性 | [数据层.md](layers/数据层.md) |
| 512 文件 / 16 MiB；只在服务端解压；不支持嵌套 | [入库层.md](layers/入库层.md) |
| 缓存规则、批准存储 | [边缘层.md](layers/边缘层.md) |
| 禁止隐式执行、`allowed-tools` 默认无效、批准绑定内容 | [执行层.md](layers/执行层.md) |
| 不依赖 Sampling：反问问题用模板生成 | [路由层.md](layers/路由层.md#多技能与排序) |

## 实施路线

按“先跑通最小闭环、再补齐能力、最后对齐标准和规模”分三期，每期以[路由评测门禁](layers/路由层.md#评测与门禁)作为验收依据。

| 领域 | P0 最小闭环 | P1 能力补齐 | P2 标准与规模 |
|---|---|---|---|
| 入库与数据 | 本地磁盘内容层 + SQLite；git 与本地目录导入；入库检查；versions / files / channels；发布触发派生索引 | 对象存储 + Postgres；上传与服务端安全解压；审核与扫描；yanked / revoked 与事件流；垃圾回收 | 签名与来源证明；按租户加密；CDN |
| 路由与检索 | 规范化、L0 显式、预过滤；lexicon + dense 两路 RRF；一次性 top-20 API 重排；校准 + 代价决策（单技能）；路由记录 | grams 通道；会话延续；多技能选择与排序；级联重排；三类缓存与降级；回放门禁 | 扩展问法；按请求挑正文片段；单技能先验；任务拆分（FullCoverage 偏低时）；模型微调 |
| 协议与宿主 | 兼容工具 route / load / read；进程内 MCP（stdio + Streamable HTTP） | run / feedback；Edge 与 Hub 拆分；UserPromptSubmit hook | 标准 Skills 扩展（部分 skills/list、skills/get、目录读取）；tasks 扩展 |
| 执行 | 不执行脚本 | scripts.yaml 与批准；local（sandbox-runtime）、remote 沙箱与 host 兜底；runs 审计 | 外部服务密钥注入；Windows 容器方案 |
| 评测 | 中文评测集（含反例）；分阶段指标 | 校准监控；线上反馈闭环 | 难负例积累与微调评测 |

P0 验收：

- 中文评测集上 Recall@50、Hit@1、反例误推荐率有基线数据。
- 一次 route 调用的 P95 在预算内（设计目标 800ms）。
- 技能从 git 导入，到能被路由推荐、能被 load 读取，全链路可用。

## 术语

| 术语 | 含义 |
|---|---|
| 宿主 | 运行 Agent 的程序，如 Claude Code、Codex、Cursor |
| Hub | 中心服务：入库、存储、路由、远端执行、路由记录 |
| Edge | 开发机上的本地进程：对宿主是 stdio MCP 服务，对 Hub 是 MCP 客户端 |
| 技能 URI | `skill://<命名空间>/<名字>`，技能的稳定身份；最后一段等于 frontmatter 的 `name` |
| digest | 单个文件原始字节的 sha256，写作 `sha256:…` |
| 版本号 | 文件清单（路径、大小、digest）的 sha256，只由内容决定 |
| 通道 | 指向某个版本号的指针，如 stable、beta；发布和回滚只移动它 |
| listed | 技能是否出现在 `skills/list` 的部分列表里 |
| 内容层 / 元数据层 / 派生层 | 数据层的三部分：不可变的文件字节 / 事实来源 / 可重建的索引 |
| 运行记录 | traces（路由记录）、outcomes（使用反馈）、runs（执行审计） |
| yanked / revoked | 下架（不进通道和路由，按版本号仍可读）/ 撤回（任何读取都拒绝） |
| 召回 / 重排 | 先从全库快速找出候选，再逐个精细打分 |
| BM25 | 关键词相关度算法 |
| trigram | 按连续 3 个字符建索引，用于子串匹配 |
| RRF | 按排名合并多路结果：Σ w / (k + rank) |
| 扩展问法 | 入库时为每个技能生成的“用户可能会怎么问”，单独编码后参与召回 |
| 校准 | 把重排模型的原始分数转换成概率 p |
| 代价决策 | 按期望代价在推荐（route）、反问（ambiguous）、不推荐（no_route）中取最小 |
| 残差相似度 | 去掉请求方向的分量后再比较两个技能的相似度，用于判断冗余 |
| Recall@50 / FullRecall@50 | 正确技能中任意一个 / 全部进入前 50 的比例 |
| Hit@1 | 第一名就是正确技能的比例 |
| FullCoverage@k | 前 k 个覆盖全部所需技能的比例 |
| ECE | 预期校准误差：预测概率与实际命中率的差距 |
| MRTR | MCP 2026-07-28 的多轮请求模式：服务器返回 `input_required`，客户端补齐信息后重试 |
| host / local / remote | 三个执行位置：宿主 shell、本地沙箱（Edge）、远端沙箱（Hub） |

## 文档约定

- 文档结构：本文是唯一的总文档，跨层的结论、决策、实践、调研都写在这里；架构每层一份，放在 layers/，只写该层的设计。
- 文件名：除 README.md 外一律用中文。层文档与一级标题一致，如 `layers/路由层.md`；图片与引用处的图题一致，如 `images/总体架构.svg`。
- 图只放 SVG，统一放在 images/：体积小、可以直接改文字、能看 diff。需要 PNG（PPT、聊天）时从 SVG 临时导出，不入库，例如 `msedge --headless=new --force-device-scale-factor=2 --window-size=1600,1200 --screenshot=out.png file:///…/images/总体架构.svg`。
- 正文用中文；代码标识符、API、参数、命令用英文。
- 改变设计时先改[关键决策](#关键决策)，再同步对应的层文档。
- 涉及外部规范和第三方项目的结论注明版本或日期，如 MCP 2026-07-28、SEP-2640 Beta。

## 来源

- 开源项目：[Liber1917/skill-router](https://github.com/Liber1917/skill-router) · [devansh0703/skill-router](https://github.com/devansh0703/skill-router) · [chrishan17/skill-router](https://github.com/chrishan17/skill-router) · [modiqo/skillspec](https://github.com/modiqo/skillspec) · [lparuchuru-titan/skill-router](https://github.com/lparuchuru-titan/skill-router) · [coderdoctor97/Skill-Router](https://github.com/coderdoctor97/Skill-Router) · [cangurel81/skill-router](https://github.com/cangurel81/skill-router) · [jestatsio/skillroute](https://github.com/jestatsio/skillroute) · [hussi9/skill-router](https://github.com/hussi9/skill-router) · [K-Dense-AI/claude-skills-mcp](https://github.com/K-Dense-AI/claude-skills-mcp) · [skill-search](https://pypi.org/project/skill-search-mcp/) · [Jignesh-Ponamwar/skills-mcp](https://github.com/Jignesh-Ponamwar/skills-mcp) · [ptbsare/skillsearch-mcp-server](https://github.com/ptbsare/skillsearch-mcp-server) · [mcp-skillset](https://pypi.org/project/mcp-skillset/) · [zhengyanzhao1997/SkillRouter](https://github.com/zhengyanzhao1997/SkillRouter)
- 模型：[SkillRouter-Embedding-0.6B](https://huggingface.co/pipizhao/SkillRouter-Embedding-0.6B) · [SkillRouter-Reranker-0.6B](https://huggingface.co/pipizhao/SkillRouter-Reranker-0.6B) · [SkillRouter-Eval-Core](https://huggingface.co/datasets/pipizhao/SkillRouter-Eval-Core)
- 论文：[SkillRouter](https://arxiv.org/abs/2603.22455) · [Toollery](https://arxiv.org/abs/2609.22218) · [DSR](https://arxiv.org/abs/2609.05824) · [Comparative Approaches](https://arxiv.org/abs/2608.06196) · [SkillOrchestra](https://arxiv.org/abs/2602.19672)
- MCP：[SEP-2640 Skills Extension](https://modelcontextprotocol.io/seps/2640-skills-extension) · [modelcontextprotocol/ext-skills](https://github.com/modelcontextprotocol/ext-skills) · [Skills Over MCP 工作组](https://modelcontextprotocol.io/community/working-groups/skills-over-mcp) · [zeke/skills-over-mcp](https://github.com/zeke/skills-over-mcp) · [MCP 2026-07-28 changelog](https://modelcontextprotocol.io/specification/2026-07-28/changelog) · [Claude Code MCP 文档](https://code.claude.com/docs/en/mcp) · [MCP Python SDK](https://pypi.org/project/mcp/)
- 云 API 与部署：[百炼 文本排序 API](https://help.aliyun.com/en/model-studio/text-rerank-api) · [百炼 向量与排序模型](https://help.aliyun.com/zh/model-studio/embedding-rerank-model/) · [硅基流动 Rerank API](https://docs.siliconflow.cn/cn/api-reference/rerank/create-rerank) · [vLLM Qwen3-Reranker 示例](https://docs.vllm.ai/en/v0.10.2/examples/offline_inference/qwen3_reranker.html)
- 沙箱：[anthropic-experimental/sandbox-runtime](https://github.com/anthropic-experimental/sandbox-runtime) · [Claude Code sandboxing](https://anthropic.com/engineering/claude-code-sandboxing) · [sandbox-runtime 网络沙箱漏洞通告](https://advisories.gitlab.com/pkg/npm/@anthropic-ai/sandbox-runtime/)
