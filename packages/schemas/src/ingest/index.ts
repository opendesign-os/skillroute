import type { Endpoint } from '../core'
import {
  Approval,
  Count,
  Event,
  Field,
  Grant,
  IngestHealth,
  Listing,
  Location,
  Mode,
  Outcome,
  Policy,
  Role,
  SkillDetail,
  Source,
  State,
  Verdict,
  Version,
  VersionDetail,
} from '@skillroute/models'
import { z } from 'zod'
import { Exposure } from '../core'

export const Skill = SkillDetail.omit({ role: true, channels: true, overrides: true })
export type Skill = z.infer<typeof Skill>

export const Skills = z.object({
  skills: z.array(Listing),
  next: z.string().optional(),
})
export type Skills = z.infer<typeof Skills>

export const SkillChange = Skill.pick({ status: true, listed: true, successor: true }).partial()
export type SkillChange = z.infer<typeof SkillChange>

export const Events = z.object({
  events: z.array(Event),
})
export type Events = z.infer<typeof Events>

export const Override = z.object({
  field: Field.optional(),
  value: z.union([z.string(), z.array(z.string())]),
})
export type Override = z.infer<typeof Override>

export const Ruling = z.object({
  decision: Verdict.extract(['approved', 'rejected']),
  comment: z.string().max(2000).optional(),
})
export type Ruling = z.infer<typeof Ruling>

export const Target = z.object({
  version: z.string(),
})
export type Target = z.infer<typeof Target>

export const Versions = z.object({
  versions: z.array(Version),
})
export type Versions = z.infer<typeof Versions>

export const Withdrawal = z.object({
  state: State.extract(['yanked', 'revoked']),
})
export type Withdrawal = z.infer<typeof Withdrawal>

export const Approvals = z.object({
  approvals: z.array(Approval),
})
export type Approvals = z.infer<typeof Approvals>

export const Sources = z.object({
  sources: z.array(Source),
})
export type Sources = z.infer<typeof Sources>

export const Binding = z.object({
  kind: Source.shape.kind,
  location: Location.partial({ path: true }),
  namespace: z.string(),
  channel: z.string().optional(),
})
export type Binding = z.infer<typeof Binding>

export const Outcomes = z.object({
  outcomes: z.array(Outcome),
})
export type Outcomes = z.infer<typeof Outcomes>

export const Grants = z.object({
  grants: z.array(Grant),
})
export type Grants = z.infer<typeof Grants>

export const Assignment = z.object({
  role: Role,
})
export type Assignment = z.infer<typeof Assignment>

export const Rebuild = z.object({
  skills: Count,
})
export type Rebuild = z.infer<typeof Rebuild>

const none = z.void()
const skill = z.object({ skill: z.string() })
const version = skill.extend({ version: z.string() })
const channel = skill.extend({ channel: z.string() })
const field = skill.extend({ field: Field })
const id = z.object({ id: z.int() })
const namespace = z.object({ namespace: z.string() })
const principal = namespace.extend({ principal: z.string() })

export const ingest = {
  'service.health': { service: 'ingest', method: 'GET', path: '/health', input: none, output: IngestHealth },
  'service.rebuild': { service: 'ingest', method: 'POST', path: '/rebuild', input: none, output: Rebuild },

  'skills.list': {
    service: 'ingest',
    method: 'GET',
    path: '/skills',
    input: z.object({
      namespace: z.string().optional(),
      q: z.string().optional(),
      domain: z.string().optional(),
      tag: z.string().optional(),
      after: z.string().optional(),
      limit: z.int().min(1).max(100).optional(),
    }),
    output: Skills,
  },
  'skills.get': { service: 'ingest', method: 'GET', path: '/skills/:skill', input: skill, output: SkillDetail },
  'skills.update': {
    service: 'ingest',
    method: 'PATCH',
    path: '/skills/:skill',
    input: skill.extend(SkillChange.shape),
    output: Skill,
    body: 'json',
  },
  'skills.events': {
    service: 'ingest',
    method: 'GET',
    path: '/skills/:skill/events',
    input: skill.extend({ after: z.int().optional(), limit: z.int().min(1).max(500).optional() }),
    output: Events,
  },
  'skills.override': {
    service: 'ingest',
    method: 'PUT',
    path: '/skills/:skill/overrides/:field',
    input: field.extend({ value: Override.shape.value }),
    output: Override,
    body: 'json',
  },
  'skills.restore': {
    service: 'ingest',
    method: 'DELETE',
    path: '/skills/:skill/overrides/:field',
    input: field,
    output: none,
  },
  'skills.visibility': {
    service: 'ingest',
    method: 'PUT',
    path: '/skills/:skill/visibility',
    input: skill.extend(Exposure.shape),
    output: Skill,
    body: 'json',
  },
  'skills.review': {
    service: 'ingest',
    method: 'POST',
    path: '/skills/:skill/reviews',
    input: skill.extend(Ruling.shape),
    output: Skill,
    body: 'json',
  },

  'channels.move': {
    service: 'ingest',
    method: 'PUT',
    path: '/skills/:skill/channels/:channel',
    input: channel.extend(Target.shape),
    output: none,
    body: 'json',
  },
  'channels.remove': {
    service: 'ingest',
    method: 'DELETE',
    path: '/skills/:skill/channels/:channel',
    input: channel,
    output: none,
  },

  'versions.list': {
    service: 'ingest',
    method: 'GET',
    path: '/skills/:skill/versions',
    input: skill,
    output: Versions,
  },
  'versions.get': {
    service: 'ingest',
    method: 'GET',
    path: '/skills/:skill/versions/:version',
    input: version,
    output: VersionDetail,
  },
  'versions.withdraw': {
    service: 'ingest',
    method: 'PATCH',
    path: '/skills/:skill/versions/:version',
    input: version.extend(Withdrawal.shape),
    output: Version,
    body: 'json',
  },
  'versions.delete': {
    service: 'ingest',
    method: 'DELETE',
    path: '/skills/:skill/versions/:version',
    input: version,
    output: none,
  },
  'versions.review': {
    service: 'ingest',
    method: 'POST',
    path: '/skills/:skill/versions/:version/reviews',
    input: version.extend(Ruling.shape),
    output: Version,
    body: 'json',
  },

  'reviews.list': { service: 'ingest', method: 'GET', path: '/reviews', input: none, output: Approvals },

  'sources.list': {
    service: 'ingest',
    method: 'GET',
    path: '/sources',
    input: z.object({ namespace: z.string().optional() }),
    output: Sources,
  },
  'sources.bind': { service: 'ingest', method: 'POST', path: '/sources', input: Binding, output: Source, body: 'json' },
  'sources.unbind': { service: 'ingest', method: 'DELETE', path: '/sources/:id', input: id, output: none },
  'sources.sync': { service: 'ingest', method: 'POST', path: '/sources/:id/sync', input: id, output: Outcomes },

  'uploads.create': {
    service: 'ingest',
    method: 'POST',
    path: '/uploads',
    input: z.object({
      namespace: z.string().optional(),
      channel: z.string().optional(),
      archive: z.instanceof(Blob),
    }),
    output: Outcomes,
    body: 'zip',
  },

  'namespaces.grants': {
    service: 'ingest',
    method: 'GET',
    path: '/namespaces/:namespace/grants',
    input: namespace,
    output: Grants,
  },
  'namespaces.grant': {
    service: 'ingest',
    method: 'PUT',
    path: '/namespaces/:namespace/grants/:principal',
    input: principal.extend(Assignment.shape),
    output: none,
    body: 'json',
  },
  'namespaces.revoke': {
    service: 'ingest',
    method: 'DELETE',
    path: '/namespaces/:namespace/grants/:principal',
    input: principal,
    output: none,
  },
  'namespaces.policy': {
    service: 'ingest',
    method: 'GET',
    path: '/namespaces/:namespace/policy',
    input: namespace,
    output: Policy,
  },
  'namespaces.configure': {
    service: 'ingest',
    method: 'PUT',
    path: '/namespaces/:namespace/policy',
    input: namespace.extend({ review: Mode }),
    output: Policy,
    body: 'json',
  },
} as const satisfies Record<string, Endpoint>
