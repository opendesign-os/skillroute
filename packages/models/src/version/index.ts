import { z } from 'zod'
import { Count, Time } from '../core'
import { Annotation, Effective } from '../skill'

export const State = z.enum(['draft', 'review', 'published', 'rejected', 'yanked', 'revoked'])
export type State = z.infer<typeof State>

export const Kind = z.enum(['duplicates', 'scan', 'decision', 'platform', 'visibility'])
export type Kind = z.infer<typeof Kind>

export const Verdict = z.enum(['pass', 'warn', 'fail', 'approved', 'rejected'])
export type Verdict = z.infer<typeof Verdict>

export const Severity = z.enum(['error', 'warning'])
export type Severity = z.infer<typeof Severity>

export const Origin = z.object({
  kind: z.enum(['zip', 'git']),
  location: z.record(z.string(), z.string()).default({}),
  revision: z.string().default(''),
  path: z.string().default(''),
  source: z.int().optional(),
  channel: z.string(),
})
export type Origin = z.infer<typeof Origin>

export const Version = z.object({
  id: z.string(),
  label: z.string().default(''),
  state: State,
  source: Origin,
  created_at: Time,
  created_by: z.string(),
})
export type Version = z.infer<typeof Version>

export const File = z.object({
  path: z.string(),
  size: Count,
  digest: z.string(),
})
export type File = z.infer<typeof File>

export const Review = z.object({
  kind: Kind,
  verdict: Verdict,
  actor: z.string(),
  at: Time,
  detail: z.record(z.string(), z.unknown()).nullable(),
})
export type Review = z.infer<typeof Review>

export const VersionDetail = Version.extend({
  frontmatter: z.record(z.string(), z.unknown()),
  manifest: z.array(File),
  annotation: Annotation.optional(),
  effective: Effective,
  channels: z.array(z.string()),
  conflicts: z.array(z.string()),
  reviews: z.array(Review),
})
export type VersionDetail = z.infer<typeof VersionDetail>

export const Finding = z.object({
  field: z.string(),
  message: z.string(),
  severity: Severity,
})
export type Finding = z.infer<typeof Finding>

export const Outcome = z.object({
  uri: z.string(),
  version: z.string().default(''),
  created: z.boolean(),
  state: z.string().default(''),
  findings: z.array(Finding),
  error: z.string().default(''),
})
export type Outcome = z.infer<typeof Outcome>

export const Approval = z.object({
  uri: z.string(),
  version: z.string().default(''),
  visibility: z.string(),
  created_at: Time.optional(),
})
export type Approval = z.infer<typeof Approval>
