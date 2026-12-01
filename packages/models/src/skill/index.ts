import { z } from 'zod'
import { Time } from '../core'

export const Visibility = z.enum(['public', 'internal', 'private'])
export type Visibility = z.infer<typeof Visibility>

export const Status = z.enum(['active', 'deprecated'])
export type Status = z.infer<typeof Status>

export const Role = z.enum(['read', 'write', 'admin'])
export type Role = z.infer<typeof Role>

export const Field = z.enum(['domain', 'tags', 'requires', 'questions'])
export type Field = z.infer<typeof Field>

export const Basis = z.enum(['author', 'rule', 'model'])
export type Basis = z.infer<typeof Basis>

export const Listing = z.object({
  uri: z.string(),
  description: z.string(),
  domain: z.string(),
  tags: z.array(z.string()),
  visibility: Visibility,
  requested: z.string().default(''),
  stable: z.string().default(''),
  status: Status,
  successor: z.string().default(''),
  listed: z.boolean(),
})
export type Listing = z.infer<typeof Listing>

export const Channel = z.object({
  name: z.string(),
  version: z.string(),
})
export type Channel = z.infer<typeof Channel>

export const SkillDetail = z.object({
  uri: z.string(),
  visibility: Visibility,
  requested: z.string().default(''),
  status: Status,
  successor: z.string().default(''),
  listed: z.boolean(),
  role: z.enum(['none', 'read', 'write', 'admin']),
  channels: z.array(Channel),
  overrides: z.partialRecord(Field, z.union([z.string(), z.array(z.string())])),
})
export type SkillDetail = z.infer<typeof SkillDetail>

export const Requirement = z.object({
  ref: z.string(),
  uri: z.string().default(''),
  from: Basis,
})
export type Requirement = z.infer<typeof Requirement>

export const Annotation = z.object({
  domain: z.string(),
  tags: z.array(z.string()),
  requires: z.array(Requirement),
  questions: z.array(z.string()),
  model: z.string(),
})
export type Annotation = z.infer<typeof Annotation>

export const Effective = z.object({
  domain: z.string(),
  tags: z.array(z.string()),
  requires: z.array(z.string()),
  questions: z.array(z.string()),
})
export type Effective = z.infer<typeof Effective>

export const Event = z.object({
  id: z.int(),
  at: Time,
  actor: z.string(),
  action: z.string(),
  version: z.string().default(''),
  detail: z.record(z.string(), z.unknown()).optional(),
})
export type Event = z.infer<typeof Event>
