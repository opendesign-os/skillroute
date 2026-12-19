import type * as models from '@skillroute/models'
import type { ingest } from '@skillroute/queries'

export type Field = ingest.SetOverrideMutationVariables['field']

export const fields = Object.keys({ domain: true, tags: true, requires: true, questions: true } satisfies Record<Field, true>) as Field[]

export const short = (uri: string) => uri.replace(/^skill:\/\//, '')

export const absolute = (path: string) => `skill://${short(path)}`

export const entry = (path: string) => `${absolute(path)}/SKILL.md`

export const param = (uri: string) => encodeURIComponent(short(uri))

export const isUri = (value: string) => /^(skill:\/\/)?[\w.~-]+(\/[\w.~-]+)+$/.test(value.trim())

export const basename = (uri: string) => short(uri).split('/').at(-1) ?? ''

export const dirname = (uri: string) => short(uri).split('/').slice(0, -1).join('/')

export const contains = (prefix: string, path: string) => short(path) === prefix || short(path).startsWith(`${prefix}/`)

export const personal = (uri: string) => short(uri).split('/').some((segment) => segment.startsWith('~'))

export const cut = (value: string) => {
  const [kind = '', ...rest] = value.split(':')
  return [kind, rest.join(':')] as const
}

export const digest = (id: string) => id.replace(/^sha256:/, '').slice(0, 12)

export const label = (version: Pick<models.ingest.Version, 'id' | 'label'>) => version.label || digest(version.id)

export const channels = ['stable', 'beta']

export function daily<T>(items: T[], at: (item: T) => string, span: number) {
  const today = new Date()
  const dates = Array.from({ length: span }, (_, index) => new Date(today.getFullYear(), today.getMonth(), today.getDate() - span + 1 + index))
  const slots = new Map(dates.map((date, index) => [date.toDateString(), index]))
  const buckets = dates.map(() => [] as T[])
  for (const item of items) {
    const index = slots.get(new Date(at(item)).toDateString())
    if (index !== undefined) buckets[index]!.push(item)
  }
  return { dates, buckets }
}
