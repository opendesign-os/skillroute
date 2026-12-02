import type { Context, Routing } from '@skillroute/models'
import type { ErrorDetail, Event, Listing, Outcome, Outcomes, Override, Policy, Rebuild, Skill, Source, Version } from '@skillroute/models/ingest'
import type {
  BindSourceMutationVariables,
  DeleteVersionMutationVariables,
  GrantMutationVariables,
  MoveChannelMutationVariables,
  RemoveChannelMutationVariables,
  RemoveGrantMutationVariables,
  RemoveOverrideMutationVariables,
  ReviewVersionMutationVariables,
  ReviewVisibilityMutationVariables,
  SetOverrideMutationVariables,
  SetPolicyMutationVariables,
  SetVisibilityMutationVariables,
  SyncSourceMutationVariables,
  UnbindSourceMutationVariables,
  UpdateSkillMutationVariables,
  UploadMutationVariables,
  WithdrawVersionMutationVariables,
} from '@skillroute/queries/ingest'
import type { Field } from './display'
import {
  BindSourceBody,
  GrantBody,
  MoveChannelBody,
  ReviewVersionBody,
  ReviewVisibilityBody,
  SetOverrideBody,
  SetPolicyBody,
  SetVisibilityBody,
  UpdateSkillBody,
  UploadParams,
  WithdrawVersionBody,
} from '@skillroute/models/ingest'
import { z } from 'zod'
import { short, uriOf } from './display'
import { allowances, annotate, annotations, certified, channels, digestOf, events, find, grants, now, outcomes, overrides, policies, reviews, reviewsOf, routing, skills, sources, user, versions, versionsOf } from './samples'
import { persona } from './viewer'

const wait = (ms = 450) => new Promise((resolve) => setTimeout(resolve, ms))

const stamp = () => now.toISOString()

let serial = 5000

function record(event: Pick<Event, 'action' | 'version' | 'detail'> & { uri: string; actor?: string }) {
  events.unshift({ id: ++serial, at: stamp(), actor: user.id, ...event })
}

const titles = { 403: 'Forbidden', 404: 'Not Found', 409: 'Conflict', 422: 'Unprocessable Entity', 502: 'Bad Gateway' }

const problem = (status: keyof typeof titles, detail: string, errors?: ErrorDetail[]) => Object.assign(new Error(detail), { status, info: { status, title: titles[status], detail, errors } })

const kinds: Record<string, string> = { string: '字符串', number: '数字', int: '整数', bigint: '整数', boolean: '布尔值', array: '数组', object: '对象' }

const sizes: Record<string, string> = { string: '长度', array: '元素个数' }

function message(issue: z.core.$ZodRawIssue) {
  switch (issue.code) {
    case 'invalid_type':
      return issue.input === undefined ? '缺少必填字段' : `应为${kinds[issue.expected] ?? issue.expected}`
    case 'invalid_value':
      return `应为以下值之一：${issue.values.join(', ')}`
    case 'too_small':
      return `${sizes[issue.origin] ?? ''}应大于${issue.inclusive ? '或等于' : ''} ${issue.minimum}`
    case 'too_big':
      return `${sizes[issue.origin] ?? ''}应小于${issue.inclusive ? '或等于' : ''} ${issue.maximum}`
  }
}

function check<T extends z.ZodType>(schema: T, value: unknown, place: 'body' | 'query'): z.output<T> {
  const result = schema.safeParse(value, { error: message, reportInput: true })
  if (!result.success) {
    throw problem(422, '请求校验失败', result.error.issues.map((issue) => ({ message: issue.message, location: [place, ...issue.path].join('.'), value: issue.input })))
  }
  return result.data
}

function locate(path: string): Listing {
  const skill = find(path)
  if (!skill) throw problem(404, `技能 ${uriOf(path)} 不存在`)
  return skill
}

function pick(skill: Listing, id: string): Version {
  const found = versionsOf(skill.uri).find((version) => version.id === id)
  if (!found) throw problem(404, `技能 ${skill.uri} 没有版本 ${id}`)
  return found
}

const pointer = (skill: Listing, channel: string) => channels[short(skill.uri)]?.find((item) => item.name === channel)?.version

function point(skill: Listing, channel: string, version?: string) {
  const list = (channels[short(skill.uri)] ??= [])
  const index = list.findIndex((item) => item.name === channel)
  if (index >= 0) list.splice(index, 1, ...(version ? [{ name: channel, version }] : []))
  else if (version) list.push({ name: channel, version })
  if (channel === 'stable') skill.stable = version
}

function move(skill: Listing, channel: string, version: Version) {
  if (version.state !== 'published') throw problem(409, `只有已发布的版本能进入通道，版本 ${version.id} 是 ${version.state}`)
  if (skill.visibility === 'public' && !certified(version.id)) throw problem(409, 'public 技能的通道只能指向经平台审核的版本')
  const previous = pointer(skill, channel) ?? ''
  if (previous === version.id) return
  point(skill, channel, version.id)
  record({ uri: skill.uri, action: 'channel', version: version.id, detail: { channel, previous } })
}

function advance(skill: Listing, version: Version) {
  const current = pointer(skill, version.source.channel)
  const newer = current === version.id ? undefined : versionsOf(skill.uri).find((item) => item.id === current)
  if (newer && Date.parse(newer.created_at) > Date.parse(version.created_at)) return
  move(skill, version.source.channel, version)
}

const domains = () => [...new Set(skills.map((skill) => skill.domain))]

function normalize(skill: Listing, field: Field, value: unknown) {
  if (field === 'domain') {
    if (typeof value !== 'string' || !domains().includes(value)) throw problem(422, `domain 必须是领域列表中的一个：${domains().join('、')}`)
    return value
  }
  if (!Array.isArray(value) || !value.every((item): item is string => typeof item === 'string')) throw problem(422, `${field} 必须是字符串数组`)
  const items = [...new Set(value.map((item) => (field === 'tags' ? item.toLowerCase() : item).trim()).filter(Boolean))]
  for (const target of field === 'requires' ? items : []) {
    if (!target.startsWith('skill://')) throw problem(422, `requires 只能填技能 URI（skill://…）："${target}"`)
    if (short(target) === short(skill.uri)) throw problem(422, 'requires 不能指向自己')
    if (!find(target)) throw problem(422, `requires 指向不存在的技能 ${target}`)
  }
  return items
}

function result(outcome: Outcome): Outcomes {
  outcomes.unshift(outcome)
  return { outcomes: [outcome] }
}

const syncing = new Set<number>()

export const store = {
  async updateSkill({ skill: path, data }: UpdateSkillMutationVariables): Promise<Skill> {
    const body = check(UpdateSkillBody, data, 'body')
    await wait()
    const skill = locate(path)
    if (body.successor && short(body.successor) === short(skill.uri)) throw problem(422, 'successor 不能指向自己')
    if (body.successor) locate(body.successor)
    if (body.successor !== undefined) {
      skill.successor = body.successor || undefined
      record({ uri: skill.uri, action: 'successor', detail: { successor: body.successor } })
    }
    const status = body.status ?? (body.successor ? 'deprecated' : skill.status)
    if (status !== skill.status) {
      skill.status = status
      record({ uri: skill.uri, action: 'status', detail: { status } })
    }
    if (body.listed !== undefined && body.listed !== skill.listed) {
      skill.listed = body.listed
      record({ uri: skill.uri, action: 'listed', detail: { listed: body.listed } })
    }
    return skill
  },
  async setVisibility({ skill: path, data }: SetVisibilityMutationVariables): Promise<Skill> {
    const body = check(SetVisibilityBody, data, 'body')
    await wait()
    const skill = locate(path)
    if (body.visibility === skill.visibility) {
      if (!skill.requested) return skill
      skill.requested = undefined
      record({ uri: skill.uri, action: 'request', detail: { visibility: 'public', verdict: 'withdrawn' } })
    }
    else if (body.visibility === 'public') {
      skill.requested = 'public'
      record({ uri: skill.uri, action: 'request', detail: { visibility: 'public', verdict: 'requested' } })
    }
    else {
      record({ uri: skill.uri, action: 'visibility', detail: { visibility: body.visibility, previous: skill.visibility } })
      skill.visibility = body.visibility
      skill.requested = undefined
    }
    return skill
  },
  async reviewVisibility({ skill: path, data }: ReviewVisibilityMutationVariables): Promise<Skill> {
    const body = check(ReviewVisibilityBody, data, 'body')
    await wait()
    const skill = locate(path)
    const requested = skill.requested
    if (!requested) throw problem(409, `技能 ${skill.uri} 没有待审核的可见性请求`)
    if (body.decision === 'rejected') {
      skill.requested = undefined
      record({ uri: skill.uri, action: 'request', detail: { visibility: requested, verdict: 'rejected' } })
      return skill
    }
    const listed = body.versions ?? []
    const missing = (channels[short(skill.uri)] ?? []).find((channel) => !listed.includes(channel.version))
    if (missing) throw problem(409, `通道 ${missing.name} 现在指向版本 ${missing.version}，不在这次审核的版本里，请重新查看后再审批`)
    const covered = [...new Set(listed)].map((id) => {
      const found = versionsOf(skill.uri).find((version) => version.id === id)
      if (!found) throw problem(422, `技能 ${skill.uri} 没有版本 ${id}`)
      if (found.state !== 'published') throw problem(409, `版本 ${id} 是 ${found.state}，只有已发布的版本能随 public 请求审核`)
      return found
    })
    for (const version of covered.filter((item) => !certified(item.id))) {
      (reviews[version.id] ??= []).push({ kind: 'platform', verdict: 'approved', actor: user.id, at: stamp(), detail: { comment: '随 public 请求一并审核' } })
    }
    record({ uri: skill.uri, action: 'visibility', detail: { visibility: 'public', previous: skill.visibility } })
    skill.visibility = 'public'
    skill.requested = undefined
    return skill
  },
  async setOverride({ skill: path, field, data }: SetOverrideMutationVariables): Promise<Override> {
    const body = check(SetOverrideBody, data, 'body')
    await wait()
    const skill = locate(path)
    const value = normalize(skill, field, body.value)
    ;(overrides[short(skill.uri)] ??= {})[field] = value
    if (typeof value === 'string') skill.domain = value
    else if (field === 'tags') skill.tags = value
    record({ uri: skill.uri, action: 'override', detail: { field } })
    return { field, value }
  },
  async removeOverride({ skill: path, field }: RemoveOverrideMutationVariables): Promise<void> {
    await wait()
    const skill = locate(path)
    const fixed = overrides[short(skill.uri)]
    if (!fixed || fixed[field] === undefined) throw problem(404, `技能 ${skill.uri} 没有 ${field} 的修正`)
    delete fixed[field]
    const generated = annotations[short(skill.uri)]!
    if (field === 'domain') skill.domain = generated.domain
    if (field === 'tags') skill.tags = [...generated.tags]
    record({ uri: skill.uri, action: 'override', detail: { field, removed: true } })
  },
  async moveChannel({ skill: path, channel, data }: MoveChannelMutationVariables): Promise<void> {
    const body = check(MoveChannelBody, data, 'body')
    await wait()
    const skill = locate(path)
    move(skill, channel, pick(skill, body.version))
  },
  async removeChannel({ skill: path, channel }: RemoveChannelMutationVariables): Promise<void> {
    await wait()
    const skill = locate(path)
    const previous = pointer(skill, channel)
    if (!previous) throw problem(404, `技能 ${skill.uri} 没有 ${channel} 通道`)
    point(skill, channel)
    record({ uri: skill.uri, action: 'channel', detail: { channel, previous } })
  },
  async reviewVersion({ skill: path, version: id, data }: ReviewVersionMutationVariables): Promise<Version> {
    const body = check(ReviewVersionBody, data, 'body')
    await wait()
    const skill = locate(path)
    const version = pick(skill, id)
    const review = { verdict: body.decision, actor: user.id, at: stamp(), detail: { comment: body.comment ?? '' } }
    if (version.state === 'published' && skill.visibility === 'public') {
      if (certified(version.id)) throw problem(409, `版本 ${version.id} 已经过平台审核`)
      ;(reviews[version.id] ??= []).push({ kind: 'platform', ...review })
      record({ uri: skill.uri, action: 'certify', version: version.id, detail: { verdict: body.decision } })
      return version
    }
    if (version.state !== 'review') throw problem(409, `版本 ${version.id} 不在待审核状态`)
    const approved = body.decision === 'approved'
    version.state = approved ? 'published' : 'rejected'
    ;(reviews[version.id] ??= []).push({ kind: persona.value === 'reviewer' || skill.visibility === 'public' ? 'platform' : 'decision', ...review })
    record({ uri: skill.uri, action: approved ? 'approve' : 'reject', version: version.id })
    if (approved) advance(skill, version)
    return version
  },
  async withdrawVersion({ skill: path, version: id, data }: WithdrawVersionMutationVariables): Promise<Version> {
    const body = check(WithdrawVersionBody, data, 'body')
    await wait()
    const skill = locate(path)
    const version = pick(skill, id)
    const from: Array<Version['state']> = body.state === 'yanked' ? ['published'] : ['published', 'yanked']
    if (!from.includes(version.state)) throw problem(409, `版本 ${version.id} 是 ${version.state}，不能改为 ${body.state}`)
    version.state = body.state
    const removed = (channels[short(skill.uri)] ?? []).filter((channel) => channel.version === version.id).map((channel) => channel.name)
    for (const channel of removed) point(skill, channel)
    record({ uri: skill.uri, action: body.state === 'yanked' ? 'yank' : 'revoke', version: version.id, detail: { channels: removed } })
    return version
  },
  async deleteVersion({ skill: path, version: id }: DeleteVersionMutationVariables): Promise<void> {
    await wait()
    const skill = locate(path)
    const version = pick(skill, id)
    if (version.state !== 'draft' && version.state !== 'rejected') throw problem(409, `只能删除 draft 和 rejected 的版本，版本 ${version.id} 是 ${version.state}；已发布的版本请下架或撤回`)
    const list = versionsOf(skill.uri)
    list.splice(list.indexOf(version), 1)
    delete reviews[version.id]
    record({ uri: skill.uri, action: 'delete', version: version.id })
  },
  async bindSource({ data }: BindSourceMutationVariables): Promise<Source> {
    const binding = check(BindSourceBody, data, 'body')
    await wait()
    const location = { repo: (binding.location.repo ?? '').trim(), ref: binding.location.ref ?? '', path: (binding.location.path ?? '').replace(/^\/+|\/+$/g, '') }
    if (!allowances.some((prefix) => location.repo.startsWith(prefix))) throw problem(403, `仓库 ${location.repo} 不在命名空间 ${binding.namespace} 允许绑定的范围内，由平台在配置的 git.repos 里设置`)
    if (sources.some((item) => item.location.repo === location.repo && item.location.ref === location.ref && item.location.path === location.path)) throw problem(409, `git 来源 ${JSON.stringify(location)} 已经绑定`)
    const source = { id: Math.max(0, ...sources.map((item) => item.id)) + 1, kind: binding.kind, namespace: binding.namespace, location, channel: binding.channel }
    sources.push(source)
    return source
  },
  async syncSource({ id }: SyncSourceMutationVariables): Promise<Outcomes> {
    const source = sources.find((item) => item.id === id)
    if (!source) throw problem(404, `来源 ${id} 不存在`)
    if (syncing.has(source.id)) throw problem(409, '来源正在同步，稍后在来源列表里查看结果')
    syncing.add(source.id)
    try {
      await wait(900)
      if (source.location.repo?.includes('infra-skills')) {
        source.error = '拉取超时：60 秒内没有完成'
        throw problem(502, source.error)
      }
      source.revision = digestOf(`${source.id}@${Date.now()}`).slice(7, 14)
      source.synced_at = stamp()
      source.error = undefined
      return { outcomes: [] }
    }
    finally {
      syncing.delete(source.id)
    }
  },
  async unbindSource({ id }: UnbindSourceMutationVariables): Promise<void> {
    await wait()
    const index = sources.findIndex((item) => item.id === id)
    if (index < 0) throw problem(404, `来源 ${id} 不存在`)
    sources.splice(index, 1)
  },
  async upload({ data, params }: UploadMutationVariables): Promise<Outcomes> {
    const { namespace = user.id, channel } = check(UploadParams, params ?? {}, 'query')
    await wait(1200)
    const name = (data instanceof File ? data.name : 'skill.zip').replace(/\.zip$/i, '').toLowerCase().replace(/[^a-z0-9-]+/g, '-').replace(/^-+|-+$/g, '') || 'skill'
    const uri = uriOf(`${namespace}/${name}`)
    if (name.includes('invalid')) return result({ uri, created: false, findings: [{ field: 'name', message: `name 与目录名 ${name} 不一致`, severity: 'error' }], error: '校验没有通过' })
    const existing = find(uri)
    if (existing) return result({ uri, version: existing.stable, created: false, state: 'published', findings: [] })
    const version: Version = { id: digestOf(`${uri}@0.1.0`), label: '0.1.0', state: 'review', source: { kind: 'zip', path: name, channel }, created_at: stamp(), created_by: user.id }
    const skill: Listing = { uri, description: `${name} 的说明还没有写`, domain: '效率', tags: [], visibility: 'private', status: 'active', listed: true }
    skills.push(skill)
    annotations[short(uri)] = annotate(skill)
    versions[short(uri)] = [version]
    channels[short(uri)] = []
    reviews[version.id] = reviewsOf(uri, version)
    record({ uri, action: 'ingest', version: version.id, detail: version.source })
    record({ uri, action: 'annotate', actor: 'system', version: version.id })
    return result({ uri, version: version.id, created: true, state: version.state, findings: [{ field: 'SKILL.md', message: '没有“何时使用”段，关键词召回会变弱', severity: 'warning' }] })
  },
  async grant({ namespace, principal, data }: GrantMutationVariables): Promise<void> {
    const body = check(GrantBody, data, 'body')
    await wait()
    if (!/^(user:[\w.-]+|team:[\w.-]+(\/[\w.-]+)+)$/.test(principal)) throw problem(422, `授权对象 "${principal}" 无效：写作 user:<用户名> 或 team:<组织>/<团队>`)
    const found = grants.find((item) => item.prefix === namespace && item.principal === principal)
    if (found) found.role = body.role
    else grants.push({ prefix: namespace, principal, role: body.role })
  },
  async removeGrant({ namespace, principal }: RemoveGrantMutationVariables): Promise<void> {
    await wait()
    const index = grants.findIndex((item) => item.prefix === namespace && item.principal === principal)
    if (index < 0) throw problem(404, `${principal} 在 ${namespace} 上没有授权`)
    grants.splice(index, 1)
  },
  async setPolicy({ namespace, data }: SetPolicyMutationVariables): Promise<Policy> {
    const body = check(SetPolicyBody, data, 'body')
    await wait()
    policies[namespace] = body.review
    return { prefix: namespace, review: body.review }
  },
  async rebuild(): Promise<Rebuild> {
    await wait()
    return { skills: skills.length }
  },
  async route(_options: { data: { request: string; context: Context } }): Promise<Routing> {
    await wait(700)
    return routing
  },
}
