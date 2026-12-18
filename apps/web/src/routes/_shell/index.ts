import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/')({
  validateSearch: models.OverviewSearch,
  search: { middlewares: [stripSearchParams(models.OverviewSearch.parse({}))] },
  staticData: { page: 'overview' },
})
