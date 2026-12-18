import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/checks/')({
  validateSearch: models.ChecksSearch,
  search: { middlewares: [stripSearchParams(models.ChecksSearch.parse({}))] },
  staticData: { page: 'checks' },
})
