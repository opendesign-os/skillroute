import { z } from 'zod'

export const RequestsTab = z.enum(['decide', 'mine'])
export type RequestsTab = z.infer<typeof RequestsTab>

export const RequestsSearch = z.object({
  tab: RequestsTab.default('decide').catch('decide'),
})
