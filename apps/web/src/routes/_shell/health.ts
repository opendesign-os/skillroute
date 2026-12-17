import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/health')({
  validateSearch: models.HealthSearch,
  search: { middlewares: [stripSearchParams(models.HealthSearch.parse({}))] },
  staticData: { area: 'governance', page: 'health' },
})
