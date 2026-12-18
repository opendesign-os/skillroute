import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/usage/')({
  validateSearch: models.UsageSearch,
  search: { middlewares: [stripSearchParams(models.UsageSearch.parse({}))] },
  staticData: { page: 'usage' },
})
