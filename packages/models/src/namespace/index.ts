import { z } from 'zod'
import { Role } from '../skill'

export const Mode = z.enum(['manual', 'auto'])
export type Mode = z.infer<typeof Mode>

export const Grant = z.object({
  prefix: z.string(),
  principal: z.string(),
  role: Role,
})
export type Grant = z.infer<typeof Grant>

export const Policy = z.object({
  prefix: z.string(),
  review: Mode,
})
export type Policy = z.infer<typeof Policy>
