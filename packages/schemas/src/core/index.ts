import { Visibility } from '@skillroute/models'
import { z } from 'zod'

export interface Endpoint {
  service: 'ingest' | 'encoder'
  method: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
  path: string
  input: z.ZodType
  output: z.ZodType
  body?: 'json' | 'zip'
}

export const Exposure = z.object({
  visibility: Visibility,
})
export type Exposure = z.infer<typeof Exposure>
