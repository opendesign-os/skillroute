import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/audits/')({
  validateSearch: models.AuditsSearch,
  search: { middlewares: [stripSearchParams(models.AuditsSearch.parse({}))] },
  staticData: { page: 'audits' },
})
