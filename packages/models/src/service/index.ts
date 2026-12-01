import { z } from 'zod'
import { Count } from '../core'

export const IngestHealth = z.object({
  mode: z.enum(['team', 'personal']),
  database: z.string(),
})
export type IngestHealth = z.infer<typeof IngestHealth>

export const EncoderHealth = z.object({
  model: z.string(),
  models: z.array(z.string()),
  skills: Count,
})
export type EncoderHealth = z.infer<typeof EncoderHealth>
