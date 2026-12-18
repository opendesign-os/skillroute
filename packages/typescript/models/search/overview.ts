import { z } from 'zod'
import { Period } from './usage'

export const OverviewSearch = z.object({
  period: Period.default('30d').catch('30d'),
})
