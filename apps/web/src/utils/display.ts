import type { Tone } from '@skillroute/components'
import type { Choice } from '@skillroute/models'
import type { Event, Finding, Listing, Policy, Requirement, Review, Version } from '@skillroute/models/ingest'
import type { SetOverrideMutationVariables } from '@skillroute/queries/ingest'

export type Field = SetOverrideMutationVariables['field']

export const fields = Object.keys({ domain: true, tags: true, requires: true, questions: true } satisfies Record<Field, true>) as Field[]

export const visibilities: Record<Listing['visibility'], Tone> = { public: 'blue', internal: 'orange', private: 'gray' }

export const statuses: Record<Listing['status'], Tone> = { active: 'green', deprecated: 'gray' }

export const states: Record<Version['state'], Tone> = { draft: 'gray', review: 'orange', published: 'green', rejected: 'red', yanked: 'red', revoked: 'red' }

export const verdicts: Record<Review['verdict'], Tone> = { pass: 'green', warn: 'orange', fail: 'red', approved: 'green', rejected: 'red' }

export const severities: Record<Finding['severity'], Tone> = { error: 'red', warning: 'orange' }

export const choices: Record<Choice, Tone> = { route: 'green', ambiguous: 'orange', no_route: 'gray' }

export const bases: Record<Requirement['from'], Tone> = { author: 'blue', rule: 'gray', model: 'orange' }

export const modes: Record<Policy['review'], Tone> = { manual: 'orange', auto: 'green' }

export const actions: Record<string, Tone> = {
  ingest: 'green',
  annotate: 'gray',
  approve: 'green',
  reject: 'red',
  certify: 'blue',
  channel: 'blue',
  yank: 'red',
  revoke: 'red',
  delete: 'red',
  visibility: 'blue',
  request: 'blue',
  status: 'orange',
  listed: 'gray',
  successor: 'orange',
  override: 'orange',
  bind: 'green',
  unbind: 'gray',
  grant: 'blue',
  policy: 'orange',
}

export const short = (uri: string) => uri.replace(/^skill:\/\//, '')

export const uriOf = (path: string) => `skill://${short(path)}`

export const param = (uri: string) => encodeURIComponent(short(uri))

export const subject = (event: Pick<Event, 'uri' | 'detail'>) => {
  const detail = (event.detail ?? {}) as { prefix?: string; namespace?: string }
  return event.uri ? short(event.uri) : (detail.prefix ?? detail.namespace ?? '')
}

export const isUri = (value: string) => /^(skill:\/\/)?[\w.-]+(\/[\w.-]+)+$/.test(value.trim())

export const namespaceOf = (uri: string) => short(uri).split('/').slice(0, -1).join('/')

export const within = (path: string, prefix: string) => short(path) === prefix || short(path).startsWith(`${prefix}/`)

export const digest = (id: string) => id.replace(/^sha256:/, '').slice(0, 12)

export const versionOf = (version: Pick<Version, 'id' | 'label'>) => version.label || digest(version.id)

export const channelOptions = ['stable', 'beta'].map((value) => ({ value, label: value }))
