import { day, hour } from '@skillroute/composables'
import type * as models from '@skillroute/models'

export const durations: Record<models.Span, number> = { '1h': hour, '24h': day, '7d': 7 * day, '30d': 30 * day, '90d': 90 * day }

export const period = (span: models.UsageSpan) => {
  const since = new Date(Date.now() - durations[span])
  since.setUTCHours(0, 0, 0, 0)
  return { since: since.toISOString(), bucket: span === '90d' ? ('week' as const) : ('day' as const) }
}
