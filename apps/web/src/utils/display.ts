import type { Event, Version } from '@skillroute/models/ingest'
import type { SetOverrideMutationVariables } from '@skillroute/queries/ingest'

export type Field = SetOverrideMutationVariables['field']

export const fields = Object.keys({ domain: true, tags: true, requires: true, questions: true } satisfies Record<Field, true>) as Field[]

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

export const channels = ['stable', 'beta']
