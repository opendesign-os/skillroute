import { z } from 'zod'

export const Period = z.enum(['7d', '30d', '90d'])
export type Period = z.infer<typeof Period>

export const Breakdown = z.enum(['skill', 'harness', 'group', 'member'])
export type Breakdown = z.infer<typeof Breakdown>

export const UsageSearch = z.object({
  period: Period.default('30d').catch('30d'),
  namespace: z.string().default('all').catch('all'),
  source: z.enum(['all', 'public', 'tenant', 'shared', 'personal']).default('all').catch('all'),
  by: Breakdown.default('skill').catch('skill'),
})
