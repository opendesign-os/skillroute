import { z } from 'zod'
import { GetUsageParams } from '../router'
import { Span } from './calls'

export const UsageSpan = Span.extract(['7d', '30d', '90d'])
export type UsageSpan = z.infer<typeof UsageSpan>

export const Breakdown = GetUsageParams.shape.by.unwrap()
export type Breakdown = z.infer<typeof Breakdown>

export const UsageSearch = z.object({
  span: UsageSpan.default('30d').catch('30d'),
  namespace: z.string().default('all').catch('all'),
  source: GetUsageParams.shape.source.unwrap().or(z.literal('all')).default('all').catch('all'),
  entrypoint: GetUsageParams.shape.entrypoint.unwrap().or(z.literal('all')).default('all').catch('all'),
  by: Breakdown.default('skill').catch('skill'),
})
export type UsageSearch = z.infer<typeof UsageSearch>
