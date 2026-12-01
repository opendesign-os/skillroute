import type { Tone } from '@skillroute/components'
import type { Basis, Decision, Mode, Severity, State, Status, Verdict, Visibility } from '@skillroute/models'

export const visibilities: Record<Visibility, Tone> = { public: 'blue', internal: 'orange', private: 'gray' }

export const statuses: Record<Status, Tone> = { active: 'green', deprecated: 'gray' }

export const states: Record<State, Tone> = { draft: 'gray', review: 'orange', published: 'green', rejected: 'red', yanked: 'red', revoked: 'red' }

export const verdicts: Record<Verdict, Tone> = { pass: 'green', warn: 'orange', fail: 'red', approved: 'green', rejected: 'red' }

export const severities: Record<Severity, Tone> = { error: 'red', warning: 'orange' }

export const decisions: Record<Decision, Tone> = { route: 'green', ambiguous: 'orange', no_route: 'gray' }

export const bases: Record<Basis, Tone> = { author: 'blue', rule: 'gray', model: 'orange' }

export const modes: Record<Mode, Tone> = { manual: 'orange', auto: 'green' }

export const actions: Record<string, Tone> = {
  ingest: 'green',
  scan: 'gray',
  review: 'blue',
  move: 'blue',
  override: 'orange',
  yank: 'red',
  revoke: 'red',
  delete: 'red',
  visibility: 'blue',
  grant: 'blue',
  policy: 'orange',
}

export const short = (uri: string) => uri.replace(/^skill:\/\//, '')

export const uriOf = (path: string) => `skill://${short(path)}`

export const isUri = (value: string) => /^(skill:\/\/)?[\w.-]+(\/[\w.-]+)+$/.test(value.trim())

export const namespaceOf = (uri: string) => short(uri).split('/').slice(0, -1).join('/')

export const digest = (id: string) => id.replace(/^sha256:/, '').slice(0, 12)

export const versionOf = (version: { label: string; id: string }) => version.label || digest(version.id)

export const channelOptions = ['stable', 'beta'].map((value) => ({ value, label: value }))
