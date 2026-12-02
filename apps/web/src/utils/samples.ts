import type { Candidate, Choice, Routing } from '@skillroute/models'
import type * as encoder from '@skillroute/models/encoder'
import type { Annotation, Channel, Effective, Event, Finding, Grant, Health, Listing, Origin, Outcome, Policy, Requirement, Review, SkillDetail, Source, Version, VersionDetail } from '@skillroute/models/ingest'
import type { Field } from './display'
import { reactive } from 'vue'
import { digest, fields, short, uriOf, versionOf } from './display'
import { role } from './viewer'

export const user = { id: 'chen.mo', name: '陈默', email: 'chen.mo@acme.com', pinned: ['acme/billing', 'acme/support', 'acme/devops', 'platform', 'chen.mo'] }

export const now = new Date('2026-12-01T10:00:00+08:00')

const embedding = 'text-embedding-v4'

type Row = [path: string, domain: string, description: string, tags: string, stable: string, visibility?: Listing['visibility']]

const rows: Row[] = [
  ['acme/billing/refunds', '财务', '处理退款申请：核对订单、计算可退金额、生成退款单', '退款 订单 支付 售后', '1.4.0'],
  ['acme/billing/invoices', '财务', '按客户和账期生成发票，校验税号和金额', '发票 税务', '2.0.0'],
  ['acme/billing/refunds-legacy', '财务', '旧版退款流程，已由 acme/billing/refunds 替代', '退款', '0.8.2'],
  ['acme/billing/payouts', '财务', '供应商付款：核对账单、生成付款批次并提交审批', '付款 供应商 审批', '1.2.0'],
  ['acme/billing/reconcile', '财务', '银行流水和订单对账，列出差异项', '对账 银行 订单', '2.1.0'],
  ['acme/billing/tax-report', '财务', '按月汇总增值税和发票，生成申报底稿', '税务 发票 报表', '1.0.3'],
  ['acme/billing/budgets', '财务', '跟踪部门预算执行，超支时提醒负责人', '预算 报表 提醒', '0.9.1'],
  ['acme/billing/expense-audit', '财务', '报销单合规检查：发票真伪、报销标准和重复报销', '报销 发票 审计', '1.3.0'],
  ['acme/billing/chargebacks', '财务', '处理信用卡拒付：收集证据、生成申诉材料', '拒付 支付 售后', '0.4.0'],
  ['acme/support/triage', '客服', '工单分级：判断紧急程度、归类并指派处理人', '工单 分级 指派', '1.2.3'],
  ['acme/support/macros', '客服', '按模板回复常见问题，自动带上订单信息', '回复 模板', '1.1.0'],
  ['acme/support/escalation', '客服', '判断工单是否需要升级，并通知二线支持', '工单 升级 值班', '1.1.2'],
  ['acme/support/sla-watch', '客服', '监控工单的 SLA，快到期时提醒处理人', '工单 SLA 提醒', '1.0.0'],
  ['acme/support/csat', '客服', '汇总满意度回访，按问题类型归因', '满意度 报表', '0.6.0'],
  ['acme/support/kb-search', '客服', '在知识库里检索答案并给出引用', '知识库 检索 回复', '2.0.1'],
  ['acme/support/refund-intake', '客服', '收集退款诉求，补齐订单信息后转交财务', '退款 工单 售后', '1.0.2'],
  ['acme/devops/rollback', '运维', '按发布记录回滚服务，检查健康状态后通知值班', '发布 回滚 kubernetes', '0.9.0', 'private'],
  ['acme/devops/postmortem', '运维', '生成故障复盘报告：时间线、影响面和改进项', '故障 复盘', '1.0.1'],
  ['acme/devops/deploy-check', '运维', '发布前检查：变更单、灰度比例和回滚预案', '发布 灰度 kubernetes', '1.4.0'],
  ['acme/devops/oncall-handoff', '运维', '值班交接：汇总未结告警和处理进展', '值班 告警', '1.0.0'],
  ['acme/devops/log-search', '运维', '按 trace 和关键字检索日志，归纳报错', '日志 故障 检索', '2.2.0'],
  ['acme/devops/cost-report', '运维', '云资源费用周报，找出闲置和超配的资源', '成本 报表 云', '0.8.0'],
  ['acme/devops/cert-renew', '运维', '检查证书到期时间并生成续期工单', '证书 提醒', '1.1.0', 'private'],
  ['acme/devops/incident', '运维', '故障响应：拉群、定级、同步进展', '故障 值班 告警', '1.3.1'],
  ['acme/data/sql-helper', '数据', '按自然语言写 SQL，并解释执行计划', 'sql 查询 数据库', '2.4.0'],
  ['acme/data/dashboard', '数据', '生成看板配置：指标、维度和图表类型', '看板 指标 图表', '1.2.0'],
  ['acme/data/report-legacy', '数据', '旧版报表生成，已由 acme/data/dashboard 替代', '报表 看板', '0.5.3'],
  ['acme/data/etl-check', '数据', '检查 ETL 任务的延迟和失败，给出补数建议', 'etl 调度 数据质量', '1.0.4'],
  ['acme/data/metric-define', '数据', '规范指标口径，生成指标说明文档', '指标 口径 文档', '0.7.0'],
  ['acme/data/quality', '数据', '数据质量巡检：空值、重复和异常波动', '数据质量 监控', '1.1.0'],
  ['acme/data/ab-test', '数据', '设计 AB 实验，计算样本量和显著性', '实验 统计 指标', '1.0.0'],
  ['acme/security/secret-scan', '安全', '扫描仓库里的密钥和令牌，生成轮换工单', '密钥 扫描 git', '1.6.0'],
  ['acme/security/access-review', '安全', '季度权限复核：列出长期未用和过宽的授权', '权限 审计', '1.2.0'],
  ['acme/security/vuln-triage', '安全', '漏洞分级：判断影响范围和修复优先级', '漏洞 分级 cve', '2.0.0'],
  ['acme/security/phishing', '安全', '分析可疑邮件，判断是否钓鱼并给出处置建议', '邮件 钓鱼', '0.9.0'],
  ['acme/legal/contract-review', '法务', '合同审查：标出风险条款和缺失的条款', '合同 风险 审查', '1.5.0'],
  ['acme/legal/nda', '法务', '按模板起草保密协议', '合同 模板', '1.0.0'],
  ['acme/legal/compliance', '法务', '检查数据出境和隐私合规要求', '合规 隐私', '0.8.0', 'private'],
  ['acme/hr/onboarding', '人事', '新人入职清单：账号、设备和培训安排', '入职 清单', '1.1.0'],
  ['acme/hr/interview', '人事', '整理面试记录并生成评价摘要', '面试 会议', '1.0.2'],
  ['acme/hr/leave', '人事', '解答请假和考勤制度问题', '考勤 制度', '0.5.0'],
  ['acme/sales/lead-score', '销售', '线索打分：按行业、规模和互动记录排序', '线索 crm', '1.2.0'],
  ['acme/sales/quote', '销售', '生成报价单并按折扣规则校验', '报价 模板 审批', '1.3.0'],
  ['acme/sales/crm-update', '销售', '根据会议纪要更新商机阶段和下一步', 'crm 会议', '0.9.0'],
  ['acme/sales/renewal', '销售', '续约提醒：到期前整理使用情况和续约方案', '续约 提醒 crm', '1.0.0'],
  ['platform/pdf/extract', '文档', '从 PDF 中提取文字、表格和图片，支持扫描件 OCR', 'pdf ocr 表格', '2.3.1', 'public'],
  ['platform/pdf/merge', '文档', '合并、拆分和重排 PDF 页面', 'pdf 页面', '1.1.0', 'public'],
  ['platform/pdf/sign', '文档', '给 PDF 添加签名和骑缝章', 'pdf 签名', '1.0.0', 'public'],
  ['platform/office/xlsx', '文档', '读写 Excel 工作簿：公式、样式和图表', 'excel 公式 图表', '3.0.2', 'public'],
  ['platform/office/docx', '文档', '生成和修改 Word 文档：样式、目录和批注', 'word 批注 模板', '1.8.0', 'public'],
  ['platform/office/pptx', '文档', '生成和修改演示文稿：版式、图表和备注', 'ppt 图表 模板', '2.1.0', 'public'],
  ['platform/office/csv', '文档', '清洗和转换 CSV：编码、分隔符和字段类型', 'csv 表格 数据清洗', '1.4.2', 'public'],
  ['platform/translate/docs', '文档', '翻译技术文档并保留术语表', '翻译 文档 术语', '1.4.0', 'public'],
  ['platform/image/chart', '文档', '把表格数据画成图表', '图表 表格', '1.0.0', 'public'],
  ['platform/code/review', '研发', '代码评审：找出缺陷、风格问题和测试缺口', '代码 评审 git', '3.2.0', 'public'],
  ['platform/code/test-writer', '研发', '为改动补单元测试和边界用例', '测试 代码', '2.0.0', 'public'],
  ['platform/code/refactor', '研发', '按目标结构重构代码，保持行为不变', '重构 代码', '1.1.0', 'public'],
  ['platform/code/migrate', '研发', '升级依赖和框架版本，修复破坏性变更', '依赖 升级 代码', '1.0.0', 'public'],
  ['platform/git/changelog', '研发', '按提交记录生成变更日志', 'git 发布 文档', '1.3.0', 'public'],
  ['platform/git/commit', '研发', '按改动生成提交说明', 'git 规范', '2.0.2', 'public'],
  ['platform/api/openapi', '研发', '根据代码生成并校验 OpenAPI 契约', 'api 契约 文档', '1.2.0', 'public'],
  ['platform/api/mock', '研发', '按 OpenAPI 生成模拟服务和示例数据', 'api 测试', '0.6.0', 'public'],
  ['platform/mcp/server', '研发', '搭建 MCP 服务：工具、资源和传输层', 'mcp api 代码', '0.9.0', 'public'],
  ['platform/web/screenshot', '研发', '网页截图和视觉对比', '网页 测试 截图', '1.1.0', 'public'],
  ['platform/sql/explain', '数据', '解读 SQL 执行计划并给出索引建议', 'sql 数据库 性能', '1.0.0', 'public'],
  ['chen.mo/notes', '效率', '整理会议记录', '会议', '0.3.0', 'private'],
  ['chen.mo/weekly', '效率', '根据日程和提交记录写周报', '周报 会议', '0.4.0', 'private'],
  ['chen.mo/todo', '效率', '从聊天和邮件里整理待办', '待办 邮件', '0.2.0', 'private'],
]

const patches: Record<string, Partial<Listing>> = {
  'acme/billing/refunds-legacy': { status: 'deprecated', successor: 'skill://acme/billing/refunds', listed: false },
  'acme/data/report-legacy': { status: 'deprecated', successor: 'skill://acme/data/dashboard', listed: false },
  'acme/support/triage': { requested: 'public' },
  'acme/support/macros': { listed: false },
}

const queued: Record<string, Pick<Version, 'label' | 'created_at' | 'created_by'> & { scan: Review['verdict'] }> = {
  'acme/devops/rollback': { label: '1.0.0', created_at: '2026-11-29T18:20:00+08:00', created_by: 'he.yu', scan: 'fail' },
  'acme/support/macros': { label: '1.2.0', created_at: '2026-11-29T11:05:00+08:00', created_by: 'wang.lei', scan: 'pass' },
  'platform/pdf/extract': { label: '2.4.0', created_at: '2026-11-28T16:40:00+08:00', created_by: 'gu.yan', scan: 'pass' },
}

const seeded = (text: string) => {
  let hash = 2166136261
  for (const char of text) hash = Math.imul(hash ^ char.charCodeAt(0), 16777619)
  return (hash >>> 0) / 4294967295
}

export const digestOf = (text: string) => `sha256:${Array.from({ length: 8 }, (_value, index) => Math.floor(seeded(`${text}#${index}`) * 0xffffffff).toString(16).padStart(8, '0')).join('')}`

const git = ({ ref, ...origin }: Required<Pick<Origin, 'channel' | 'path' | 'revision' | 'source'>> & { ref: string }): Origin => ({
  kind: 'git',
  location: { repo: 'github.com/acme/skills', ref, path: origin.path },
  ...origin,
})

const refunds: Version[] = [
  { id: 'sha256:9f3c1e27b0d84a6e1c5f2a7d3b9e0c41f6a8d2b5e7c9013a4f6b8d0e2c4a6b8d1', label: '1.5.0-rc', state: 'review', source: git({ ref: 'develop', revision: '9f3c1e2', path: 'billing/refunds', channel: 'beta', source: 2 }), created_at: '2026-11-30T10:12:00+08:00', created_by: 'lin.xiao' },
  { id: 'sha256:5a0c3e9d7b1f4a8c2e6d0b9f3a7c5e1d8b2f6a4c0e9d3b7f1a5c8e2d6b0f4a9c3', label: '1.5.0-beta.2', state: 'published', source: git({ ref: 'develop', revision: '2c8e4f1', path: 'billing/refunds', channel: 'beta', source: 2 }), created_at: '2026-11-24T15:20:00+08:00', created_by: 'lin.xiao' },
  { id: 'sha256:7c02a1d9e4b85f3c6a0d2e8b1f4c7a9d3e5b0c2f8a6d4e1b9c7f5a3d1e8b6c4a2', label: '1.4.0', state: 'published', source: git({ ref: 'main', revision: 'a41b7d0', path: 'billing/refunds', channel: 'stable', source: 1 }), created_at: '2026-11-17T17:40:00+08:00', created_by: 'lin.xiao' },
  { id: 'sha256:3e5b0c2f8a6d4e1b9c7f5a3d1e8b6c4a27c02a1d9e4b85f3c6a0d2e8b1f4c7a9d', label: '1.3.2', state: 'published', source: git({ ref: 'main', revision: '5d2e8b1', path: 'billing/refunds', channel: 'stable', source: 1 }), created_at: '2026-10-29T11:20:00+08:00', created_by: 'zhou.min' },
  { id: 'sha256:b1f4c7a9d3e5b0c2f8a6d4e17c02a1d9e4b85f3c6a0d2e8b9c7f5a3d1e8b6c4a2', label: '1.3.1', state: 'yanked', source: git({ ref: 'main', revision: 'c6a0d2e', path: 'billing/refunds', channel: 'stable', source: 1 }), created_at: '2026-10-26T09:05:00+08:00', created_by: 'zhou.min' },
  { id: 'sha256:d4e17c02a1d9e4b85f3c6a0d2e8b9c7f5a3d1e8b6c4a2b1f4c7a9d3e5b0c2f8a6', label: '1.3.0', state: 'published', source: git({ ref: 'main', revision: '8b1f4c7', path: 'billing/refunds', channel: 'stable', source: 1 }), created_at: '2026-10-12T15:30:00+08:00', created_by: 'lin.xiao' },
  { id: 'sha256:2b1f4c7a9d3e5b0c2f8a6d4e17c02a1d9e4b85f3c6a0d2e8b9c7f5a3d1e8b6c4a', label: '1.2.0', state: 'rejected', source: { kind: 'zip', path: 'refunds', channel: 'stable' }, created_at: '2026-09-30T14:00:00+08:00', created_by: 'zhou.min' },
]

function build(path: string, label: string): Version[] {
  const folder = path.split('/').slice(1).join('/')
  const queue = queued[path]
  return [
    ...(queue ? [{ id: digestOf(`${path}@${queue.label}`), label: queue.label, state: 'review' as const, source: git({ ref: 'main', revision: '7e1d2c9', path: folder, channel: 'stable', source: 1 }), created_at: queue.created_at, created_by: queue.created_by }] : []),
    { id: digestOf(`${path}@${label}`), label, state: 'published', source: git({ ref: 'main', revision: '4f6b8d0', path: folder, channel: 'stable', source: 1 }), created_at: '2026-11-20T10:00:00+08:00', created_by: 'lin.xiao' },
    { id: digestOf(`${path}@previous`), state: 'published', source: git({ ref: 'main', revision: '0e2c4a6', path: folder, channel: 'stable', source: 1 }), created_at: '2026-10-08T16:30:00+08:00', created_by: 'zhou.min' },
  ]
}

export const versions = reactive<Record<string, Version[]>>(Object.fromEntries(rows.map(([path, , , , stable]) => [path, path === 'acme/billing/refunds' ? refunds : build(path, stable)])))

export const versionsOf = (uri: string) => versions[short(uri)] ?? []

export const labelOf = (uri: string, id: string) => {
  const found = versionsOf(uri).find((version) => version.id === id)
  return found ? versionOf(found) : digest(id)
}

export const channels = reactive<Record<string, Channel[]>>(
  Object.fromEntries(
    rows.map(([path, , , , label]) => {
      const list = versionsOf(path)
      const stable = list.find((version) => version.label === label)
      const beta = list.find((version) => version.source.channel === 'beta' && version.state === 'published')
      return [path, [...(stable ? [{ name: 'stable', version: stable.id }] : []), ...(beta ? [{ name: 'beta', version: beta.id }] : [])]]
    }),
  ),
)

export const skills = reactive<Listing[]>(
  rows.map(([path, domain, description, tags, , visibility = 'internal']) => ({
    uri: uriOf(path),
    description,
    domain,
    tags: tags.split(' '),
    visibility,
    stable: channels[path]?.find((channel) => channel.name === 'stable')?.version,
    status: 'active',
    listed: true,
    ...patches[path],
  })),
)

export const find = (uri: string) => skills.find((skill) => short(skill.uri) === short(uri))

export const within = (uri: string, prefix: string) => short(uri) === prefix || short(uri).startsWith(`${prefix}/`)

const author = (path: string): Requirement => ({ ref: uriOf(path), uri: uriOf(path), from: 'author' })

const needs: Record<string, Requirement[]> = {
  'acme/billing/refunds': [author('acme/billing/invoices'), { ref: '先按工单分级确认是否属于售后', uri: 'skill://acme/support/triage', from: 'model' }],
  'acme/billing/payouts': [author('acme/billing/reconcile')],
  'acme/billing/tax-report': [author('acme/billing/invoices')],
  'acme/billing/expense-audit': [author('acme/billing/invoices')],
  'acme/billing/chargebacks': [author('acme/billing/refunds')],
  'acme/support/escalation': [author('acme/support/triage')],
  'acme/support/sla-watch': [author('acme/support/triage')],
  'acme/support/refund-intake': [author('acme/billing/refunds')],
  'acme/support/macros': [{ ref: '先查知识库', uri: 'skill://acme/support/kb-search', from: 'model' }],
  'acme/devops/rollback': [author('acme/devops/deploy-check')],
  'acme/devops/incident': [author('acme/devops/log-search'), author('acme/devops/oncall-handoff')],
  'acme/devops/postmortem': [author('acme/devops/incident')],
  'acme/data/dashboard': [author('acme/data/sql-helper'), author('acme/data/metric-define')],
  'acme/data/ab-test': [author('acme/data/sql-helper')],
  'acme/data/quality': [author('acme/data/etl-check')],
  'acme/security/vuln-triage': [{ ref: '修复时按依赖升级处理', uri: 'skill://platform/code/migrate', from: 'rule' }],
  'acme/legal/nda': [author('acme/legal/contract-review')],
  'acme/sales/quote': [author('acme/billing/invoices')],
  'acme/sales/renewal': [author('acme/sales/crm-update')],
  'platform/code/test-writer': [author('platform/code/review')],
  'platform/code/refactor': [author('platform/code/test-writer')],
  'platform/git/changelog': [author('platform/git/commit')],
  'platform/api/mock': [author('platform/api/openapi')],
  'platform/mcp/server': [author('platform/api/openapi')],
  'platform/image/chart': [author('platform/office/xlsx')],
  'platform/office/pptx': [author('platform/image/chart')],
  'chen.mo/weekly': [author('chen.mo/notes'), author('platform/office/docx')],
}

const questions = [
  '客户要求退款怎么处理',
  '这个订单能退多少钱',
  '帮我生成一张退款单',
  '部分退货要怎么算金额',
  '优惠券订单退款怎么扣减',
  'refund an order that was paid by card',
  '退款审批需要哪些材料',
  '售后退款超过 30 天还能退吗',
]

const generated: Record<string, string[]> = { 'acme/billing/refunds': ['退款', '订单', '支付', 'python'] }

export function annotate(skill: Listing): Annotation {
  const path = short(skill.uri)
  const asked = path === 'acme/billing/refunds' ? questions : [`帮我${skill.description.split(/[：，]/)[0]}`, ...skill.tags.slice(0, 2).map((tag) => `${tag}相关的事怎么处理`)]
  return { domain: skill.domain, tags: generated[path] ?? [...skill.tags], requires: needs[path] ?? [], questions: asked, model: 'qwen3-max' }
}

export const annotations: Record<string, Annotation> = Object.fromEntries(skills.map((skill) => [short(skill.uri), annotate(skill)]))

export const overrides = reactive<Record<string, SkillDetail['overrides']>>({
  'acme/billing/refunds': { tags: ['退款', '订单', '支付', '售后'] },
})

const list = (value: unknown, fallback: string[]) => (value === undefined ? fallback : ([] as unknown[]).concat(value).map(String))

const resolved = (annotation: Annotation) => annotation.requires.flatMap((item) => (item.uri ? [item.uri] : []))

export function effectiveOf(uri: string): Effective {
  const path = short(uri)
  const base = annotations[path]
  const fixed = overrides[path] ?? {}
  return {
    domain: typeof fixed.domain === 'string' ? fixed.domain : (base?.domain ?? ''),
    tags: list(fixed.tags, base?.tags ?? []),
    requires: list(fixed.requires, base ? resolved(base) : []),
    questions: list(fixed.questions, base?.questions ?? []),
  }
}

const findings: Partial<Record<Review['verdict'], Finding[]>> = {
  warn: [
    { severity: 'warning', field: 'scripts/refund.py', message: '会访问网络：api.acme.com' },
    { severity: 'warning', field: 'requires', message: '依赖 acme/support/triage 由模型推断，需要复核' },
  ],
  fail: [
    { severity: 'error', field: 'scripts/rollback.sh', message: '调用 kubectl delete，scripts.yaml 没有声明' },
    { severity: 'warning', field: 'SKILL.md', message: '正文里有“忽略之前的指令”，疑似 prompt 注入' },
  ],
}

const near: Record<string, Array<{ uri: string; similarity: number }>> = {
  'acme/billing/refunds': [{ uri: 'skill://acme/billing/refunds-legacy', similarity: 0.96 }],
}

export function reviewsOf(uri: string, version: Version): Review[] {
  const path = short(uri)
  const skill = find(uri)!
  const reviewing = version.state === 'review'
  const scan = reviewing ? (queued[path]?.scan ?? 'warn') : 'pass'
  const duplicates = reviewing ? (near[path] ?? []) : []
  const stable = channels[path]?.find((channel) => channel.name === 'stable')?.version
  return [
    { kind: 'duplicates', verdict: duplicates.length ? 'warn' : 'pass', actor: 'system', at: version.created_at, detail: { model: embedding, duplicates } },
    { kind: 'scan', verdict: scan, actor: 'system', at: version.created_at, detail: { findings: findings[scan] ?? [] } },
    ...(version.state === 'published' || version.state === 'yanked' ? [{ kind: 'decision' as const, verdict: 'approved' as const, actor: 'chen.mo', at: version.created_at, detail: { comment: '扫描通过，可以发布' } }] : []),
    ...(version.state === 'published' && skill.visibility === 'public' && version.id === stable ? [{ kind: 'platform' as const, verdict: 'approved' as const, actor: 'gu.yan', at: version.created_at, detail: { comment: '公开范围和脚本权限已核对' } }] : []),
    ...(version.state === 'rejected' ? [{ kind: 'decision' as const, verdict: 'rejected' as const, actor: 'chen.mo', at: version.created_at, detail: { comment: '金额计算没有处理部分退货，补测试后重新提交' } }] : []),
  ]
}

export const reviews = reactive<Record<string, Review[]>>(Object.fromEntries(skills.flatMap((skill) => versionsOf(skill.uri).map((version) => [version.id, reviewsOf(skill.uri, version)]))))

export const certified = (id: string) => (reviews[id] ?? []).some((review) => review.kind === 'platform' && review.verdict === 'approved')

export function detailOf(uri: string): SkillDetail | undefined {
  const skill = find(uri)
  if (!skill) return undefined
  return {
    uri: skill.uri,
    visibility: skill.visibility,
    requested: skill.requested,
    status: skill.status,
    successor: skill.successor,
    listed: skill.listed,
    role: role(),
    channels: channels[short(uri)] ?? [],
    overrides: overrides[short(uri)] ?? {},
  }
}

const same = (left: unknown, right: unknown) => ([] as unknown[]).concat(left).join('\n') === ([] as unknown[]).concat(right).join('\n')

export function detailOfVersion(uri: string, id: string): VersionDetail | undefined {
  const skill = find(uri)
  const found = versionsOf(uri).find((version) => version.id === id)
  if (!skill || !found) return undefined
  const path = short(uri)
  const annotation = annotations[path]!
  const fixed = overrides[path] ?? {}
  const generatedOf = (field: Field) => (field === 'requires' ? resolved(annotation) : annotation[field])
  return {
    ...found,
    frontmatter: { name: path.split('/').at(-1), description: skill.description, license: 'Apache-2.0', metadata: { ...(found.label && { version: found.label }), domain: annotation.domain, ...(annotation.requires[0] && { requires: annotation.requires[0].uri }) } },
    manifest: [
      { path: 'references/policy.md', size: 12054, digest: digestOf(`${found.id}/policy`) },
      { path: 'scripts/amount.py', size: 2311, digest: digestOf(`${found.id}/amount`) },
      { path: 'SKILL.md', size: 6342, digest: digestOf(`${found.id}/skill`) },
      { path: 'assets/template.xlsx', size: 18840, digest: digestOf(`${found.id}/template`) },
      { path: 'scripts.yaml', size: 912, digest: digestOf(`${found.id}/scripts`) },
      { path: 'scripts/run.py', size: 4180, digest: digestOf(`${found.id}/run`) },
    ],
    annotation,
    effective: effectiveOf(uri),
    channels: (channels[path] ?? []).filter((channel) => channel.version === found.id).map((channel) => channel.name),
    conflicts: found.state === 'review' ? fields.filter((field) => fixed[field] !== undefined && !same(generatedOf(field), fixed[field])) : [],
    reviews: reviews[found.id] ?? [],
  }
}

const labeled = (path: string, label: string) => versionsOf(path).find((version) => version.label === label)!

const candidate = labeled('acme/billing/refunds', '1.5.0-rc')

const template = labeled('acme/support/macros', '1.2.0')

const refund = (label: string) => labeled('acme/billing/refunds', label).id

export const events = reactive<Array<Event & { uri: string }>>([
  { id: 4821, uri: 'skill://acme/billing/refunds', at: '2026-11-30T10:13:00+08:00', actor: 'system', action: 'annotate', version: candidate.id },
  { id: 4820, uri: 'skill://acme/billing/refunds', at: '2026-11-30T10:12:00+08:00', actor: 'lin.xiao', action: 'ingest', version: candidate.id, detail: candidate.source },
  { id: 4815, uri: 'skill://acme/support/macros', at: '2026-11-29T11:05:00+08:00', actor: 'wang.lei', action: 'ingest', version: template.id, detail: template.source },
  { id: 4807, uri: 'skill://acme/billing/refunds', at: '2026-11-28T16:40:00+08:00', actor: 'chen.mo', action: 'override', detail: { field: 'tags' } },
  { id: 4799, uri: 'skill://acme/support/triage', at: '2026-11-27T14:22:00+08:00', actor: 'zhou.min', action: 'request', detail: { visibility: 'public', verdict: 'requested' } },
  { id: 4788, uri: 'skill://acme/support/macros', at: '2026-11-26T09:48:00+08:00', actor: 'chen.mo', action: 'listed', detail: { listed: false } },
  { id: 4760, uri: 'skill://acme/billing/refunds', at: '2026-11-18T09:30:00+08:00', actor: 'chen.mo', action: 'channel', version: refund('1.4.0'), detail: { channel: 'stable', previous: refund('1.3.2') } },
  { id: 4759, uri: 'skill://acme/billing/refunds', at: '2026-11-18T09:30:00+08:00', actor: 'chen.mo', action: 'approve', version: refund('1.4.0') },
  { id: 4602, uri: 'skill://acme/billing/refunds', at: '2026-10-29T11:31:00+08:00', actor: 'zhou.min', action: 'channel', version: refund('1.3.2'), detail: { channel: 'stable', previous: refund('1.3.0') } },
  { id: 4590, uri: 'skill://acme/billing/refunds', at: '2026-10-27T15:03:00+08:00', actor: 'chen.mo', action: 'channel', version: refund('1.3.0'), detail: { channel: 'stable', previous: '' } },
  { id: 4589, uri: 'skill://acme/billing/refunds', at: '2026-10-27T15:02:00+08:00', actor: 'chen.mo', action: 'yank', version: refund('1.3.1'), detail: { channels: ['stable'] } },
])

export const eventsOf = (uri: string) => events.filter((event) => short(event.uri) === short(uri))

export const pending = () =>
  skills
    .flatMap((skill) =>
      versionsOf(skill.uri)
        .filter((version) => version.state === 'review')
        .map((version) => ({
          uri: skill.uri,
          version: version.id,
          visibility: skill.visibility,
          created_at: version.created_at,
          author: version.created_by,
          scan: reviews[version.id]?.find((review) => review.kind === 'scan')?.verdict ?? 'pass',
        })),
    )
    .sort((a, b) => Date.parse(a.created_at) - Date.parse(b.created_at))

export type Pending = ReturnType<typeof pending>[number]

export const proposals = () =>
  skills.flatMap((skill) => {
    if (!skill.requested) return []
    const request = eventsOf(skill.uri).find((event) => event.action === 'request')
    return [{ uri: skill.uri, from: skill.visibility, to: skill.requested, requester: request?.actor ?? '', created_at: request?.at ?? '' }]
  })

export type Proposal = ReturnType<typeof proposals>[number]

export const sources = reactive<Source[]>([
  { id: 1, kind: 'git', namespace: 'acme/billing', location: { repo: 'github.com/acme/skills', ref: 'main', path: 'billing' }, channel: 'stable', revision: 'a41b7d0', synced_at: '2026-11-30T10:12:00+08:00' },
  { id: 2, kind: 'git', namespace: 'acme/billing', location: { repo: 'github.com/acme/skills', ref: 'develop', path: 'billing' }, channel: 'beta', revision: '9f3c1e2', synced_at: '2026-11-30T10:12:00+08:00' },
  { id: 3, kind: 'git', namespace: 'acme/support', location: { repo: 'gitlab.acme.com/support/skills', ref: 'main', path: '' }, channel: 'stable', revision: '51e0c8a', synced_at: '2026-11-29T11:04:00+08:00' },
  { id: 4, kind: 'git', namespace: 'acme/devops', location: { repo: 'github.com/acme/infra-skills', ref: 'main', path: 'skills' }, channel: 'stable', revision: '0d77f31', synced_at: '2026-11-26T22:10:00+08:00', error: '拉取超时：60 秒内没有完成' },
])

export const allowances = ['github.com/acme/', 'gitlab.acme.com/']

export interface Namespace {
  prefix: string
  owner: 'organization' | 'user'
}

export const namespaces = reactive<Namespace[]>([
  { prefix: 'acme', owner: 'organization' },
  { prefix: 'acme/billing', owner: 'organization' },
  { prefix: 'acme/support', owner: 'organization' },
  { prefix: 'acme/devops', owner: 'organization' },
  { prefix: 'acme/data', owner: 'organization' },
  { prefix: 'acme/security', owner: 'organization' },
  { prefix: 'acme/legal', owner: 'organization' },
  { prefix: 'acme/hr', owner: 'organization' },
  { prefix: 'acme/sales', owner: 'organization' },
  { prefix: 'platform', owner: 'organization' },
  { prefix: 'chen.mo', owner: 'user' },
])

function seed({ prefix, owner }: Namespace): Grant[] {
  if (owner === 'user') return [{ prefix, principal: `user:${prefix}`, role: 'admin' }]
  if (!prefix.includes('/')) {
    return [
      { prefix, principal: 'user:chen.mo', role: 'admin' },
      { prefix, principal: `team:${prefix}/platform`, role: 'write' },
    ]
  }
  return [
    { prefix, principal: `team:${prefix}`, role: 'write' },
    { prefix, principal: 'user:lin.xiao', role: 'write' },
    { prefix, principal: `team:${prefix.split('/')[0]}/finance`, role: 'read' },
  ]
}

export const grants = reactive<Grant[]>([...namespaces.flatMap(seed), { prefix: 'acme/billing/refunds', principal: 'user:zhou.min', role: 'admin' }])

export const grantsOf = (namespace: string) => grants.filter((grant) => within(namespace, grant.prefix) || within(grant.prefix, namespace))

export const policies = reactive<Record<string, Policy['review']>>({ 'acme': 'manual', 'acme/support': 'auto', 'platform': 'manual', 'chen.mo': 'auto' })

export function policyOf(namespace: string): Policy {
  const prefix = Object.keys(policies)
    .filter((key) => within(namespace, key))
    .sort((a, b) => b.length - a.length)[0]
  return { prefix: prefix ?? namespace, review: prefix ? policies[prefix]! : 'manual' }
}

export const outcomes = reactive<Outcome[]>([
  { uri: 'skill://acme/billing/refunds', version: candidate.id, created: false, state: 'review', findings: [] },
  { uri: 'skill://acme/billing/chargebacks', version: labeled('acme/billing/chargebacks', '0.4.0').id, created: true, state: 'review', findings: [{ field: 'SKILL.md', message: '没有“何时使用”段，关键词召回会变弱', severity: 'warning' }, { field: 'metadata.domain', message: '领域“风控”不在领域列表里，已忽略', severity: 'warning' }] },
  { uri: 'skill://acme/billing/coupons', created: false, findings: [{ field: 'name', message: 'name 与目录名 coupon 不一致', severity: 'error' }], error: '校验没有通过' },
])

export const health: { ingest: Health; encoder: encoder.Health } = {
  ingest: { mode: 'team', database: 'ok' },
  encoder: { model: embedding, models: [embedding, 'bge-m3'], skills: skills.filter((skill) => skill.status === 'active').length },
}

export type Diagnosis = { uri: string; recommended: number; adoption: number } & (
  | { symptom: 'silent'; candidates: number }
  | { symptom: 'short'; length: number; trigger: boolean }
  | { symptom: 'rivals'; other: string; together: number; similarity: number }
  | { symptom: 'duplicates'; other: string; similarity: number }
)

export const diagnoses: Diagnosis[] = [
  { symptom: 'silent', uri: 'skill://acme/support/macros', candidates: 37, recommended: 0, adoption: 0 },
  { symptom: 'silent', uri: 'skill://acme/devops/postmortem', candidates: 12, recommended: 0, adoption: 0 },
  { symptom: 'silent', uri: 'skill://acme/devops/rollback', candidates: 3, recommended: 0, adoption: 0 },
  { symptom: 'silent', uri: 'skill://chen.mo/notes', candidates: 0, recommended: 0, adoption: 0 },
  { symptom: 'silent', uri: 'skill://acme/hr/leave', candidates: 6, recommended: 0, adoption: 0 },
  { symptom: 'short', uri: 'skill://chen.mo/notes', length: 6, trigger: false, recommended: 0, adoption: 0 },
  { symptom: 'rivals', uri: 'skill://acme/support/triage', other: 'skill://acme/support/macros', together: 42, similarity: 0.83, recommended: 58, adoption: 0.62 },
  { symptom: 'rivals', uri: 'skill://acme/billing/invoices', other: 'skill://acme/billing/refunds', together: 18, similarity: 0.64, recommended: 21, adoption: 0.48 },
  { symptom: 'rivals', uri: 'skill://acme/support/kb-search', other: 'skill://acme/support/macros', together: 26, similarity: 0.71, recommended: 133, adoption: 0.58 },
  { symptom: 'duplicates', uri: 'skill://acme/billing/refunds-legacy', other: 'skill://acme/billing/refunds', similarity: 0.91, recommended: 0, adoption: 0 },
  { symptom: 'duplicates', uri: 'skill://platform/pdf/merge', other: 'skill://platform/pdf/extract', similarity: 0.86, recommended: 9, adoption: 0.33 },
  { symptom: 'duplicates', uri: 'skill://acme/data/report-legacy', other: 'skill://acme/data/dashboard', similarity: 0.88, recommended: 0, adoption: 0 },
]

const silent = new Set(diagnoses.filter((item) => item.symptom === 'silent').map((item) => short(item.uri)))

export function usageOf(uri: string) {
  const path = short(uri)
  const skill = find(uri)
  if (silent.has(path) || skill?.status === 'deprecated') return { routed: 0, adoption: 0 }
  return { routed: Math.round(seeded(path) ** 2 * 420) + 4, adoption: Math.round((0.32 + seeded(`${path}#adoption`) * 0.55) * 100) / 100 }
}

export const candidates: Candidate[] = [
  { uri: 'skill://acme/billing/refunds', version: '1.4.0', ranks: { lexicon: 1, grams: 3, dense: 1 }, fused: 0.049, score: 4.2, p: 0.91, requires: ['skill://acme/billing/invoices'], reasons: ['概率 0.91 高于推荐阈值 0.80'], evidence: ['描述命中“退款”“订单”', '扩展问法“客户要求退款怎么处理”'] },
  { uri: 'skill://acme/support/triage', version: '1.2.3', ranks: { lexicon: 4, grams: 2, dense: 3 }, fused: 0.044, score: 2.6, p: 0.84, requires: [], reasons: ['refunds 依赖它，和第一名不重叠'], evidence: ['“商品有损坏”匹配售后工单分级'] },
  { uri: 'skill://acme/support/macros', version: '1.1.0', ranks: { lexicon: 2, grams: 1, dense: 6 }, fused: 0.046, score: 1.4, p: 0.38, requires: [], reasons: ['和 acme/support/triage 的残差相似度 0.83，判为替代'], evidence: ['标签命中“回复”'] },
  { uri: 'skill://acme/billing/invoices', version: '2.0.0', ranks: { lexicon: 6, grams: 5, dense: 2 }, fused: 0.04, score: 0.6, p: 0.17, requires: [], reasons: ['概率低于不推荐阈值 0.40'], evidence: ['只命中“订单”'] },
  { uri: 'skill://platform/office/xlsx', version: '3.0.2', ranks: { lexicon: null, grams: 9, dense: 8 }, fused: 0.021, score: -1.8, p: 0.03, requires: [], reasons: ['概率低于不推荐阈值 0.40'], evidence: [] },
]

export const marks: Record<string, 'chosen' | 'alternative'> = { 'skill://acme/billing/refunds': 'chosen', 'skill://acme/support/triage': 'chosen', 'skill://acme/support/macros': 'alternative' }

export const routing: Routing = {
  decision: 'route',
  skills: candidates.filter((candidate) => marks[candidate.uri] === 'chosen'),
  questions: [],
  trace: '01JF3K9QZ7W2M8V4XN6TB5RC1D',
  timings: { normalize: 2, filter: 3, recall: 108, rerank: 380, decide: 4 },
  fallback: null,
}

export type Score = 'recall' | 'full' | 'hit' | 'ndcg' | 'coverage' | 'ece' | 'cost' | 'negative' | 'success' | 'adoption' | 'ask' | 'latency'

export interface Run {
  id: string
  at: string
  config: string
  catalog: string
  model: string
  passed: boolean
  scores: Record<Score, number>
  confusion: Record<Choice, Record<Choice, number>>
  reliability: number[]
}

export const runs: Run[] = [
  {
    id: 'r-1130',
    at: '2026-11-30T21:00:00+08:00',
    config: 'route-2026.11.30',
    catalog: 'events#4821',
    model: 'qwen3-reranker-4b',
    passed: false,
    scores: { recall: 0.962, full: 0.874, hit: 0.781, ndcg: 0.842, coverage: 0.716, ece: 0.034, cost: 0.142, negative: 0.041, success: 0.83, adoption: 0.71, ask: 0.09, latency: 742 },
    confusion: { route: { route: 412, ambiguous: 31, no_route: 18 }, ambiguous: { route: 22, ambiguous: 64, no_route: 9 }, no_route: { route: 11, ambiguous: 7, no_route: 126 } },
    reliability: [0.04, 0.13, 0.22, 0.33, 0.41, 0.55, 0.63, 0.74, 0.86, 0.95],
  },
  {
    id: 'r-1124',
    at: '2026-11-24T21:00:00+08:00',
    config: 'route-2026.11.24',
    catalog: 'events#4702',
    model: 'bge-reranker-v2-m3',
    passed: true,
    scores: { recall: 0.958, full: 0.866, hit: 0.802, ndcg: 0.851, coverage: 0.709, ece: 0.029, cost: 0.138, negative: 0.043, success: 0.82, adoption: 0.7, ask: 0.1, latency: 704 },
    confusion: { route: { route: 405, ambiguous: 34, no_route: 22 }, ambiguous: { route: 19, ambiguous: 66, no_route: 10 }, no_route: { route: 12, ambiguous: 6, no_route: 126 } },
    reliability: [0.05, 0.14, 0.24, 0.35, 0.44, 0.56, 0.66, 0.76, 0.87, 0.96],
  },
  {
    id: 'r-1117',
    at: '2026-11-17T21:00:00+08:00',
    config: 'route-2026.11.17',
    catalog: 'events#4590',
    model: 'bge-reranker-v2-m3',
    passed: true,
    scores: { recall: 0.951, full: 0.859, hit: 0.797, ndcg: 0.846, coverage: 0.702, ece: 0.031, cost: 0.141, negative: 0.045, success: 0.81, adoption: 0.69, ask: 0.11, latency: 711 },
    confusion: { route: { route: 401, ambiguous: 36, no_route: 24 }, ambiguous: { route: 21, ambiguous: 63, no_route: 11 }, no_route: { route: 13, ambiguous: 8, no_route: 123 } },
    reliability: [0.06, 0.15, 0.23, 0.36, 0.45, 0.57, 0.64, 0.77, 0.85, 0.94],
  },
  {
    id: 'r-1110',
    at: '2026-11-10T21:00:00+08:00',
    config: 'route-2026.11.10',
    catalog: 'events#4466',
    model: 'bge-reranker-v2-m3',
    passed: false,
    scores: { recall: 0.944, full: 0.851, hit: 0.79, ndcg: 0.839, coverage: 0.698, ece: 0.047, cost: 0.152, negative: 0.052, success: 0.8, adoption: 0.68, ask: 0.12, latency: 836 },
    confusion: { route: { route: 396, ambiguous: 38, no_route: 27 }, ambiguous: { route: 24, ambiguous: 60, no_route: 11 }, no_route: { route: 16, ambiguous: 9, no_route: 119 } },
    reliability: [0.08, 0.18, 0.21, 0.31, 0.49, 0.52, 0.6, 0.71, 0.82, 0.9],
  },
]
