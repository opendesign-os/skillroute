import type { Context, Field, Listing, Version } from '@skillroute/models'
import type { Input } from '@skillroute/schemas'
import { ApiError } from '@skillroute/queries'
import { short, uriOf, versionOf } from './display'
import {
  allowances,
  annotations,
  channels,
  digestOf,
  events,
  find,
  grants,
  now,
  outcomes,
  overrides,
  pending,
  policies,
  proposals,
  reviews,
  reviewsOf,
  routing,
  skills,
  sources,
  user,
  versions,
  versionsOf,
} from './samples'
import { persona } from './viewer'

const wait = (ms = 450) => new Promise((resolve) => setTimeout(resolve, ms))

const stamp = () => now.toISOString()

let serial = 5000

function record(uri: string, action: string, version = '', detail: Record<string, unknown> = {}) {
  events.unshift({ id: ++serial, uri: uriOf(uri), at: stamp(), actor: user.id, action, version, detail })
}

const invalid = (location: string, message: string, value?: unknown) => new ApiError(422, 'Unprocessable Entity', '请求校验失败', [{ message, location, value }])

const missing = () => new ApiError(404, 'Not Found', '资源不存在或看不到')

const conflict = (detail: string) => new ApiError(409, 'Conflict', detail)

function locate(uri: string): Listing {
  const skill = find(uri)
  if (!skill) throw missing()
  return skill
}

function pick(uri: string, version: string): Version {
  const found = versionsOf(uri).find((item) => item.label === version || item.id === version)
  if (!found) throw missing()
  return found
}

function point(uri: string, channel: string, version: Version | undefined) {
  const path = short(uri)
  const list = (channels[path] ??= [])
  const index = list.findIndex((item) => item.name === channel)
  if (!version) {
    if (index >= 0) list.splice(index, 1)
  } else if (index >= 0) {
    list[index]!.version = version.id
  } else {
    list.push({ name: channel, version: version.id })
  }
  if (channel === 'stable') locate(uri).stable = version ? versionOf(version) : ''
}

function reset(uri: string, field: Field) {
  const skill = locate(uri)
  const base = annotations[short(uri)]!
  if (field === 'domain') skill.domain = base.domain
  if (field === 'tags') skill.tags = [...base.tags]
}

export const store = {
  skills: {
    async update(input: Input<'skills.update'>) {
      await wait()
      const skill = locate(input.skill)
      if (input.successor && !find(input.successor)) throw invalid('body.successor', '后继技能不存在或你看不到', input.successor)
      if (input.listed !== undefined) skill.listed = input.listed
      if (input.status) skill.status = input.status
      if (input.successor !== undefined) skill.successor = input.successor ? uriOf(input.successor) : ''
      record(input.skill, 'update', '', { listed: input.listed, status: input.status, successor: input.successor })
      return skill
    },
    async visibility(input: Input<'skills.visibility'>) {
      await wait()
      const skill = locate(input.skill)
      if (input.visibility === 'public' && skill.visibility !== 'public') {
        skill.requested = 'public'
        if (!proposals.some((item) => short(item.uri) === short(skill.uri))) {
          const stable = versionsOf(skill.uri).find((version) => version.label === skill.stable)
          proposals.unshift({ uri: skill.uri, from: skill.visibility, to: 'public', requester: user.id, created_at: stamp(), channels: stable ? [{ name: 'stable', version: versionOf(stable) }] : [] })
        }
        record(input.skill, 'visibility', '', { requested: 'public' })
        return skill
      }
      skill.visibility = input.visibility
      skill.requested = ''
      proposals.splice(0, proposals.length, ...proposals.filter((item) => short(item.uri) !== short(skill.uri)))
      record(input.skill, 'visibility', '', { visibility: input.visibility })
      return skill
    },
    async override(input: Input<'skills.override'>) {
      await wait()
      const skill = locate(input.skill)
      const values = ([] as string[]).concat(input.value).map((value) => value.trim()).filter(Boolean)
      if (input.field === 'domain' && !values.length) throw invalid('body.value', '领域不能为空', input.value)
      const value = input.field === 'domain' ? values[0]! : values
      ;(overrides[short(skill.uri)] ??= {})[input.field] = value
      if (input.field === 'domain') skill.domain = values[0]!
      if (input.field === 'tags') skill.tags = values
      record(input.skill, 'override', '', { field: input.field, value: values.join(',') })
      return { field: input.field, value }
    },
    async restore(input: Input<'skills.restore'>) {
      await wait()
      const fixed = overrides[short(input.skill)]
      if (!fixed || fixed[input.field] === undefined) throw missing()
      delete fixed[input.field]
      reset(input.skill, input.field)
      record(input.skill, 'override', '', { field: input.field, value: '' })
    },
    async review(input: Input<'skills.review'>) {
      await wait()
      const skill = locate(input.skill)
      if (input.decision === 'rejected' && !input.comment?.trim()) throw invalid('body.comment', '驳回时要写明原因')
      if (input.decision === 'approved') skill.visibility = 'public'
      skill.requested = ''
      proposals.splice(0, proposals.length, ...proposals.filter((item) => short(item.uri) !== short(skill.uri)))
      record(input.skill, 'visibility', '', { decision: input.decision, comment: input.comment })
      return skill
    },
  },
  channels: {
    async move(input: Input<'channels.move'>) {
      await wait()
      const skill = locate(input.skill)
      const version = pick(input.skill, input.version)
      if (version.state !== 'published') throw conflict('只能移动到已发布的版本')
      if (skill.visibility === 'public' && !(reviews[version.id] ?? []).some((review) => review.kind === 'platform' && review.verdict === 'approved')) throw conflict('public 技能只能移动到经平台审核的版本')
      point(input.skill, input.channel, version)
      record(input.skill, 'move', versionOf(version), { channel: input.channel })
    },
    async remove(input: Input<'channels.remove'>) {
      await wait()
      point(input.skill, input.channel, undefined)
      record(input.skill, 'move', '', { channel: input.channel, cleared: true })
    },
  },
  versions: {
    async review(input: Input<'versions.review'>) {
      await wait()
      const skill = locate(input.skill)
      const version = pick(input.skill, input.version)
      if (version.state !== 'review') throw conflict('这个版本不在待审核状态')
      if (input.decision === 'rejected' && !input.comment?.trim()) throw invalid('body.comment', '驳回时要写明原因')
      const platform = persona.value === 'reviewer' && skill.visibility === 'public'
      version.state = input.decision === 'approved' ? 'published' : 'rejected'
      ;(reviews[version.id] ??= []).push({ kind: platform ? 'platform' : 'decision', verdict: input.decision, actor: user.id, at: stamp(), detail: { comment: input.comment ?? '' } })
      pending.splice(0, pending.length, ...pending.filter((item) => !(short(item.uri) === short(skill.uri) && item.version === version.label)))
      record(input.skill, 'review', versionOf(version), { decision: input.decision })
      if (input.decision === 'approved' && skill.visibility !== 'public') {
        point(input.skill, version.source.channel || 'stable', version)
        record(input.skill, 'move', versionOf(version), { channel: version.source.channel || 'stable' })
      }
      return version
    },
    async withdraw(input: Input<'versions.withdraw'>) {
      await wait()
      const version = pick(input.skill, input.version)
      if (input.state === 'yanked' && version.state !== 'published') throw conflict('只能下架已发布的版本')
      version.state = input.state
      for (const channel of [...(channels[short(input.skill)] ?? [])]) {
        if (channel.version === version.id) point(input.skill, channel.name, undefined)
      }
      record(input.skill, input.state === 'yanked' ? 'yank' : 'revoke', versionOf(version))
      return version
    },
    async delete(input: Input<'versions.delete'>) {
      await wait()
      const version = pick(input.skill, input.version)
      if (version.state !== 'draft' && version.state !== 'rejected') throw conflict('只能删除草稿和被驳回的版本')
      const list = versions[short(input.skill)]!
      list.splice(list.indexOf(version), 1)
      delete reviews[version.id]
      record(input.skill, 'delete', versionOf(version))
    },
  },
  sources: {
    async bind(input: Input<'sources.bind'>) {
      await wait()
      const repo = input.location.repo.trim()
      if (!allowances.some((prefix) => repo.startsWith(prefix))) throw invalid('body.location.repo', '这个仓库不在平台允许绑定的范围内', repo)
      if (sources.some((item) => item.namespace === input.namespace && item.location.repo === repo && item.location.ref === input.location.ref && item.location.path === (input.location.path ?? ''))) throw conflict('这个来源已经绑定过')
      const source = {
        id: Math.max(0, ...sources.map((item) => item.id)) + 1,
        kind: 'git' as const,
        namespace: input.namespace,
        location: { repo, ref: input.location.ref.trim(), path: (input.location.path ?? '').trim() },
        channel: input.channel ?? 'stable',
        revision: '',
        synced_at: undefined,
        error: '',
      }
      sources.push(source)
      return source
    },
    async sync(input: Input<'sources.sync'>) {
      await wait(900)
      const source = sources.find((item) => item.id === input.id)
      if (!source) throw missing()
      if (source.location.repo.includes('infra-skills')) {
        source.error = '拉取超时：60 秒内没有完成'
        throw new ApiError(502, 'Bad Gateway', source.error)
      }
      source.revision = digestOf(`${source.id}@${Date.now()}`).slice(7, 14)
      source.synced_at = stamp()
      source.error = ''
      return { outcomes: [] }
    },
    async unbind(input: Input<'sources.unbind'>) {
      await wait()
      const index = sources.findIndex((item) => item.id === input.id)
      if (index < 0) throw missing()
      sources.splice(index, 1)
    },
  },
  uploads: {
    async create(input: Input<'uploads.create'>) {
      await wait(1200)
      const namespace = input.namespace ?? user.id
      const name = (input.archive instanceof File ? input.archive.name : 'skill.zip').replace(/\.zip$/i, '').toLowerCase().replace(/[^a-z0-9-]+/g, '-').replace(/^-+|-+$/g, '') || 'skill'
      const uri = uriOf(`${namespace}/${name}`)
      if (name.includes('invalid')) {
        const failed = { uri, version: '', created: false, state: '', findings: [{ field: 'name', message: `name 与目录名 ${name} 不一致`, severity: 'error' as const }], error: '校验没有通过' }
        outcomes.unshift(failed)
        return { outcomes: [failed] }
      }
      const existing = find(uri)
      if (existing) {
        const result = { uri, version: existing.stable, created: false, state: 'published', findings: [], error: '' }
        outcomes.unshift(result)
        return { outcomes: [result] }
      }
      const version: Version = { id: digestOf(`${uri}@0.1.0`), label: '0.1.0', state: 'review', source: { kind: 'zip', location: {}, revision: '', path: name, channel: input.channel ?? 'stable' }, created_at: stamp(), created_by: user.id }
      skills.push({ uri, description: `${name} 的说明还没有写`, domain: '效率', tags: [], visibility: 'private', requested: '', stable: '', status: 'active', successor: '', listed: true })
      annotations[short(uri)] = { domain: '效率', tags: [], requires: [], questions: [] }
      versions[short(uri)] = [version]
      channels[short(uri)] = []
      reviews[version.id] = reviewsOf(uri, version)
      pending.unshift({ uri, version: '0.1.0', visibility: 'private', created_at: stamp(), author: user.id, scan: 'warn', similar: 0.31 })
      const result = { uri, version: '0.1.0', created: true, state: 'review', findings: [{ field: 'body', message: '没有“何时使用”段，关键词召回会变弱', severity: 'warning' as const }], error: '' }
      outcomes.unshift(result)
      record(uri, 'ingest', '0.1.0', { source: 'zip' })
      return { outcomes: [result] }
    },
  },
  namespaces: {
    async grant(input: Input<'namespaces.grant'>) {
      await wait()
      if (!/^(user|team):[\w.-]+(\/[\w.-]+)*$/.test(input.principal)) throw invalid('path.principal', '主体要写成 user:名字 或 team:团队', input.principal)
      const list = (grants[input.namespace] ??= [])
      const found = list.find((item) => item.principal === input.principal && item.prefix === input.namespace)
      if (found) found.role = input.role
      else list.push({ prefix: input.namespace, principal: input.principal, role: input.role, scope: 'self' })
    },
    async revoke(input: Input<'namespaces.revoke'>) {
      await wait()
      const list = grants[input.namespace] ?? []
      const index = list.findIndex((item) => item.principal === input.principal && item.prefix === input.namespace)
      if (index < 0) throw missing()
      list.splice(index, 1)
    },
    async configure(input: Input<'namespaces.configure'>) {
      await wait()
      policies[input.namespace] = input.review
      return { prefix: input.namespace, review: input.review }
    },
  },
  service: {
    async rebuild() {
      await wait()
      return { skills: skills.length }
    },
  },
  debug: {
    async route(_input: { request: string; context: Context }) {
      await wait(700)
      return routing
    },
  },
}
