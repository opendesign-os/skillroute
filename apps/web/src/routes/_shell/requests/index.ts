import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/requests/')({
  validateSearch: models.RequestsSearch,
  search: { middlewares: [stripSearchParams(models.RequestsSearch.parse({}))] },
  staticData: { area: 'review', page: 'requests' },
})
