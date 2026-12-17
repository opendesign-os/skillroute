import { z } from 'zod'

export const Span = z.enum(['1h', '24h', '7d', '30d', '90d'])
export type Span = z.infer<typeof Span>

export const CallsSearch = z.object({
  q: z.string().default('').catch(''),
  span: Span.default('24h').catch('24h'),
  since: z.string().default('').catch(''),
  until: z.string().default('').catch(''),
})
