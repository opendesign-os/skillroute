import { z } from 'zod'

export const RolesSearch = z.object({
  role: z.string().default('').catch(''),
  compare: z.array(z.string()).default([]).catch([]),
})

export const KeysSearch = z.object({
  level: z.enum(['all', 'system', 'tenant', 'user']).default('all').catch('all'),
})

export const ChecksSearch = z.object({
  subject: z.string().default('').catch(''),
  permission: z.string().default('').catch(''),
  object: z.string().default('').catch(''),
  scopes: z.string().default('').catch(''),
  client: z.string().default('').catch(''),
})
