import { z } from 'zod'

export const Time = z.iso.datetime({ offset: true })
export const Count = z.int().nonnegative()
export const Ratio = z.number().min(0).max(1)

export const ErrorDetail = z.object({
  message: z.string(),
  location: z.string().optional(),
  value: z.unknown().optional(),
})
export type ErrorDetail = z.infer<typeof ErrorDetail>

export const ErrorModel = z.object({
  type: z.string().default('about:blank'),
  title: z.string(),
  status: z.int(),
  detail: z.string(),
  instance: z.string().optional(),
  errors: z.array(ErrorDetail).optional(),
})
export type ErrorModel = z.infer<typeof ErrorModel>
