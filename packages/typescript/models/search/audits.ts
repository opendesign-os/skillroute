import { z } from 'zod'
import { Span } from './calls'

export const AuditsSearch = z.object({
  q: z.string().default('').catch(''),
  span: Span.default('7d').catch('7d'),
  since: z.string().default('').catch(''),
  until: z.string().default('').catch(''),
})
