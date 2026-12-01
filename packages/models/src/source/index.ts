import { z } from 'zod'
import { Time } from '../core'

export const Location = z.object({
  repo: z.string(),
  ref: z.string(),
  path: z.string(),
})
export type Location = z.infer<typeof Location>

export const Source = z.object({
  id: z.int(),
  kind: z.literal('git'),
  namespace: z.string(),
  location: Location,
  channel: z.string(),
  revision: z.string().default(''),
  synced_at: Time.optional(),
  error: z.string().default(''),
})
export type Source = z.infer<typeof Source>
